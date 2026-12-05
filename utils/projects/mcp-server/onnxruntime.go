package mcpServer

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mcp-creator/utils/files"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	ort "github.com/yalue/onnxruntime_go"
)

var Files *files.Files

type pypiRelease struct {
	URLs []pypiWheel `json:"urls"`
}

type pypiWheel struct {
	Filename string `json:"filename"`
	URL      string `json:"url"`
	Digests  struct {
		SHA256 string `json:"sha256"`
	} `json:"digests"`
}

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

func getOnnxWheel() (pypiWheel, error) {
	metadataURL := fmt.Sprintf("https://pypi.org/pypi/onnxruntime/%s/json", onnxRuntimeVersion)
	client := &http.Client{Timeout: 30 * time.Second}
	return findOnnxWheel(client, metadataURL, runtime.GOOS, runtime.GOARCH)
}

func findOnnxWheel(client *http.Client, metadataURL, goos, goarch string) (pypiWheel, error) {
	if !supportedOnnxPlatform(goos, goarch) {
		return pypiWheel{}, fmt.Errorf("unsupported platform %s/%s", goos, goarch)
	}
	response, err := client.Get(metadataURL)
	if err != nil {
		return pypiWheel{}, fmt.Errorf("query PyPI for ONNX Runtime: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return pypiWheel{}, fmt.Errorf("query PyPI for ONNX Runtime: unexpected status %s", response.Status)
	}

	var release pypiRelease
	if err := json.NewDecoder(io.LimitReader(response.Body, 4<<20)).Decode(&release); err != nil {
		return pypiWheel{}, fmt.Errorf("decode PyPI release metadata: %w", err)
	}
	for _, wheel := range release.URLs {
		if !wheelSupportsPlatform(wheel.Filename, goos, goarch) {
			continue
		}
		parsedURL, err := url.Parse(wheel.URL)
		if err != nil || parsedURL.Scheme != "https" || parsedURL.Host != "files.pythonhosted.org" || parsedURL.User != nil {
			return pypiWheel{}, fmt.Errorf("PyPI returned an invalid wheel URL for %s", wheel.Filename)
		}
		digest := strings.TrimSpace(wheel.Digests.SHA256)
		decodedDigest, err := hex.DecodeString(digest)
		if err != nil || len(decodedDigest) != sha256.Size {
			return pypiWheel{}, fmt.Errorf("PyPI did not provide a valid SHA-256 digest for %s", wheel.Filename)
		}
		wheel.Digests.SHA256 = digest
		return wheel, nil
	}
	return pypiWheel{}, fmt.Errorf("PyPI has no compatible ONNX Runtime wheel for %s/%s", goos, goarch)
}

func supportedOnnxPlatform(goos, goarch string) bool {
	_, err := onnxBinaryName(goos, goarch)
	return err == nil
}

func wheelSupportsPlatform(filename, goos, goarch string) bool {
	if !strings.HasPrefix(filename, "onnxruntime-") || !strings.HasSuffix(filename, ".whl") {
		return false
	}
	parts := strings.Split(strings.TrimSuffix(filename, ".whl"), "-")
	if len(parts) < 5 {
		return false
	}
	for _, platformTag := range strings.Split(parts[len(parts)-1], ".") {
		if platformTagSupports(platformTag, goos, goarch) {
			return true
		}
	}
	return false
}

func platformTagSupports(tag, goos, goarch string) bool {
	switch goos {
	case "windows":
		return (goarch == "amd64" && tag == "win_amd64") || (goarch == "arm64" && tag == "win_arm64")
	case "linux":
		archTag := map[string]string{"amd64": "x86_64", "arm64": "aarch64"}[goarch]
		if archTag == "" {
			return false
		}
		if tag == "manylinux2014_"+archTag {
			return true
		}
		prefix := "manylinux_2_"
		suffix := "_" + archTag
		if !strings.HasPrefix(tag, prefix) || !strings.HasSuffix(tag, suffix) {
			return false
		}
		glibcMinor, err := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(tag, prefix), suffix))
		return err == nil && glibcMinor <= 28
	case "darwin":
		if goarch != "arm64" {
			return false
		}
		if strings.HasSuffix(tag, "_universal2") {
			tag = strings.TrimSuffix(tag, "_universal2")
		} else if !strings.HasSuffix(tag, "_arm64") {
			return false
		} else {
			tag = strings.TrimSuffix(tag, "_arm64")
		}
		parts := strings.Split(strings.TrimPrefix(tag, "macosx_"), "_")
		if len(parts) != 2 || !strings.HasPrefix(tag, "macosx_") {
			return false
		}
		major, majorErr := strconv.Atoi(parts[0])
		minor, minorErr := strconv.Atoi(parts[1])
		return majorErr == nil && minorErr == nil && (major < 14 || (major == 14 && minor == 0))
	default:
		return false
	}
}

