#!/bin/sh
set -eu
REPO="ujjwalvivek/loom"
BINARY="${1:-loom-mario-term}"
INSTALL_DIR="${INSTALL_DIR:-$HOME/.local/bin}"
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)
EXE=""
case "$ARCH" in
  x86_64|amd64) ARCH="amd64"  ;;
  aarch64|arm64) ARCH="arm64"  ;;
  *)
    echo "Unsupported architecture: $ARCH"
    exit 1
    ;;
esac
case "$OS" in
  linux|darwin) ;;
  mingw*|msys*|cygwin*) OS="windows"; EXE=".exe" ;;
  *)
    echo "Unsupported OS: $OS"
    exit 1
    ;;
esac
if command -v sha256sum >/dev/null 2>&1; then
  sha256() { sha256sum "$1" | cut -d' ' -f1; }
elif command -v shasum >/dev/null 2>&1; then
  sha256() { shasum -a 256 "$1" | cut -d' ' -f1; }
else
  echo "ERROR: sha256sum or shasum is needed to check the download."
  exit 1
fi

TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT

echo "Fetching latest release..."
TAG=$(curl -sSf "https://api.github.com/repos/$REPO/releases/latest" | grep '"tag_name"' | cut -d'"' -f4) || {
  echo "ERROR: Could not find any releases."
  exit 1
}
BASE="https://github.com/$REPO/releases/download/$TAG"
curl -fsSL "$BASE/checksums.txt" -o "$TMP/checksums.txt" || {
  echo "ERROR: Failed to download the checksums of release $TAG."
  exit 1
}

# Downloads an archive, checks it and unpacks the binary into $TMP
fetch() {
  archive="$1_${OS}_${ARCH}.tar.gz"
  echo "Downloading $BASE/$archive ..."
  curl -fsSL "$BASE/$archive" -o "$TMP/$archive" || {
    echo "ERROR: Failed to download $BASE/$archive"
    echo "The binary '$BINARY' may not exist for this platform in release $TAG."
    exit 1
  }
  expected=$(awk -v f="$archive" '$2 == f || $2 == "*" f { print $1 }' "$TMP/checksums.txt")
  if [ -z "$expected" ] || [ "$(sha256 "$TMP/$archive")" != "$expected" ]; then
    echo "ERROR: $archive does not match its checksum. Nothing was installed."
    exit 1
  fi
  tar -xzf "$TMP/$archive" -C "$TMP"
}

# The static terminal build needs no libraries, but plays without sound
listed() { grep -q "$1_${OS}_${ARCH}.tar.gz" "$TMP/checksums.txt"; }
loads() {
  [ "$OS" != "linux" ] || { libs=$(ldd "$1" 2>&1) && ! echo "$libs" | grep -q "not found"; }
}
STATIC="loom-mario-term-static"
if [ "$BINARY" = "loom-mario-term" ] && ! listed "$BINARY" && listed "$STATIC"; then
  fetch "$STATIC"
  echo "Installing the static build, which has no sound."
else
  fetch "$BINARY"
  if ! loads "$TMP/$BINARY"; then
    if [ "$BINARY" = "loom-mario-term" ] && listed "$STATIC"; then
      echo "This system lacks libraries the build with sound needs, so installing the static one without sound."
      fetch "$STATIC"
    else
      echo "WARNING: this system lacks libraries that $BINARY needs. To list them: ldd $INSTALL_DIR/$BINARY"
    fi
  fi
fi

mkdir -p "$INSTALL_DIR"
mv "$TMP/$BINARY$EXE" "$INSTALL_DIR/"
chmod +x "$INSTALL_DIR/$BINARY$EXE"
echo ""
echo "$BINARY $TAG installed to:"
echo "  $INSTALL_DIR/$BINARY$EXE"
echo ""
echo "Run it now:  $INSTALL_DIR/$BINARY$EXE"
echo "After restart:  $BINARY"
