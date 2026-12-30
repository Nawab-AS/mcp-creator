package mcpServer

import (
	"path/filepath"
	"strings"
	"testing"
)

func openTestVectorDB(t *testing.T) *vectorDB {
	t.Helper()

	database, err := NewVectorDB(filepath.Join(t.TempDir(), "vectors.db"), 2)
	if err != nil {
		t.Fatalf("NewVectorDB() error = %v", err)
	}
	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Errorf("Close() error = %v", err)
		}
	})
	return database
}

func TestVectorDBCreatesFTSTextStore(t *testing.T) {
	database := openTestVectorDB(t)
	var columnCount int
	if err := database.sqlite.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('chunks') WHERE name = 'text'`).Scan(&columnCount); err != nil {
		t.Fatalf("inspect chunks schema: %v", err)
	}
	if columnCount != 0 {
		t.Fatal("chunks unexpectedly contains duplicated text")
	}
	if _, err := database.sqlite.Exec(`INSERT INTO chunks_fts (text, chunk_id) VALUES ('fts is available', 1)`); err != nil {
		t.Fatalf("insert FTS row: %v", err)
	}
	if _, err := database.sqlite.Exec(`DELETE FROM chunks_fts WHERE chunk_id = 1`); err != nil {
		t.Fatalf("delete FTS row: %v", err)
	}
}

func TestSemanticAndLexicalSearch(t *testing.T) {
	database := openTestVectorDB(t)
	if err := database.UpsertFile(filesInput{
		Filepath: "notes.md",
		FileHash: "hash",
		Chunks: []chunkInput{
			{Text: "amber quasar manual", Vector: []float64{1, 0}},
			{Text: "violet nebula report", Vector: []float64{0, 1}},
			{Text: "quasar telescope notes", Vector: []float64{0.8, 0.2}},
		},
	}); err != nil {
		t.Fatalf("UpsertFile() error = %v", err)
	}

	semantic, err := database.SemanticSearch([]float32{1, 0}, 3)
	if err != nil {
		t.Fatalf("SemanticSearch() error = %v", err)
	}
	if len(semantic) != 3 || !semantic[0].HasDistance {
		t.Fatalf("SemanticSearch() = %#v, want three results with distances", semantic)
	}
	if semantic[0].Distance > semantic[1].Distance {
		t.Fatalf("semantic distances are not ascending: %#v", semantic)
	}

	lexical, err := database.LexicalSearch(`QUASAR + "unmatched`, 10)
	if err != nil {
		t.Fatalf("LexicalSearch() error = %v", err)
	}
	if len(lexical) != 2 {
		t.Fatalf("LexicalSearch() returned %d results, want 2: %#v", len(lexical), lexical)
	}
	for _, result := range lexical {
		if result.HasDistance {
			t.Errorf("lexical result unexpectedly has semantic distance: %#v", result)
		}
	}
}

func TestHybridSearchRejectsOversizedQueryBeforeRuntimeAccess(t *testing.T) {
	server := &Server{}
	_, err := server.HybridSearch(strings.Repeat("q", maxSearchQueryBytes+1), 1)
	if err == nil || !strings.Contains(err.Error(), "query must not exceed") {
		t.Fatalf("HybridSearch() error = %v, want query-size error", err)
	}
}

func TestSingleSequenceIDsTruncatesAndPreservesSeparator(t *testing.T) {
	got := singleSequenceIDs([]uint32{101, 11, 12, 13, 14, 102}, 4, 102)
	want := []int32{101, 11, 12, 102}
	if len(got) != len(want) {
		t.Fatalf("singleSequenceIDs() = %v, want %v", got, want)
	}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("singleSequenceIDs() = %v, want %v", got, want)
		}
	}
}

func TestHybridCandidateLimitOverFetchesBothRankings(t *testing.T) {
	for _, topK := range []int{1, 5, 100} {
		candidateLimit := hybridCandidateLimit(topK)
		if candidateLimit <= topK {
			t.Errorf("hybridCandidateLimit(%d) = %d, want greater than topK", topK, candidateLimit)
		}
	}
}

