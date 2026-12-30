package content

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestScreenshotPNGBytesConvertsJPEGAndPassesPNG(t *testing.T) {
	mgr, id, gameDir := fixtureManager(t)
	pngPath := filepath.Join(gameDir, "screenshots", "shot.png")
	if data, err := mgr.ScreenshotPNGBytes(id, "shot.png"); err != nil || len(data) == 0 || data[0] != 0x89 {
		t.Fatalf("png copy = %d bytes, %v", len(data), err)
	}
	_ = pngPath

	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 200, G: 50, B: 20, A: 255})
	var jpg bytes.Buffer
	if err := jpeg.Encode(&jpg, img, nil); err != nil {
		t.Fatal(err)
	}
	writeFileFixture(t, filepath.Join(gameDir, "screenshots", "photo.jpg"), jpg.String())
	data, err := mgr.ScreenshotPNGBytes(id, "photo.jpg")
	if err != nil {
		t.Fatalf("jpg copy: %v", err)
	}
	if _, err := png.Decode(bytes.NewReader(data)); err != nil {
		t.Fatalf("converted jpg is not valid png: %v", err)
	}

	writeFileFixture(t, filepath.Join(gameDir, "screenshots", "bad.png"), "not an image")
	if _, err := mgr.ScreenshotPNGBytes(id, "bad.png"); !errors.Is(err, ErrValidation) {
		t.Fatalf("bad image err = %v, want ErrValidation", err)
	}
	if _, err := mgr.ScreenshotPNGBytes(id, "missing.png"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing err = %v, want ErrNotFound", err)
	}
}

func TestRevealScreenshotValidatesPathBeforeOpening(t *testing.T) {
	mgr, id, gameDir := fixtureManager(t)
	if err := mgr.RevealScreenshot(id, "../level.dat"); !errors.Is(err, ErrValidation) {
		t.Fatalf("traversal err = %v, want ErrValidation", err)
	}
	if err := mgr.RevealScreenshot(id, "missing.png"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing err = %v, want ErrNotFound", err)
	}
	dir := filepath.Join(gameDir, "screenshots", "folder.png")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := mgr.RevealScreenshot(id, "folder.png"); !errors.Is(err, ErrValidation) {
		t.Fatalf("dir err = %v, want ErrValidation", err)
	}
}
