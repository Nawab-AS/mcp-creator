package mcpServer

import "testing"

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
