package content

import (
	"archive/zip"
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"plumelauncher/internal/instances"
)

// writeZipFixture writes a zip file with the given entry contents.
func writeZipFixture(t *testing.T, path string, files map[string]string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, body := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

func writeFileFixture(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func writePNGFixture(t *testing.T, path string, w, h int) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: 200, G: 80, B: 40, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

// newContentFixture builds one Fabric instance under a temp data root,
// populated with representative local content under .minecraft. It
// returns the data root, instance ID, and game directory.
func newContentFixture(t *testing.T) (string, string, string) {
	t.Helper()
	dataRoot := t.TempDir()
	instMgr := instances.NewManager(dataRoot, instances.LauncherDefaults{})
	inst, err := instMgr.Create("Content Test", "1.21.4", instances.LoaderFabric)
	if err != nil {
		t.Fatal(err)
	}
	instDir, err := instMgr.Dir(inst.ID)
	if err != nil {
		t.Fatal(err)
	}
	gameDir := filepath.Join(instDir, ".minecraft")

	writeZipFixture(t, filepath.Join(gameDir, "mods", "example.jar"), map[string]string{
		"fabric.mod.json": `{"id":"example","name":"Example Mod","version":"1.2.3"}`,
	})
	writeZipFixture(t, filepath.Join(gameDir, "mods", "disabled.jar.disabled"), map[string]string{
		"fabric.mod.json": `{"id":"offmod","name":"Off Mod","version":"0.1"}`,
	})
	writeFileFixture(t, filepath.Join(gameDir, "mods", "notes.txt"), "plain notes")
	writeZipFixture(t, filepath.Join(gameDir, "resourcepacks", "test-pack.zip"), map[string]string{
		"pack.mcmeta": `{"pack":{"pack_format":34,"description":"test"}}`,
	})
	writeFileFixture(t, filepath.Join(gameDir, "resourcepacks", "folder-pack", "pack.mcmeta"), `{"pack":{"pack_format":34}}`)
	writeFileFixture(t, filepath.Join(gameDir, "shaderpacks", "sakura.zip"), "not really a zip")
	writeFileFixture(t, filepath.Join(gameDir, "saves", "MyWorld", "level.dat"), "leveldata")
	writeZipFixture(t, filepath.Join(gameDir, "saves", "MyWorld", "datapacks", "data-pack.zip"), map[string]string{
		"pack.mcmeta": `{"pack":{"pack_format":48,"description":"dp"}}`,
	})
	writePNGFixture(t, filepath.Join(gameDir, "screenshots", "shot.png"), 2, 3)

	return dataRoot, inst.ID, gameDir
}