func downloadOnnxRuntime(targetPath string, onProgressRaw func(string, string, float32)) error {
	onProgress := func(status, message string, progressPercent float32) {
		if onProgressRaw != nil {
			onProgressRaw(status, message, progressPercent)
		}
	}
	onProgress("start", "Downloading ONNX Runtime", 0)
	wheel, err := getOnnxWheel()
	if err != nil {
		return err
	}

	archivePath := targetPath + ".whl"
	defer os.Remove(archivePath)

	err = Files.DownloadFile([][2]string{{wheel.URL, archivePath}}, func(progress float32) {
		onProgress("progress", "Downloading ONNX Runtime", progress*0.95)
	})

	if err != nil {
		onProgress("error", "Network error", float32(0))
		return err
	}
	if err := verifySHA256(archivePath, wheel.Digests.SHA256); err != nil {
		onProgress("error", "Invalid ONNX Runtime wheel checksum", float32(0))
		return err
	}
	onProgress("progress", "Extracting ONNX Runtime", float32(0.95))
	if err := extractRuntime(archivePath, targetPath); err != nil {
		onProgress("error", "Invalid runtime archive", float32(0))
		return err
	}

	onProgress("complete", "ONNX Runtime downloaded and extracted", float32(1))

	return nil
}

func extractRuntime(archivePath, targetPath string) error {
	archive, err := zip.OpenReader(archivePath)
	if err != nil {
		return fmt.Errorf("open ONNX Runtime wheel: %w", err)
	}
	defer archive.Close()

	var runtimePath, providerPath string
	switch runtime.GOOS {
	case "windows":
		runtimePath = "onnxruntime/capi/onnxruntime.dll"
		providerPath = "onnxruntime/capi/onnxruntime_providers_shared.dll"
	case "darwin":
		runtimePath = "onnxruntime/capi/libonnxruntime." + onnxRuntimeVersion + ".dylib"
	case "linux":
		runtimePath = "onnxruntime/capi/libonnxruntime.so." + onnxRuntimeVersion
		providerPath = "onnxruntime/capi/libonnxruntime_providers_shared.so"
	default:
		return fmt.Errorf("unsupported platform %s/%s", runtime.GOOS, runtime.GOARCH)
	}

	members := make(map[string]*zip.File)
	for _, file := range archive.File {
		members[filepath.ToSlash(file.Name)] = file
	}
	runtimeFile := members[runtimePath]
	if runtimeFile == nil {
		return fmt.Errorf("ONNX Runtime library %s was not found in wheel", runtimePath)
	}
	var providerFile *zip.File
	if providerPath != "" {
		providerFile = members[providerPath]
		if providerFile == nil {
			return fmt.Errorf("ONNX Runtime provider library %s was not found in wheel", providerPath)
		}
	}

	providerTarget := ""
	if providerFile != nil {
		providerTarget = filepath.Join(filepath.Dir(targetPath), filepath.Base(providerPath))
		if err := extractZipFile(providerFile, providerTarget); err != nil {
			return err
		}
	}
	if err := extractZipFile(runtimeFile, targetPath); err != nil {
		if providerTarget != "" {
			_ = os.Remove(providerTarget)
		}
		return err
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
		_ = os.Remove(targetPath)
		return fmt.Errorf("extract %s: %w", targetPath, err)
	}
	return output.Close()
}

func verifySHA256(path, expected string) error {
	archive, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open downloaded ONNX Runtime wheel: %w", err)
	}
	defer archive.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, archive); err != nil {
		return fmt.Errorf("hash downloaded ONNX Runtime wheel: %w", err)
	}
	actual := hex.EncodeToString(hash.Sum(nil))
	if !strings.EqualFold(actual, expected) {
		return fmt.Errorf("ONNX Runtime wheel checksum mismatch: got %s, expected %s", actual, expected)
	}
	return nil
}
