package content

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"plumelauncher/internal/instances"
)

func newFixtureManagerForRoot(t *testing.T, dataRoot string) *Manager {
	t.Helper()
	mgr := instances.NewManager(dataRoot, instances.LauncherDefaults{})
	return NewManager(dataRoot, mgr)
}

func TestExportPlumeArchiveCollectsAllowedContent(t *testing.T) {
	root, id, gameDir := newContentFixture(t)
	manager := newFixtureManagerForRoot(t, root)
	settings := instances.Settings{
		MaxRamMB: instances.IntPtr(4096), MinRamMB: instances.IntPtr(1024),
		WindowMode: instances.StringPtr("windowed"), JavaPath: instances.StringPtr("/secret/java"),
	}
	if err := manager.Instances.UpdateSettings(id, settings); err != nil {
		t.Fatal(err)
	}
	writeFileFixture(t, filepath.Join(gameDir, "options.txt"), "fov:90")
	writeFileFixture(t, filepath.Join(gameDir, "config", "x.toml"), "cfg=1")
	writeFileFixture(t, filepath.Join(gameDir, "logs", "latest.log"), "log")

	dest := filepath.Join(t.TempDir(), "out.plume.zip")
	res, err := manager.ExportInstance(context.Background(), id, ExportOptions{Format: ExportFormatPlume, DestinationPath: dest}, nil)
	if err != nil {
		t.Fatalf("ExportInstance: %v", err)
	}
	if res.FileCount == 0 || res.Path != dest {
		t.Fatalf("result = %+v", res)
	}
	zr, err := zip.OpenReader(dest)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	entries := map[string]bool{}
	for _, f := range zr.File {
		entries[f.Name] = true
	}
	for _, want := range []string{"manifest.json", "payload/mods/example.jar", "payload/config/x.toml", "payload/options.txt"} {
		if !entries[want] {
			t.Errorf("archive missing %s", want)
		}
	}
	if entries["payload/saves/MyWorld/level.dat"] {
		t.Error("worlds must be excluded by default")
	}
	if entries["payload/screenshots/shot.png"] || entries["payload/logs/latest.log"] {
		t.Error("screenshots/logs must never be exported")
	}

	var m PlumeArchiveManifest
	for _, f := range zr.File {
		if f.Name == "manifest.json" {
			rc, _ := f.Open()
			err := json.NewDecoder(rc).Decode(&m)
			rc.Close()
			if err != nil {
				t.Fatal(err)
			}
		}
	}
	if m.Instance.GameVersion != "1.21.4" || m.Instance.Loader != "fabric" || m.Settings.MaxRamMB == nil || *m.Settings.MaxRamMB != 4096 {
		t.Fatalf("manifest = %+v", m)
	}
	raw, _ := os.ReadFile(dest)
	_ = raw
}

func TestExportPlumeArchiveIncludesWorldsWhenRequested(t *testing.T) {
	root, id, _ := newContentFixture(t)
	manager := newFixtureManagerForRoot(t, root)
	dest := filepath.Join(t.TempDir(), "worlds.plume.zip")
	if _, err := manager.ExportInstance(context.Background(), id, ExportOptions{Format: ExportFormatPlume, DestinationPath: dest, IncludeWorlds: true}, nil); err != nil {
		t.Fatal(err)
	}
	zr, err := zip.OpenReader(dest)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	foundWorld, foundDatapack := false, false
	for _, f := range zr.File {
		if f.Name == "payload/saves/MyWorld/level.dat" {
			foundWorld = true
		}
		if f.Name == "payload/saves/MyWorld/datapacks/data-pack.zip" {
			foundDatapack = true
		}
	}
	if !foundWorld || !foundDatapack {
		t.Fatalf("world=%v datapack=%v, want both present", foundWorld, foundDatapack)
	}
}

func TestExportedPlumeManifestHasNoSecrets(t *testing.T) {
	root, id, gameDir := newContentFixture(t)
	manager := newFixtureManagerForRoot(t, root)
	settings := instances.Settings{
		JavaPath: instances.StringPtr("/secret/java"), WrapperCommand: instances.StringPtr("wrapper --token=abc"),
	}
	if err := manager.Instances.UpdateSettings(id, settings); err != nil {
		t.Fatal(err)
	}
	_ = gameDir
	dest := filepath.Join(t.TempDir(), "out.plume.zip")
	if _, err := manager.ExportInstance(context.Background(), id, ExportOptions{Format: ExportFormatPlume, DestinationPath: dest}, nil); err != nil {
		t.Fatal(err)
	}
	zr, err := zip.OpenReader(dest)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.Name != "manifest.json" {
			continue
		}
		rc, _ := f.Open()
		buf := make([]byte, f.UncompressedSize64)
		_, _ = rc.Read(buf)
		rc.Close()
		s := string(buf)
		for _, secret := range []string{"/secret/java", "wrapper", "token"} {
			if contains(s, secret) {
				t.Errorf("manifest leaked %q: %s", secret, s)
			}
		}
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func TestExportInstanceRejectsUnknownFormat(t *testing.T) {
	root, id, _ := newContentFixture(t)
	manager := newFixtureManagerForRoot(t, root)
	if _, err := manager.ExportInstance(context.Background(), id, ExportOptions{Format: "rar", DestinationPath: filepath.Join(t.TempDir(), "x.zip")}, nil); !errors.Is(err, ErrValidation) {
		t.Fatalf("err = %v, want ErrValidation", err)
	}
	if _, err := manager.ExportInstance(context.Background(), "missing", ExportOptions{Format: ExportFormatPlume, DestinationPath: filepath.Join(t.TempDir(), "x.zip")}, nil); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing instance err = %v, want ErrNotFound", err)
	}
}
