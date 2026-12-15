package mcpServer

import "testing"

func TestSequenceWithSpecialTokensPreservesContentIDsAndTypeIDs(t *testing.T) {
	inputIDs, typeIDs := sequenceWithSpecialTokens(
		[]uint32{42, 43, 44},
		[]uint32{0, 1, 1},
		101,
		102,
	)

	wantInputIDs := []int32{101, 42, 43, 44, 102}
	wantTypeIDs := []int32{0, 0, 1, 1, 0}
	if len(inputIDs) != len(wantInputIDs) || len(typeIDs) != len(wantTypeIDs) {
		t.Fatalf("sequenceWithSpecialTokens() = (%v, %v), want (%v, %v)", inputIDs, typeIDs, wantInputIDs, wantTypeIDs)
	}
	for index, want := range wantInputIDs {
		if inputIDs[index] != want {
			t.Fatalf("inputIDs = %v, want %v", inputIDs, wantInputIDs)
		}
	}
	for index, want := range wantTypeIDs {
		if typeIDs[index] != want {
			t.Fatalf("typeIDs = %v, want %v", typeIDs, wantTypeIDs)
		}
	}
}

func TestTextFromByteOffsetsUsesUTF8BytePositions(t *testing.T) {
	text := "café 日本語"
	start := uint(len("café "))
	end := uint(len(text))

	got, err := textFromByteOffsets(text, start, end)
	if err != nil {
		t.Fatalf("textFromByteOffsets() error = %v", err)
	}
	if want := "日本語"; got != want {
		t.Fatalf("textFromByteOffsets() = %q, want %q", got, want)
	}
}

func TestTextFromByteOffsetsRejectsInvalidRange(t *testing.T) {
	if _, err := textFromByteOffsets("hello", 4, 6); err == nil {
		t.Fatal("textFromByteOffsets() expected an error for an out-of-range offset")
	}
}
