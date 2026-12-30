package mcpServer

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestOnnxBinaryNameUsesCanonicalFilename(t *testing.T) {
	tests := []struct {
		goos   string
		goarch string
		want   string
	}{
		{goos: "windows", goarch: "amd64", want: "onnxruntime.dll"},
		{goos: "windows", goarch: "arm64", want: "onnxruntime.dll"},
		{goos: "darwin", goarch: "arm64", want: "libonnxruntime." + onnxRuntimeVersion + ".dylib"},
		{goos: "linux", goarch: "amd64", want: "libonnxruntime.so." + onnxRuntimeVersion},
		{goos: "linux", goarch: "arm64", want: "libonnxruntime.so." + onnxRuntimeVersion},
	}
	for _, test := range tests {
		t.Run(test.goos+"/"+test.goarch, func(t *testing.T) {
			got, err := onnxBinaryName(test.goos, test.goarch)
			if err != nil {
				t.Fatalf("onnxBinaryName() error = %v", err)
			}
			if got != test.want {
				t.Errorf("onnxBinaryName() = %q, want %q", got, test.want)
			}
		})
	}
	if _, err := onnxBinaryName("darwin", "amd64"); err == nil {
		t.Fatal("onnxBinaryName() unexpectedly supports macOS Intel")
	}
}

func TestOnnxProviderName(t *testing.T) {
	tests := []struct {
		goos   string
		goarch string
		want   string
	}{
		{goos: "windows", goarch: "amd64", want: "onnxruntime_providers_shared.dll"},
		{goos: "windows", goarch: "arm64", want: "onnxruntime_providers_shared.dll"},
		{goos: "linux", goarch: "amd64", want: "libonnxruntime_providers_shared.so"},
		{goos: "linux", goarch: "arm64", want: "libonnxruntime_providers_shared.so"},
		{goos: "darwin", goarch: "arm64", want: ""},
	}
	for _, test := range tests {
		t.Run(test.goos+"/"+test.goarch, func(t *testing.T) {
			got, err := onnxProviderName(test.goos, test.goarch)
			if err != nil {
				t.Fatalf("onnxProviderName() error = %v", err)
			}
			if got != test.want {
				t.Errorf("onnxProviderName() = %q, want %q", got, test.want)
			}
		})
	}
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func TestEnsureEmbeddedLibraryExtractsAndVerifies(t *testing.T) {
	data := []byte("fake onnxruntime library")
	target := filepath.Join(t.TempDir(), "libonnxruntime.so")

	if err := ensureEmbeddedLibrary(target, data, sha256Hex(data)); err != nil {
		t.Fatalf("ensureEmbeddedLibrary() error = %v", err)
	}
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("read extracted library: %v", err)
	}
	if string(got) != string(data) {
		t.Fatalf("extracted library = %q, want %q", got, data)
	}
}

func TestEnsureEmbeddedLibraryReusesMatchingFile(t *testing.T) {
	data := []byte("already extracted library")
	target := filepath.Join(t.TempDir(), "libonnxruntime.so")
	if err := os.WriteFile(target, data, 0644); err != nil {
		t.Fatalf("write existing library: %v", err)
	}
	before, err := os.Stat(target)
	if err != nil {
		t.Fatalf("stat existing library: %v", err)
	}

	if err := ensureEmbeddedLibrary(target, data, sha256Hex(data)); err != nil {
		t.Fatalf("ensureEmbeddedLibrary() error = %v", err)
	}
	after, err := os.Stat(target)
	if err != nil {
		t.Fatalf("stat library after reuse: %v", err)
	}
	if !before.ModTime().Equal(after.ModTime()) {
		t.Fatal("ensureEmbeddedLibrary() rewrote a file whose checksum already matched")
	}
}

func TestEnsureEmbeddedLibraryReplacesMismatchedFile(t *testing.T) {
	data := []byte("correct library")
	target := filepath.Join(t.TempDir(), "libonnxruntime.so")
	if err := os.WriteFile(target, []byte("stale library"), 0644); err != nil {
		t.Fatalf("write stale library: %v", err)
	}

	if err := ensureEmbeddedLibrary(target, data, sha256Hex(data)); err != nil {
		t.Fatalf("ensureEmbeddedLibrary() error = %v", err)
	}
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("read replaced library: %v", err)
	}
	if string(got) != string(data) {
		t.Fatalf("replaced library = %q, want %q", got, data)
	}
}

func TestEnsureEmbeddedLibraryRejectsChecksumMismatch(t *testing.T) {
	data := []byte("library bytes")
	target := filepath.Join(t.TempDir(), "libonnxruntime.so")

	err := ensureEmbeddedLibrary(target, data, sha256Hex([]byte("different bytes")))
	if err == nil {
		t.Fatal("ensureEmbeddedLibrary() expected a checksum mismatch error")
	}
}
