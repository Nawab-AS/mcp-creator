package mcpServer

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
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

func TestWheelSupportsPlatformTagsAcrossPythonABIs(t *testing.T) {
	tests := []struct {
		filename string
		goos     string
		goarch   string
		want     bool
	}{
		{"onnxruntime-1.30.0-cp312-cp312-win_amd64.whl", "windows", "amd64", true},
		{"onnxruntime-1.30.0-cp314-cp314-win_arm64.whl", "windows", "arm64", true},
		{"onnxruntime-1.30.0-cp313-cp313-macosx_14_0_arm64.whl", "darwin", "arm64", true},
		{"onnxruntime-1.30.0-cp312-cp312-manylinux_2_17_x86_64.whl", "linux", "amd64", true},
		{"onnxruntime-1.30.0-cp311-cp311-manylinux_2_28_aarch64.whl", "linux", "arm64", true},
		{"onnxruntime-1.30.0-cp311-cp311-manylinux_2_34_x86_64.whl", "linux", "amd64", false},
		{"onnxruntime-1.30.0-cp311-cp311-macosx_15_0_arm64.whl", "darwin", "arm64", false},
		{"onnxruntime-1.30.0-cp311-cp311-macosx_14_0_x86_64.whl", "darwin", "amd64", false},
	}
	for _, test := range tests {
		t.Run(test.filename, func(t *testing.T) {
			if got := wheelSupportsPlatform(test.filename, test.goos, test.goarch); got != test.want {
				t.Errorf("wheelSupportsPlatform() = %t, want %t", got, test.want)
			}
		})
	}
}

func TestFindOnnxWheelSelectsCompatibleWheelAndTrimsDigest(t *testing.T) {
	compatible := testWheel(
		"onnxruntime-1.30.0-cp312-cp312-manylinux_2_17_x86_64.whl",
		"https://files.pythonhosted.org/packages/runtime.whl",
		"  "+strings.Repeat("a", 64)+"\n",
	)
	incompatible := testWheel(
		"onnxruntime-1.30.0-cp311-cp311-manylinux_2_28_aarch64.whl",
		"https://files.pythonhosted.org/packages/arm.whl",
		strings.Repeat("b", 64),
	)
	server := metadataServer(t, http.StatusOK, incompatible, compatible)
	defer server.Close()

	wheel, err := findOnnxWheel(server.Client(), server.URL, "linux", "amd64")
	if err != nil {
		t.Fatalf("findOnnxWheel() error = %v", err)
	}
	if wheel.Filename != compatible.Filename {
		t.Errorf("selected %q, want %q", wheel.Filename, compatible.Filename)
	}
	if wheel.Digests.SHA256 != strings.Repeat("a", 64) {
		t.Errorf("digest was not trimmed: %q", wheel.Digests.SHA256)
	}
}

func TestFindOnnxWheelRejectsMissingCompatibleWheel(t *testing.T) {
	server := metadataServer(t, http.StatusOK, testWheel(
		"onnxruntime-1.30.0-cp311-cp311-manylinux_2_28_aarch64.whl",
		"https://files.pythonhosted.org/packages/arm.whl",
		strings.Repeat("a", 64),
	))
	defer server.Close()

	if _, err := findOnnxWheel(server.Client(), server.URL, "linux", "amd64"); err == nil {
		t.Fatal("findOnnxWheel() unexpectedly found a compatible wheel")
	}
}

func TestFindOnnxWheelRejectsInvalidURLs(t *testing.T) {
	for _, test := range []struct {
		name string
		url  string
	}{
		{name: "wrong host", url: "https://example.com/runtime.whl"},
		{name: "insecure scheme", url: "http://files.pythonhosted.org/runtime.whl"},
	} {
		t.Run(test.name, func(t *testing.T) {
			server := metadataServer(t, http.StatusOK, testWheel(
				"onnxruntime-1.30.0-cp312-cp312-manylinux_2_28_x86_64.whl",
				test.url,
				strings.Repeat("a", 64),
			))
			defer server.Close()

			if _, err := findOnnxWheel(server.Client(), server.URL, "linux", "amd64"); err == nil {
				t.Fatal("findOnnxWheel() unexpectedly accepted invalid URL")
			}
		})
	}
}

func TestFindOnnxWheelRejectsInvalidDigest(t *testing.T) {
	server := metadataServer(t, http.StatusOK, testWheel(
		"onnxruntime-1.30.0-cp312-cp312-manylinux_2_28_x86_64.whl",
		"https://files.pythonhosted.org/runtime.whl",
		strings.Repeat("z", 64),
	))
	defer server.Close()

	if _, err := findOnnxWheel(server.Client(), server.URL, "linux", "amd64"); err == nil {
		t.Fatal("findOnnxWheel() unexpectedly accepted a non-hex digest")
	}
}

func TestFindOnnxWheelRejectsNonOKResponse(t *testing.T) {
	server := metadataServer(t, http.StatusServiceUnavailable)
	defer server.Close()

	if _, err := findOnnxWheel(server.Client(), server.URL, "linux", "amd64"); err == nil {
		t.Fatal("findOnnxWheel() unexpectedly accepted a non-200 response")
	}
}

func testWheel(filename, downloadURL, digest string) pypiWheel {
	wheel := pypiWheel{Filename: filename, URL: downloadURL}
	wheel.Digests.SHA256 = digest
	return wheel
}

func metadataServer(t *testing.T, status int, wheels ...pypiWheel) *httptest.Server {
	t.Helper()
	metadata, err := json.Marshal(pypiRelease{URLs: wheels})
	if err != nil {
		t.Fatal(err)
	}
	return httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(status)
		_, _ = writer.Write(metadata)
	}))
}
