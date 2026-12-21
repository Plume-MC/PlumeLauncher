package instances_test

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"plumelauncher/internal/instances"
)

func pngBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: 255, G: 77, B: 46, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestRenameKeepsDirectoryAndTrims(t *testing.T) {
	dir := t.TempDir()
	mgr := instances.NewManager(dir, instances.DefaultLauncherDefaults())
	inst, err := mgr.Create("Old Name", "1.21.4", instances.LoaderVanilla)
	if err != nil {
		t.Fatal(err)
	}
	before, _ := mgr.Dir(inst.ID)
	if err := mgr.Rename(inst.ID, "  New Name  "); err != nil {
		t.Fatalf("Rename: %v", err)
	}
	got, _ := mgr.Get(inst.ID)
	if got.Name != "New Name" {
		t.Fatalf("name = %q", got.Name)
	}
	after, _ := mgr.Dir(inst.ID)
	if before != after {
		t.Fatalf("directory changed: %q -> %q", before, after)
	}
	if err := mgr.Rename(inst.ID, "   "); err == nil {
		t.Fatal("empty name must fail")
	}
}

func TestSetIconCropsResizesAndOmitsWhenEmpty(t *testing.T) {
	dir := t.TempDir()
	mgr := instances.NewManager(dir, instances.DefaultLauncherDefaults())
	inst, _ := mgr.Create("Icon", "1.21.4", instances.LoaderVanilla)
	if strings.Contains(mustReadJSON(t, dir, inst.ID), "iconPath") {
		t.Fatal("iconPath must be omitted when unset")
	}
	if err := mgr.SetIcon(inst.ID, pngBytes(t, 400, 200)); err != nil {
		t.Fatalf("SetIcon: %v", err)
	}
	got, _ := mgr.Get(inst.ID)
	if got.IconPath != "icon.png" {
		t.Fatalf("iconPath = %q", got.IconPath)
	}
	b, err := mgr.IconBytes(inst.ID)
	if err != nil || len(b) == 0 {
		t.Fatalf("IconBytes: %v len=%d", err, len(b))
	}
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 256 || img.Bounds().Dy() != 256 {
		t.Fatalf("icon size = %dx%d, want 256x256", img.Bounds().Dx(), img.Bounds().Dy())
	}
	if err := mgr.ClearIcon(inst.ID); err != nil {
		t.Fatalf("ClearIcon: %v", err)
	}
	got, _ = mgr.Get(inst.ID)
	if got.IconPath != "" {
		t.Fatalf("iconPath after clear = %q", got.IconPath)
	}
	if b, _ := mgr.IconBytes(inst.ID); b != nil {
		t.Fatalf("icon bytes after clear = %d", len(b))
	}
	if _, err := os.Stat(filepath.Join(dir, "instances", "icon", "icon.png")); !os.IsNotExist(err) {
		t.Fatalf("icon.png should be removed: %v", err)
	}
	if err := mgr.SetIcon(inst.ID, []byte("not an image")); err == nil {
		t.Fatal("invalid image must fail")
	}
}

func mustReadJSON(t *testing.T, dir, id string) string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(dir, "instances"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.IsDir() {
			data, err := os.ReadFile(filepath.Join(dir, "instances", e.Name(), "instance.json"))
			if err == nil {
				return string(data)
			}
		}
	}
	t.Fatal("instance.json not found")
	return ""
}
