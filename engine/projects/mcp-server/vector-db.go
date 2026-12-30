package mcpServer

import (
	"database/sql"
	"errors"
	"fmt"
	"math"
	"mcp-creator/engine/files"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"unicode"

	sqlite_vec "github.com/asg017/sqlite-vec-go-bindings/cgo"
	_ "github.com/mattn/go-sqlite3"
)

var registerSQLiteVec sync.Once

type vectorDB struct {
	sqlite     *sql.DB
	dbPath     string
	dimensions int
}

type filesInput struct {
	Filepath   string
	FileHash   string
	ModifiedAt int64
	Chunks     []chunkInput
}

type chunkInput struct {
	Text   string
	Vector []float64
}

type searchResult struct {
	ChunkID        int64
	FileID         int64
	Filepath       string
	FileChunkIndex int64
	Text           string
	Distance       float64
	HasDistance    bool
	Score          float64
}

func NewVectorDB(dbPath string, vectorDimensions int) (*vectorDB, error) {
	registerSQLiteVec.Do(sqlite_vec.Auto) // only needs to be called once globally

	vectorDB := &vectorDB{
		dbPath:     dbPath,
		dimensions: vectorDimensions,
	}

	if vectorDimensions <= 0 {
		return nil, fmt.Errorf("vector dimension must be positive")
	}

	if writable := (&files.Files{}).IsDirWritable(filepath.Dir(dbPath)); !writable {
		return nil, fmt.Errorf("unable to write to database directory: %s", filepath.Dir(dbPath))

	} else if err := vectorDB.openVectorDB(dbPath, vectorDimensions); err != nil {
		return nil, fmt.Errorf("error opening vector database: %w", err)
	}

	return vectorDB, nil
}

func (vdb *vectorDB) openVectorDB(dbPath string, vectorDimensions int) error {
	// Use a file URI and enable WAL and a busy timeout to reduce "database is locked" errors.
	dsn := fmt.Sprintf(
		"file:%s?_busy_timeout=5000&_journal_mode=WAL&_synchronous=NORMAL&_txlock=immediate&_foreign_keys=on",
		filepath.ToSlash(dbPath),
	)

	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return err
	}

	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	if err := db.Ping(); err != nil {
		db.Close()
		return err
	}

	// sqlite setup sucessfully, initialize default tables
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("error beginning transaction: %w", err)
	}
	defer tx.Rollback()

	createTableSQL := fmt.Sprintf(`
	CREATE TABLE IF NOT EXISTS files (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		filepath TEXT NOT NULL UNIQUE,
		file_hash TEXT NOT NULL,
		modified_at INTEGER
	);

	-- keeps track ordered chunk metadata
	CREATE TABLE IF NOT EXISTS chunks (
		id INTEGER PRIMARY KEY AUTOINCREMENT, -- connects to vectors.id
		file_id INTEGER NOT NULL REFERENCES files(id) ON DELETE CASCADE,
		file_chunk_index INTEGER NOT NULL, -- ordered list of chunks within a file
	UNIQUE(file_id, file_chunk_index)
	);

	CREATE VIRTUAL TABLE IF NOT EXISTS vectors USING vec0(
		id INTEGER PRIMARY KEY, -- connects to chunks.id
		embedding float[%d]
	);

	CREATE VIRTUAL TABLE IF NOT EXISTS chunks_fts USING fts5(
		text,
		chunk_id UNINDEXED
	);

	CREATE TRIGGER IF NOT EXISTS delete_file_chunks
	BEFORE DELETE ON files
	BEGIN
		DELETE FROM vectors WHERE id IN (SELECT id FROM chunks WHERE file_id = OLD.id);
		DELETE FROM chunks_fts WHERE rowid IN (SELECT id FROM chunks WHERE file_id = OLD.id);
		DELETE FROM chunks WHERE file_id = OLD.id;
	END;
	`, vectorDimensions)

	if _, err := tx.Exec(createTableSQL); err != nil {
		db.Close()
		return fmt.Errorf("error creating table: %w", err)
	}

	if err := tx.Commit(); err != nil {
		db.Close()
		return fmt.Errorf("error committing schema: %w", err)
	}

	vdb.sqlite = db
	return nil
}

