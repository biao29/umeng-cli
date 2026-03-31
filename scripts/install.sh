#!/usr/bin/env bash
# umeng-cli installer
# Usage: curl -fsSL https://raw.githubusercontent.com/biao29/umeng-cli/main/scripts/install.sh | bash
set -euo pipefail

REPO="biao29/umeng-cli"
BINARY="umeng"
INSTALL_DIR="${UMENG_BIN_DIR:-$HOME/.local/bin}"

# Detect OS and architecture
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)

case "$ARCH" in
  x86_64|amd64) ARCH="amd64" ;;
  aarch64|arm64) ARCH="arm64" ;;
  *) echo "Unsupported architecture: $ARCH" >&2; exit 1 ;;
esac

case "$OS" in
  darwin|linux) ;;
  *) echo "Unsupported OS: $OS" >&2; exit 1 ;;
esac

# Fetch latest version via redirect (no API rate limit)
echo "Fetching latest version..."
VERSION=$(curl -sI "https://github.com/$REPO/releases/latest" | grep -i '^location:' | sed 's/.*tag\///' | tr -d '\r\n' || true)
if [ -z "$VERSION" ]; then
  echo "Failed to determine latest version" >&2
  exit 1
fi
echo "Latest version: $VERSION"

# Strip leading 'v' for filename
VERSION_NUM="${VERSION#v}"

FILENAME="umeng-cli_${VERSION_NUM}_${OS}_${ARCH}.tar.gz"
DOWNLOAD_URL="https://github.com/${REPO}/releases/download/${VERSION}/${FILENAME}"
CHECKSUMS_URL="https://github.com/${REPO}/releases/download/${VERSION}/checksums.txt"

TMPDIR=$(mktemp -d)
trap 'rm -rf "$TMPDIR"' EXIT

echo "Downloading ${FILENAME}..."
curl -fsSL "$DOWNLOAD_URL" -o "$TMPDIR/$FILENAME"
curl -fsSL "$CHECKSUMS_URL" -o "$TMPDIR/checksums.txt"

# Verify SHA256 checksum
echo "Verifying checksum..."
cd "$TMPDIR"
EXPECTED=$(grep "$FILENAME" checksums.txt | awk '{print $1}')
if [ -z "$EXPECTED" ]; then
  echo "ERROR: Checksum not found for $FILENAME" >&2
  exit 1
fi
ACTUAL=$(sha256sum "$FILENAME" 2>/dev/null || shasum -a 256 "$FILENAME")
ACTUAL=$(echo "$ACTUAL" | awk '{print $1}')
if [ "$EXPECTED" != "$ACTUAL" ]; then
  echo "ERROR: Checksum mismatch!" >&2
  echo "  Expected: $EXPECTED" >&2
  echo "  Actual:   $ACTUAL" >&2
  exit 1
fi
echo "Checksum verified."

# Extract and install
tar -xzf "$FILENAME"
mkdir -p "$INSTALL_DIR"
cp "$BINARY" "$INSTALL_DIR/$BINARY"
chmod +x "$INSTALL_DIR/$BINARY"

echo ""
echo "umeng-cli ${VERSION} installed to $INSTALL_DIR/$BINARY"

# Check if install dir is in PATH
if ! echo "$PATH" | tr ':' '\n' | grep -qx "$INSTALL_DIR"; then
  echo ""
  echo "Add $INSTALL_DIR to your PATH:"
  SHELL_NAME=$(basename "${SHELL:-bash}")
  case "$SHELL_NAME" in
    zsh)  echo "  echo 'export PATH=\"$INSTALL_DIR:\$PATH\"' >> ~/.zshrc && source ~/.zshrc" ;;
    fish) echo "  fish_add_path $INSTALL_DIR" ;;
    *)    echo "  echo 'export PATH=\"$INSTALL_DIR:\$PATH\"' >> ~/.bashrc && source ~/.bashrc" ;;
  esac
fi

echo ""
echo "Run 'umeng --help' to get started."
