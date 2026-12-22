#!/usr/bin/env bash
# Wraps the MyGo Linux build (make linux) as an AppImage.
# The AppImage decision itself is ADR-M10/Fase 13; this script only
# adapts the old Wails-era packager to the MyGo output layout.
set -euo pipefail

APP_NAME="plume-launcher"
VERSION="${VERSION:-1.2.0}"
SRC_DIR="build/linux-amd64"
APPIMAGE_TOOL="build/tools/appimagetool-x86_64.AppImage"
APPIMAGE_OUT="build/AppImage-out"
DIST_DIR="build/linux-amd64"

if [ ! -f "$SRC_DIR/$APP_NAME" ]; then
    echo "Error: binary not found at $SRC_DIR/$APP_NAME"
    echo "Run 'make linux' (go tool mygo build) first."
    exit 1
fi

if [ ! -x "$APPIMAGE_TOOL" ]; then
    echo "Downloading appimagetool..."
    mkdir -p "$(dirname "$APPIMAGE_TOOL")"
    curl -fSL --retry 3 -o "$APPIMAGE_TOOL.tmp" \
        "https://github.com/AppImage/appimagetool/releases/download/continuous/appimagetool-x86_64.AppImage"
    mv "$APPIMAGE_TOOL.tmp" "$APPIMAGE_TOOL"
fi
chmod +x "$APPIMAGE_TOOL"

rm -rf "$APPIMAGE_OUT"
APPDIR="$APPIMAGE_OUT/$APP_NAME.AppDir"
mkdir -p "$APPDIR/usr/bin"
mkdir -p "$APPDIR/usr/share/applications"
mkdir -p "$APPDIR/usr/share/icons/hicolor/256x256/apps"

cp "$SRC_DIR/$APP_NAME" "$APPDIR/usr/bin/"
cp "$SRC_DIR/$APP_NAME.desktop" "$APPDIR/"
cp "$SRC_DIR/$APP_NAME.png" "$APPDIR/$APP_NAME.png"
cp "$SRC_DIR/$APP_NAME.png" "$APPDIR/usr/share/icons/hicolor/256x256/apps/$APP_NAME.png"

cat > "$APPDIR/AppRun" << 'APPRUN'
#!/usr/bin/env bash
SELF=$(readlink -f "$0")
HERE=${SELF%/*}
export PATH="${HERE}/usr/bin:${PATH}"
export LD_LIBRARY_PATH="${HERE}/usr/lib:${LD_LIBRARY_PATH:-}"
exec "${HERE}/usr/bin/plume-launcher" "$@"
APPRUN
chmod +x "$APPDIR/AppRun"

mkdir -p "$DIST_DIR"
OUTPUT="$DIST_DIR/$APP_NAME-$VERSION-linux-x86_64.AppImage"
ARCH=x86_64 APPIMAGE_EXTRACT_AND_RUN=1 "$APPIMAGE_TOOL" "$APPDIR" "$OUTPUT"
echo "AppImage: $OUTPUT"