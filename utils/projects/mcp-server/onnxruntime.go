package mcpServer

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"fmt"
	"io"
	"mcp-creator/utils/files"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	ort "github.com/yalue/onnxruntime_go"
)

var Files *files.Files

func OnnxStartup(onProgressRaw func(string, string, float32)) error {
	onProgress := func(status, message string, progressPercent float32) {
		if onProgressRaw != nil {
			onProgressRaw(status, message, progressPercent)
		}
	}
	if ort.IsInitialized() {
		return nil
	}

	onProgress("start", "Initializing ONNX Runtime", 0)

	// load/save onnxruntime shared library
	onnxBinaryName, err := getOnnxBinaryName()
	if err != nil {
		onProgress("error", "Error getting ONNX Runtime binary name", 0)
		return fmt.Errorf("error getting ONNX Runtime binary name: %w", err)
	}

	Files = &files.Files{}
	onnxBinaryPath := Files.GetFileStoragePath(onnxBinaryName)

	if exists, err := files.Exists(onnxBinaryPath); err != nil {
		onProgress("error", "Error checking ONNX Runtime", 0)
		return fmt.Errorf("error checking is ONNX Runtime binary exists: %w", err)

	} else if !exists { // onnxruntime binary does not exist
		if err := downloadOnnxRuntime(onnxBinaryPath, func(status, message string, progressPercent float32) {
			if status != "complete" {
				onProgress(status, message, progressPercent)
			}
		}); err != nil {
			onProgress("error", "Error downloading ONNX Runtime", 0)
			return fmt.Errorf("error downloading ONNX Runtime: %w", err)
		}
	}

	onProgress("progress", "Initializing ONNX Runtime", 0.95)
	start := time.Now().UnixNano()
	ort.SetSharedLibraryPath(onnxBinaryPath)
	if err := ort.InitializeEnvironment(); err != nil {
		onProgress("error", "Could not initialize ONNX Runtime", 0)
		return fmt.Errorf("error initializing the ONNX Runtime library: %w", err)
	}
	end := time.Now().UnixNano()
	fmt.Printf("Time taken to load environment: %d ms\n", (end-start)/1e6)
	onProgress("complete", "ONNX Runtime started", 1)
	return nil
}

func getOnnxBinaryName() (string, error) {
	OS := runtime.GOOS
	ARCH := runtime.GOARCH
	switch {
	case OS == "windows" && ARCH == "arm64":
		fallthrough
	case OS == "windows" && ARCH == "amd64":
		return "onnxruntime-win-x64-" + onnxRuntimeVersion + ".dll", nil
	case OS == "darwin" && ARCH == "arm64":
		return "onnxruntime-osx-arm64-" + onnxRuntimeVersion + ".dylib", nil
	case OS == "darwin" && ARCH == "amd64":
		return "onnxruntime-osx-x86_64-" + onnxRuntimeVersion + ".dylib", nil
	case OS == "linux" && ARCH == "amd64":
		return "onnxruntime-linux-x64-" + onnxRuntimeVersion + ".so", nil
	case OS == "linux" && ARCH == "arm64":
		return "onnxruntime-linux-aarch64-" + onnxRuntimeVersion + ".so", nil
	default:
		return "", fmt.Errorf("unsupported platform %s/%s", OS, ARCH)
	}
}

func getOnnxArchiveName() (string, error) {
	OS := runtime.GOOS
	ARCH := runtime.GOARCH

	switch {
	case OS == "windows" && ARCH == "amd64":
		return "onnxruntime-win-x64-" + onnxRuntimeVersion + ".zip", nil
	case OS == "darwin" && ARCH == "arm64":
		return "onnxruntime-osx-arm64-" + onnxRuntimeVersion + ".tgz", nil
	case OS == "darwin" && ARCH == "amd64":
		return "onnxruntime-osx-x86_64-" + onnxRuntimeVersion + ".tgz", nil
	case OS == "linux" && ARCH == "amd64":
		return "onnxruntime-linux-x64-" + onnxRuntimeVersion + ".tgz", nil
	case OS == "linux" && ARCH == "arm64":
		return "onnxruntime-linux-aarch64-" + onnxRuntimeVersion + ".tgz", nil
	default:
		return "", fmt.Errorf("unsupported platform %s/%s", OS, ARCH)
	}
}