func TestReciprocalRankFusionCombinesAndTruncates(t *testing.T) {
	semantic := []searchResult{
		{ChunkID: 1, Text: "semantic first", Distance: 0.1, HasDistance: true},
		{ChunkID: 2, Text: "shared result", Distance: 0.2, HasDistance: true},
	}
	lexical := []searchResult{
		{ChunkID: 2, Text: "shared result"},
		{ChunkID: 3, Text: "lexical only"},
	}

	results := reciprocalRankFusion(semantic, lexical, 3)
	if len(results) != 3 {
		t.Fatalf("RRF returned %d results, want 3", len(results))
	}
	if results[0].ChunkID != 2 || results[0].Score <= results[1].Score {
		t.Errorf("top RRF result = %#v, want shared chunk with both rank contributions", results[0])
	}
	if results[1].ChunkID != 1 || results[2].ChunkID != 3 {
		t.Errorf("RRF ordering = [%d, %d, %d], want [2, 1, 3]", results[0].ChunkID, results[1].ChunkID, results[2].ChunkID)
	}
	if !results[0].HasDistance || results[2].HasDistance {
		t.Errorf("distance availability was not retained across fusion: %#v", results)
	}
	if truncated := reciprocalRankFusion(semantic, lexical, 2); len(truncated) != 2 {
		t.Errorf("RRF returned %d results with topK=2, want 2", len(truncated))
	}
}

func TestUpsertAndDeleteCleanAllChunkStores(t *testing.T) {
	database := openTestVectorDB(t)
	filepath := "replace-me.md"
	if err := database.UpsertFile(filesInput{
		Filepath: filepath,
		FileHash: "first",
		Chunks: []chunkInput{
			{Text: "obsolete searchable words", Vector: []float64{1, 0}},
			{Text: "adjacent searchable words", Vector: []float64{0, 1}},
		},
	}); err != nil {
		t.Fatalf("initial UpsertFile() error = %v", err)
	}
	var oldFileID, oldChunkID int64
	if err := database.sqlite.QueryRow(`SELECT f.id, c.id FROM files f JOIN chunks c ON c.file_id = f.id WHERE f.filepath = ? ORDER BY c.file_chunk_index LIMIT 1`, filepath).Scan(&oldFileID, &oldChunkID); err != nil {
		t.Fatalf("read initial IDs: %v", err)
	}
	adjacent, err := database.GetAdjacentChunk(filepath, oldChunkID, 1)
	if err != nil {
		t.Fatalf("GetAdjacentChunk() error = %v", err)
	}
	if adjacent.Text != "adjacent searchable words" {
		t.Errorf("adjacent text = %q, want FTS text", adjacent.Text)
	}

	if err := database.UpsertFile(filesInput{
		Filepath: filepath,
		FileHash: "second",
		Chunks:   []chunkInput{{Text: "replacement content", Vector: []float64{1, 0}}},
	}); err != nil {
		t.Fatalf("replacement UpsertFile() error = %v", err)
	}
	var newFileID, newChunkID int64
	if err := database.sqlite.QueryRow(`SELECT f.id, c.id FROM files f JOIN chunks c ON c.file_id = f.id WHERE f.filepath = ?`, filepath).Scan(&newFileID, &newChunkID); err != nil {
		t.Fatalf("read replacement IDs: %v", err)
	}
	if newFileID <= oldFileID || newChunkID <= oldChunkID {
		t.Errorf("replacement IDs = file %d, chunk %d; want IDs greater than %d, %d", newFileID, newChunkID, oldFileID, oldChunkID)
	}
	oldResults, err := database.LexicalSearch("obsolete", 10)
	if err != nil {
		t.Fatalf("search obsolete text: %v", err)
	}
	if len(oldResults) != 0 {
		t.Errorf("old FTS text remained after replacement: %#v", oldResults)
	}

	if err := database.DeleteFile(filepath); err != nil {
		t.Fatalf("DeleteFile() error = %v", err)
	}
	for _, table := range []string{"files", "chunks", "chunks_fts", "vectors"} {
		var count int
		query := "SELECT COUNT(*) FROM " + table
		if err := database.sqlite.QueryRow(query).Scan(&count); err != nil {
			t.Fatalf("count %s rows: %v", table, err)
		}
		if count != 0 {
			t.Errorf("%s contains %d rows after file deletion, want 0", table, count)
		}
	}
}
