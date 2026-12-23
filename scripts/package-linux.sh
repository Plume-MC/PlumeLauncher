#!/usr/bin/env bash
# Builds the portable Linux tarball (annex A-14) from the MyGo Linux output.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

VERSION="${VERSION:-$(sed -n 's/^[[:space:]]*"version":[[:space:]]*"\([^"]*\)".*/\1/p' mygo.json | head -1)}"
if [ -z "$VERSION" ]; then
  echo "Error: could not read version from mygo.json" >&2
  exit 1
fi

SRC_DIR="build/linux-amd64"
BINARY="$SRC_DIR/plume-launcher"
TAR_NAME="plume-launcher-${VERSION}-linux-x86_64"
TAR_PATH="$SRC_DIR/$TAR_NAME.tar.gz"

for f in "$BINARY" "$SRC_DIR/plume-launcher.desktop" "$SRC_DIR/plume-launcher.png"; do
  if [ ! -f "$f" ]; then
    echo "Error: missing $f. Run 'make linux' first." >&2
    exit 1
  fi
done

STAGE="$(mktemp -d)"
trap 'rm -rf "$STAGE"' EXIT
mkdir -p "$STAGE/$TAR_NAME"
install -m 0755 "$BINARY" "$STAGE/$TAR_NAME/plume-launcher"
install -m 0644 "$SRC_DIR/plume-launcher.desktop" "$STAGE/$TAR_NAME/plume-launcher.desktop"
install -m 0644 "$SRC_DIR/plume-launcher.png" "$STAGE/$TAR_NAME/plume-launcher.png"
install -m 0644 LICENSE "$STAGE/$TAR_NAME/LICENSE"
tar -czf "$TAR_PATH" -C "$STAGE" "$TAR_NAME"

(
  cd "$SRC_DIR"
  files=(
    "plume-launcher_${VERSION}_amd64.deb"
    "plume-launcher-${VERSION}-1.x86_64.rpm"
    "PKGBUILD"
    "plume-launcher-${VERSION}-linux-amd64.tar.gz"
    "$TAR_NAME.tar.gz"
    "plume-launcher-${VERSION}-linux-x86_64.AppImage"
    "plume-launcher-256x256.png"
    "plume-launcher-512x512.png"
  )
  arch_pkg="plume-launcher-${VERSION}-1-x86_64.pkg.tar.zst"
  if [ -f "$arch_pkg" ]; then
    files+=("$arch_pkg")
  fi
  sha256sum "${files[@]}" > SHA256SUMS
)

echo "Portable tarball: $TAR_PATH"
ls -lh "$TAR_PATH"
