package mcpServer

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"mcp-creator/engine/files"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	ort "github.com/yalue/onnxruntime_go"
)

var Files *files.Files

func OnnxStartup(onProgressRaw func(PhaseType, string, float32)) error {
	onProgress := func(status PhaseType, message string, progressPercent float32) {
		if onProgressRaw != nil {
			onProgressRaw(status, message, progressPercent)
		}
	}
	if ort.IsInitialized() {
		return nil
	}

	onProgress(PhaseStart, "Initializing ONNX Runtime", 0)

	onnxBinaryName, err := getOnnxBinaryName()
	if err != nil {
		onProgress(PhaseError, "Error getting ONNX Runtime binary name", 0)
		return fmt.Errorf("error getting ONNX Runtime binary name: %w", err)
	}

	Files = &files.Files{}
	onnxBinaryPath := Files.GetFileStoragePath(onnxBinaryName)

	onProgress(PhaseProgress, "Extracting ONNX Runtime", 0.5)
	if err := ensureEmbeddedLibrary(onnxBinaryPath, onnxRuntimeLibrary, onnxRuntimeSHA256); err != nil {
		onProgress(PhaseError, "Error extracting ONNX Runtime", 0)
		return fmt.Errorf("error extracting ONNX Runtime: %w", err)
	}
	if providerName, err := onnxProviderName(runtime.GOOS, runtime.GOARCH); err != nil {
		onProgress(PhaseError, "Error getting ONNX Runtime provider name", 0)
		return fmt.Errorf("error getting ONNX Runtime provider name: %w", err)
	} else if providerName != "" {
		providerPath := filepath.Join(filepath.Dir(onnxBinaryPath), providerName)
		if err := ensureEmbeddedLibrary(providerPath, onnxRuntimeProviderLibrary, onnxRuntimeProviderSHA256); err != nil {
			onProgress(PhaseError, "Error extracting ONNX Runtime provider library", 0)
			return fmt.Errorf("error extracting ONNX Runtime provider library: %w", err)
		}
	}

	onProgress(PhaseProgress, "Initializing ONNX Runtime", 0.95)
	start := time.Now().UnixNano()
	ort.SetSharedLibraryPath(onnxBinaryPath)
	if err := ort.InitializeEnvironment(); err != nil {
		onProgress(PhaseError, "Could not initialize ONNX Runtime", 0)
		return fmt.Errorf("error initializing the ONNX Runtime library: %w", err)
	}
	end := time.Now().UnixNano()
	fmt.Printf("Time taken to load environment: %d ms\n", (end-start)/1e6)
	onProgress(PhaseComplete, "ONNX Runtime started", 1)
	return nil
}

// ensureEmbeddedLibrary writes data to targetPath unless a file with a
// matching SHA-256 already exists there. After writing, the extracted file
// is re-hashed and compared against expectedSHA256; a mismatch is an error.
func ensureEmbeddedLibrary(targetPath string, data []byte, expectedSHA256 string) error {
	if matches, err := fileMatchesSHA256(targetPath, expectedSHA256); err != nil {
		return err
	} else if matches {
		return nil
	}

	if err := writeFileAtomic(targetPath, data); err != nil {
		return err
	}

	matches, err := fileMatchesSHA256(targetPath, expectedSHA256)
	if err != nil {
		return err
	}
	if !matches {
		return fmt.Errorf("extracted ONNX Runtime library checksum mismatch for %s", targetPath)
	}
	return nil
}

func writeFileAtomic(targetPath string, data []byte) error {
	dir := filepath.Dir(targetPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create directory %s: %w", dir, err)
	}
	tmp, err := os.CreateTemp(dir, ".onnxruntime-*")
	if err != nil {
		return fmt.Errorf("create temp file in %s: %w", dir, err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("write %s: %w", tmpPath, err)
	}
	if err := tmp.Chmod(0755); err != nil {
		tmp.Close()
		return fmt.Errorf("chmod %s: %w", tmpPath, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close %s: %w", tmpPath, err)
	}
	if err := os.Rename(tmpPath, targetPath); err != nil {
		return fmt.Errorf("rename %s to %s: %w", tmpPath, targetPath, err)
	}
	return nil
}

func fileMatchesSHA256(path, expected string) (bool, error) {
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, fmt.Errorf("open %s: %w", path, err)
	}
	defer file.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return false, fmt.Errorf("hash %s: %w", path, err)
	}
	actual := hex.EncodeToString(hash.Sum(nil))
	return strings.EqualFold(actual, expected), nil
}

func getOnnxBinaryName() (string, error) {
	return onnxBinaryName(runtime.GOOS, runtime.GOARCH)
}

func onnxBinaryName(goos, goarch string) (string, error) {
	switch {
	case goos == "windows" && goarch == "arm64", goos == "windows" && goarch == "amd64":
		return "onnxruntime.dll", nil
	case goos == "darwin" && goarch == "arm64":
		return "libonnxruntime." + onnxRuntimeVersion + ".dylib", nil
	case goos == "linux" && goarch == "amd64":
		return "libonnxruntime.so." + onnxRuntimeVersion, nil
	case goos == "linux" && goarch == "arm64":
		return "libonnxruntime.so." + onnxRuntimeVersion, nil
	default:
		return "", fmt.Errorf("unsupported platform %s/%s", goos, goarch)
	}
}

func onnxProviderName(goos, goarch string) (string, error) {
	switch {
	case goos == "windows" && (goarch == "amd64" || goarch == "arm64"):
		return "onnxruntime_providers_shared.dll", nil
	case goos == "linux" && (goarch == "amd64" || goarch == "arm64"):
		return "libonnxruntime_providers_shared.so", nil
	case goos == "darwin" && goarch == "arm64":
		return "", nil
	default:
		return "", fmt.Errorf("unsupported platform %s/%s", goos, goarch)
	}
}
