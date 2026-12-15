#!/bin/bash
# Download prebuilt libtokenizers.a for the current platform/architecture
# This script should be run before building

set -e

# Configuration
TOKENIZERS_VERSION="v1.27.0"
BASE_URL="https://github.com/daulet/tokenizers/releases/download/${TOKENIZERS_VERSION}"
LIB_DIR="build/libtokenizers"

# Detect platform and architecture
GOOS="${GOOS:-$(go env GOOS)}"
GOARCH="${GOARCH:-$(go env GOARCH)}"

echo "Downloading libtokenizers for ${GOOS}/${GOARCH}..."

# Map Go platform to release asset name
case "${GOOS}/${GOARCH}" in
    linux/amd64)
        ASSET="libtokenizers.linux-x86_64.tar.gz"
        LIB_NAME="libtokenizers.a"
        ;;
    linux/arm64)
        ASSET="libtokenizers.linux-arm64.tar.gz"
        LIB_NAME="libtokenizers.a"
        ;;
    darwin/amd64)
        ASSET="libtokenizers.darwin-x86_64.tar.gz"
        LIB_NAME="libtokenizers.a"
        ;;
    darwin/arm64)
        ASSET="libtokenizers.darwin-arm64.tar.gz"
        LIB_NAME="libtokenizers.a"
        ;;
    windows/amd64)
        ASSET="libtokenizers.windows-x86_64.tar.gz"
        LIB_NAME="tokenizers.lib"
        ;;
    *)
        echo "Unsupported platform: ${GOOS}/${GOARCH}"
        exit 1
        ;;
esac

# Keep libraries for different targets separate so cross-builds cannot reuse
# an archive for the host platform or another architecture.
LIB_DIR="${LIB_DIR}/${GOOS}-${GOARCH}"
mkdir -p "${LIB_DIR}"

# Reuse a library already downloaded for this exact target.
LIB_FILE=$(find "${LIB_DIR}" -type f -name "${LIB_NAME}" -print -quit)
if [ -n "${LIB_FILE}" ] && [ -s "${LIB_FILE}" ]; then
    LIB_PATH=$(dirname "${LIB_FILE}")
    echo "-L${LIB_PATH} -ltokenizers" > "${LIB_DIR}/cgo_ldflags.txt"
    echo "Using existing library: ${LIB_FILE}"
    exit 0
fi

# Download and extract
DOWNLOAD_URL="${BASE_URL}/${ASSET}"
echo "Downloading from ${DOWNLOAD_URL}..."

curl -fL --retry 3 -o "${LIB_DIR}/${ASSET}" "${DOWNLOAD_URL}"
tar -xzf "${LIB_DIR}/${ASSET}" -C "${LIB_DIR}"
rm -f "${LIB_DIR}/${ASSET}"

# Find the static library
LIB_FILE=$(find "${LIB_DIR}" -type f -name "${LIB_NAME}" -print -quit)
if [ -z "${LIB_FILE}" ]; then
    echo "Error: Could not find ${LIB_NAME} in extracted files"
    exit 1
fi

echo "Found library: ${LIB_FILE}"
echo "Library directory: $(dirname "${LIB_FILE}")"

# Output the library path for CGO_LDFLAGS
LIB_PATH=$(dirname "${LIB_FILE}")
echo "-L${LIB_PATH} -ltokenizers" > "${LIB_DIR}/cgo_ldflags.txt"
echo "Run: export CGO_LDFLAGS=\"$(cat ${LIB_DIR}/cgo_ldflags.txt)\""