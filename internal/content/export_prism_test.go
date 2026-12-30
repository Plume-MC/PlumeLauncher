package content

import (
	"archive/zip"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"plumelauncher/internal/instances"
)

func TestExportPrismRoundTrip(t *testing.T) {
	root, id, gameDir := newContentFixture(t)
	manager := newFixtureManagerForRoot(t, root)
	if err := manager.Instances.UpdateLoaderVersion(id, "0.20.1"); err != nil {
		t.Fatal(err)
	}
	if err := manager.Instances.UpdateSettings(id, instances.Settings{MaxRamMB: instances.IntPtr(3072), MinRamMB: instances.IntPtr(1024)}); err != nil {
		t.Fatal(err)
	}
	writeFileFixture(t, filepath.Join(gameDir, "config", "x.toml"), "cfg=1")
	writeFileFixture(t, filepath.Join(gameDir, "options.txt"), "fov:90")
	dest := filepath.Join(t.TempDir(), "prism-export.zip")
	res, err := manager.ExportInstance(context.Background(), id, ExportOptions{Format: ExportFormatPrism, DestinationPath: dest, IncludeWorlds: true}, nil)
	if err != nil {
		t.Fatalf("ExportInstance: %v", err)
	}
	if res.FileCount == 0 {
		t.Fatal("expected files")
	}
	zr, err := zip.OpenReader(dest)
	if err != nil {
		t.Fatal(err)
	}
	entries := map[string]bool{}
	for _, f := range zr.File {
		entries[f.Name] = true
	}
	zr.Close()
	for _, want := range []string{"instance.cfg", "mmc-pack.json", ".minecraft/mods/example.jar", ".minecraft/options.txt", ".minecraft/saves/MyWorld/level.dat"} {
		if !entries[want] {
			t.Errorf("missing %s", want)
		}
	}
	if entries[".minecraft/screenshots/shot.png"] || entries[".minecraft/logs/latest.log"] {
		t.Error("screenshots/logs must not be exported")
	}

	imported, err := manager.ImportPrism(context.Background(), dest, "From Prism Zip", true, nil)
	if err != nil {
		t.Fatalf("ImportPrism round-trip: %v", err)
	}
	inst, err := manager.Instances.Get(imported.InstanceID)
	if err != nil {
		t.Fatal(err)
	}
	if inst.MCVersion != "1.21.4" || inst.Loader != "fabric" || inst.LoaderVersion != "0.20.1" {
		t.Fatalf("imported = %+v", inst)
	}
	if inst.Settings.MaxRamMB == nil || *inst.Settings.MaxRamMB != 3072 {
		t.Fatalf("settings not round-tripped: %+v", inst.Settings)
	}
	newGame, _ := manager.GameDir(imported.InstanceID)
	if cfg, err := os.ReadFile(filepath.Join(newGame, "config", "x.toml")); err != nil || string(cfg) != "cfg=1" {
		t.Fatalf("config = %q, %v", cfg, err)
	}
	if _, err := os.Stat(filepath.Join(newGame, "saves", "MyWorld", "level.dat")); err != nil {
		t.Fatalf("world not round-tripped: %v", err)
	}
}

func TestExportPrismRejectsMissingLoaderVersion(t *testing.T) {
	root, id, _ := newContentFixture(t)
	manager := newFixtureManagerForRoot(t, root)
	if _, err := manager.ExportInstance(context.Background(), id, ExportOptions{Format: ExportFormatPrism, DestinationPath: filepath.Join(t.TempDir(), "x.zip")}, nil); err == nil {
		t.Fatal("expected error for missing loader version")
	}
}

func TestExportPrismCfgMentionsName(t *testing.T) {
	root, id, _ := newContentFixture(t)
	manager := newFixtureManagerForRoot(t, root)
	if err := manager.Instances.UpdateLoaderVersion(id, "0.20.1"); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(t.TempDir(), "p.zip")
	if _, err := manager.ExportInstance(context.Background(), id, ExportOptions{Format: ExportFormatPrism, DestinationPath: dest}, nil); err != nil {
		t.Fatal(err)
	}
	zr, err := zip.OpenReader(dest)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.Name == "instance.cfg" {
			rc, _ := f.Open()
			buf := make([]byte, f.UncompressedSize64)
			_, _ = rc.Read(buf)
			rc.Close()
			if !strings.Contains(string(buf), "name=Content Test") {
				t.Fatalf("instance.cfg = %q", buf)
			}
			return
		}
	}
	t.Fatal("missing instance.cfg")
}