func downloadOnnxRuntime(targetPath string, onProgressRaw func(string, string, float32)) error {
	onProgress := func(status, message string, progressPercent float32) {
		if onProgressRaw != nil {
			onProgressRaw(status, message, progressPercent)
		}
	}
	onProgress("start", "Downloading ONNX Runtime", 0)
	onnxBinaryName, err := getOnnxBinaryName()
	if err != nil {
		return err
	}

	archiveName, err := getOnnxArchiveName()
	if err != nil {
		return err
	}

	downloadURL := fmt.Sprintf("https://github.com/microsoft/onnxruntime/releases/download/v%s/%s", onnxRuntimeVersion, archiveName)
	archivePath := targetPath + ".archive"
	defer os.Remove(archivePath)

	// 95% progress is downloading the file, 5% extracting the binary
	err = Files.DownloadFile([][2]string{{downloadURL, archivePath}}, func(progress float32) {
		onProgress("progress", "Downloading ONNX Runtime", progress*0.95)
	})

	if err != nil {
		onProgress("error", "Network error", float32(0))
		return err
	}
	onProgress("progress", "Extracting ONNX Runtime", float32(0.95))
	if err := extractRuntime(archivePath, targetPath, onnxBinaryName); err != nil {
		onProgress("error", "Invalid runtime archive", float32(0))
		return err
	}

	onProgress("complete", "ONNX Runtime downloaded and extracted", float32(1))

	return nil
}

func extractRuntime(archivePath string, targetPath string, binaryName string) error {
	if runtime.GOOS == "windows" {
		return extractWindowsRuntime(archivePath, targetPath)
	}
	return extractUnixRuntime(archivePath, targetPath, binaryName)
}

func extractWindowsRuntime(archivePath string, targetPath string) error {
	archive, err := zip.OpenReader(archivePath)
	if err != nil {
		return fmt.Errorf("open ONNX Runtime archive: %w", err)
	}
	defer archive.Close()

	for _, file := range archive.File {
		name := filepath.ToSlash(file.Name)
		if !strings.HasSuffix(name, "/lib/onnxruntime.dll") && !strings.HasSuffix(name, "/lib/onnxruntime_providers_shared.dll") {
			continue
		}
		outputName := filepath.Base(name)
		if outputName == "onnxruntime.dll" {
			outputName = filepath.Base(targetPath)
		}
		if err := extractZipFile(file, filepath.Join(filepath.Dir(targetPath), outputName)); err != nil {
			return err
		}
	}
	if _, err := os.Stat(targetPath); err != nil {
		return fmt.Errorf("ONNX Runtime DLL was not found in archive: %w", err)
	}
	return nil
}

func extractZipFile(file *zip.File, targetPath string) error {
	input, err := file.Open()
	if err != nil {
		return err
	}
	defer input.Close()

	output, err := os.Create(targetPath)
	if err != nil {
		return fmt.Errorf("create %s: %w", targetPath, err)
	}
	if _, err := io.Copy(output, input); err != nil {
		output.Close()
		return fmt.Errorf("extract %s: %w", targetPath, err)
	}
	return output.Close()
}

func extractUnixRuntime(archivePath string, targetPath string, binaryName string) error {
	archiveFile, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer archiveFile.Close()
	gzipReader, err := gzip.NewReader(archiveFile)
	if err != nil {
		return fmt.Errorf("open ONNX Runtime archive: %w", err)
	}
	defer gzipReader.Close()

	reader := tar.NewReader(gzipReader)
	for {
		header, err := reader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("read ONNX Runtime archive: %w", err)
		}
		if header == nil || header.Typeflag == tar.TypeDir {
			continue
		}
		if header.Typeflag != tar.TypeReg && header.Typeflag != tar.TypeRegA {
			continue
		}

		name := filepath.ToSlash(header.Name)
		base := filepath.Base(name)
		if !strings.HasPrefix(base, "libonnxruntime") || strings.Contains(base, "providers_shared") {
			continue
		}
		if !strings.HasSuffix(base, ".dylib") && !strings.HasSuffix(base, ".so") &&
			!strings.Contains(base, ".dylib.") && !strings.Contains(base, ".so.") {
			continue
		}

		output, err := os.Create(targetPath)
		if err != nil {
			return err
		}
		if _, err := io.Copy(output, reader); err != nil {
			output.Close()
			return err
		}
		if err := output.Close(); err != nil {
			return err
		}
		return nil
	}
	return fmt.Errorf("%s was not found in archive", binaryName)
}