func (vdb *vectorDB) Close() error {
	if vdb == nil || vdb.sqlite == nil {
		return nil
	}
	err := vdb.sqlite.Close()
	vdb.sqlite = nil
	return err
}

func (vdb *vectorDB) FileHashes() (map[string]string, error) {
	if vdb == nil || vdb.sqlite == nil {
		return nil, fmt.Errorf("vector database is closed")
	}
	rows, err := vdb.sqlite.Query(`SELECT filepath, file_hash FROM files`)
	if err != nil {
		return nil, fmt.Errorf("query indexed file hashes: %w", err)
	}
	defer rows.Close()

	hashes := make(map[string]string)
	for rows.Next() {
		var path, hash string
		if err := rows.Scan(&path, &hash); err != nil {
			return nil, fmt.Errorf("scan indexed file hash: %w", err)
		}
		hashes[path] = hash
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate indexed file hashes: %w", err)
	}
	return hashes, nil
}

func (vdb *vectorDB) FileHash(filepath string) (string, bool, error) {
	if vdb == nil || vdb.sqlite == nil {
		return "", false, fmt.Errorf("vector database is closed")
	}
	var hash string
	err := vdb.sqlite.QueryRow(`SELECT file_hash FROM files WHERE filepath = ?`, filepath).Scan(&hash)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("query file hash for %q: %w", filepath, err)
	}
	return hash, true, nil
}

func (vdb *vectorDB) DeleteFile(filepath string) error {
	if vdb == nil || vdb.sqlite == nil {
		return fmt.Errorf("vector database is closed")
	}
	tx, err := vdb.sqlite.Begin()
	if err != nil {
		return fmt.Errorf("begin deleting indexed file: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`DELETE FROM files WHERE filepath = ?`, filepath); err != nil {
		return fmt.Errorf("delete file metadata: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit file deletion: %w", err)
	}
	return nil
}

func (vdb *vectorDB) DeleteDatabase() error {
	if vdb == nil {
		return nil
	}
	dbPath := vdb.dbPath
	if err := vdb.Close(); err != nil {
		return fmt.Errorf("close vector database before deletion: %w", err)
	}
	for _, suffix := range []string{"", "-wal", "-shm", "-journal"} {
		if err := os.Remove(dbPath + suffix); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("remove vector database file %q: %w", dbPath+suffix, err)
		}
	}
	return nil
}

func (vdb *vectorDB) UpsertFile(data filesInput) error {
	if vdb == nil || vdb.sqlite == nil {
		return fmt.Errorf("vector database is closed")
	}
	preparedVectors := [][]byte{}
	for _, chunk := range data.Chunks {
		normalized, err := normalizeVector(chunk.Vector)
		if err != nil {
			return fmt.Errorf("error normalizing vector: %w", err)
		}

		serialized, err := sqlite_vec.SerializeFloat32(normalized)
		if err != nil {
			return fmt.Errorf("error serializing vector: %w", err)
		}

		preparedVectors = append(preparedVectors, serialized)
	}

	// write to vectorDB
	tx, err := vdb.sqlite.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Delete first so the trigger invalidates old chunk IDs and the replacement gets a new file ID.
	if _, err := tx.Exec(`DELETE FROM files WHERE filepath = ?`, data.Filepath); err != nil {
		return fmt.Errorf("delete previous file metadata: %w", err)
	}

	// write files metadata
	var fileID int64
	err = tx.QueryRow(`
		INSERT INTO files (filepath, file_hash, modified_at)
		VALUES (?1, ?2, ?3)
		RETURNING id;
	`, data.Filepath, data.FileHash, int64(data.ModifiedAt)).Scan(&fileID)
	if err != nil {
		return fmt.Errorf("error upserting file: %w", err)
	}

	// write new chunks and vectors
	insertChunk, err := tx.Prepare(`
		INSERT INTO chunks (file_id, file_chunk_index)
		VALUES (?1, ?2)
		RETURNING id;
	`)
	if err != nil {
		return fmt.Errorf("error preparing chunk insert statement: %w", err)
	}
	defer insertChunk.Close()

	insertVector, err := tx.Prepare(`
		INSERT INTO vectors (id, embedding)
		VALUES (?1, ?2)
	`)
	if err != nil {
		return fmt.Errorf("error preparing vector insert statement: %w", err)
	}
	defer insertVector.Close()
	insertFTS, err := tx.Prepare(`
		INSERT INTO chunks_fts (rowid, text, chunk_id)
		VALUES (?1, ?2, ?1)
	`)
	if err != nil {
		return fmt.Errorf("error preparing chunk text insert statement: %w", err)
	}
	defer insertFTS.Close()

	var chunkID int64
	for i, chunk := range data.Chunks {
		if err := insertChunk.QueryRow(fileID, i).Scan(&chunkID); err != nil {
			return fmt.Errorf("error inserting chunk %d: %w", i, err)
		}
		if _, err := insertVector.Exec(chunkID, preparedVectors[i]); err != nil {
			return fmt.Errorf("error inserting vector %d: %w", i, err)
		}
		if _, err := insertFTS.Exec(chunkID, chunk.Text); err != nil {
			return fmt.Errorf("error inserting chunk text %d: %w", i, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("error committing transaction: %w", err)
	}
	return nil
}

func (vdb *vectorDB) SemanticSearch(queryVector []float32, topK int) ([]searchResult, error) {
	if vdb == nil || vdb.sqlite == nil {
		return nil, fmt.Errorf("vector database is closed")
	}
	if topK <= 0 {
		return nil, fmt.Errorf("top K must be positive")
	}

	normalizedQuery, err := normalizeVector(queryVector)
	if err != nil {
		return nil, fmt.Errorf("error normalizing query vector: %w", err)
	}
	preparedQueryVector, err := sqlite_vec.SerializeFloat32(normalizedQuery)
	if err != nil {
		return nil, fmt.Errorf("error serializing query vector: %w", err)
	}

	rows, err := vdb.sqlite.Query(`
		SELECT
			c.id, f.id, f.filepath, c.file_chunk_index, ft.text, v.distance
		FROM vectors v
		JOIN chunks c ON v.id = c.id
		JOIN files f ON c.file_id = f.id
		JOIN chunks_fts ft ON ft.rowid = c.id
		WHERE v.embedding MATCH ? AND k = ?
		ORDER BY v.distance ASC, c.id ASC;
	`, preparedQueryVector, topK)
	if err != nil {
		return nil, fmt.Errorf("error executing vector search: %w", err)
	}

	defer rows.Close()

	results := make([]searchResult, 0, topK)
	for rows.Next() {
		var result searchResult
		if err := rows.Scan(&result.ChunkID, &result.FileID, &result.Filepath, &result.FileChunkIndex, &result.Text, &result.Distance); err != nil {
			return nil, fmt.Errorf("scan vector search result: %w", err)
		}
		result.HasDistance = true
		results = append(results, result)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate vector search results: %w", err)
	}

	return results, nil
}

func (vdb *vectorDB) LexicalSearch(query string, topK int) ([]searchResult, error) {
	if vdb == nil || vdb.sqlite == nil {
		return nil, fmt.Errorf("vector database is closed")
	}
	if topK <= 0 {
		return nil, fmt.Errorf("top K must be positive")
	}
	matchQuery := makeFTSQuery(query)
	if matchQuery == "" {
		return []searchResult{}, nil
	}

	rows, err := vdb.sqlite.Query(`
		SELECT c.id, f.id, f.filepath, c.file_chunk_index, ft.text
		FROM chunks_fts ft
		JOIN chunks c ON c.id = ft.chunk_id
		JOIN files f ON f.id = c.file_id
		WHERE chunks_fts MATCH ?
		ORDER BY bm25(chunks_fts) ASC, c.id ASC
		LIMIT ?;
	`, matchQuery, topK)
	if err != nil {
		return nil, fmt.Errorf("error executing lexical search: %w", err)
	}
	defer rows.Close()

	results := make([]searchResult, 0, topK)
	for rows.Next() {
		var result searchResult
		if err := rows.Scan(&result.ChunkID, &result.FileID, &result.Filepath, &result.FileChunkIndex, &result.Text); err != nil {
			return nil, fmt.Errorf("scan lexical search result: %w", err)
		}
		results = append(results, result)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate lexical search results: %w", err)
	}
	return results, nil
}

func makeFTSQuery(query string) string {
	terms := strings.FieldsFunc(query, func(character rune) bool {
		return !unicode.IsLetter(character) && !unicode.IsNumber(character)
	})
	for index, term := range terms {
		terms[index] = `"` + strings.ReplaceAll(term, `"`, `""`) + `"`
	}
	return strings.Join(terms, " OR ")
}

func hybridCandidateLimit(topK int) int {
	return topK * 4
}

func reciprocalRankFusion(semantic, lexical []searchResult, topK int) []searchResult {
	byChunkID := make(map[int64]searchResult, len(semantic)+len(lexical))
	addRankedResults := func(results []searchResult) {
		for index, result := range results {
			merged, exists := byChunkID[result.ChunkID]
			if !exists {
				merged = result
				merged.Score = 0
			}
			merged.Score += 1 / float64(reciprocalRankConstant+index+1)
			if result.HasDistance {
				merged.Distance = result.Distance
				merged.HasDistance = true
			}
			byChunkID[result.ChunkID] = merged
		}
	}
	addRankedResults(semantic)
	addRankedResults(lexical)

	results := make([]searchResult, 0, len(byChunkID))
	for _, result := range byChunkID {
		results = append(results, result)
	}
	sort.Slice(results, func(left, right int) bool {
		if results[left].Score != results[right].Score {
			return results[left].Score > results[right].Score
		}
		return results[left].ChunkID < results[right].ChunkID
	})
	if topK >= 0 && len(results) > topK {
		results = results[:topK]
	}
	return results
}

func (vdb *vectorDB) GetAdjacentChunk(filepath string, chunkID int64, shift int32) (*searchResult, error) {
	row := vdb.sqlite.QueryRow(`
		SELECT
			c.id, c.file_id, f.filepath, c.file_chunk_index, ft.text
		FROM chunks c
		JOIN files f ON f.id = c.file_id
		JOIN chunks_fts ft ON ft.rowid = c.id
		WHERE f.filepath = ?1
			AND c.file_chunk_index = (
				SELECT source.file_chunk_index + ?2
				FROM chunks source
				JOIN files source_file ON source_file.id = source.file_id
				WHERE source.id = ?3 AND source_file.filepath = ?1
			);
	`, filepath, shift, chunkID)

	result := searchResult{}
	if err := row.Scan(&result.ChunkID, &result.FileID, &result.Filepath, &result.FileChunkIndex, &result.Text); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("chunk with ID %d and filepath %q not found at shift %d", chunkID, filepath, shift)
		}
		return nil, fmt.Errorf("scan vector: %w", err)
	}

	return &result, nil
}

func normalizeVector[F float32 | float64](vector []F) ([]float32, error) {
	var sumOfSquares F
	for _, value := range vector {
		sumOfSquares += value * value
	}
	if sumOfSquares == 0 {
		return nil, fmt.Errorf("vector must not be zero-length")
	}

	normalized := make([]float32, len(vector))
	magnitude := float32(math.Sqrt(float64(sumOfSquares)))
	for index, value := range vector {
		normalized[index] = float32(value) / magnitude
	}
	return normalized, nil
}
