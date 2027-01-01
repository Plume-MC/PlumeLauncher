package content

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPlumeExportImportRoundTrip(t *testing.T) {
	root, id, gameDir := newContentFixture(t)
	manager := newFixtureManagerForRoot(t, root)
	writeFileFixture(t, filepath.Join(gameDir, "options.txt"), "fov:90")
	writeFileFixture(t, filepath.Join(gameDir, "config", "x.toml"), "cfg=1")
	archive := filepath.Join(t.TempDir(), "instance.plume.zip")
	if _, err := manager.ExportInstance(context.Background(), id, ExportOptions{Format: ExportFormatPlume, DestinationPath: archive}, nil); err != nil {
		t.Fatal(err)
	}
	before, _ := manager.Instances.List()
	res, err := manager.ImportPlumeArchive(context.Background(), archive, "Imported Copy", nil)
	if err != nil {
		t.Fatalf("ImportPlumeArchive: %v", err)
	}
	after, _ := manager.Instances.List()
	if len(after) != len(before)+1 || res.InstanceID == "" || res.InstanceName != "Imported Copy" {
		t.Fatalf("after=%d before=%d result=%+v", len(after), len(before), res)
	}
	inst, err := manager.Instances.Get(res.InstanceID)
	if err != nil {
		t.Fatal(err)
	}
	if inst.MCVersion != "1.21.4" || inst.Loader != "fabric" || inst.Settings.MaxRamMB != nil {
		t.Fatalf("imported instance = %+v", inst)
	}
	newGame, err := manager.GameDir(res.InstanceID)
	if err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"mods/example.jar", "resourcepacks/test-pack.zip", "config/x.toml", "options.txt"} {
		if _, err := os.Stat(filepath.Join(newGame, filepath.FromSlash(rel))); err != nil {
			t.Errorf("missing imported %s: %v", rel, err)
		}
	}
	if _, err := os.Stat(filepath.Join(newGame, "saves", "MyWorld")); !os.IsNotExist(err) {
		t.Errorf("worlds should not be imported by default: %v", err)
	}
}

func TestPlumeImportIncludesWorldsWhenExported(t *testing.T) {
	root, id, _ := newContentFixture(t)
	manager := newFixtureManagerForRoot(t, root)
	archive := filepath.Join(t.TempDir(), "worlds.plume.zip")
	if _, err := manager.ExportInstance(context.Background(), id, ExportOptions{Format: ExportFormatPlume, DestinationPath: archive, IncludeWorlds: true}, nil); err != nil {
		t.Fatal(err)
	}
	res, err := manager.ImportPlumeArchive(context.Background(), archive, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	newGame, _ := manager.GameDir(res.InstanceID)
	if _, err := os.Stat(filepath.Join(newGame, "saves", "MyWorld", "level.dat")); err != nil {
		t.Fatalf("world not imported: %v", err)
	}
}

func buildPlumeZip(t *testing.T, path string, manifest string, entries map[string]string) {
	t.Helper()
	files := map[string]string{"manifest.json": manifest}
	for k, v := range entries {
		files[k] = v
	}
	writeZipFixture(t, path, files)
}

func TestImportPlumeArchiveRejectsBadPayloadAndLeavesNoInstance(t *testing.T) {
	root, _, _ := newContentFixture(t)
	manager := newFixtureManagerForRoot(t, root)
	before, _ := manager.Instances.List()
	badManifest := strings.Replace(validPlumeManifest, "`"+strings.Repeat("a", 64)+"`", "`"+strings.Repeat("a", 64)+"`", 1)
	zipPath := filepath.Join(t.TempDir(), "bad.plume.zip")
	buildPlumeZip(t, zipPath, badManifest, map[string]string{"payload/mods/a.jar": "wrong-size"})
	if _, err := manager.ImportPlumeArchive(context.Background(), zipPath, "", nil); !errors.Is(err, ErrValidation) {
		t.Fatalf("bad payload err = %v, want ErrValidation", err)
	}
	after, _ := manager.Instances.List()
	if len(after) != len(before) {
		t.Fatalf("instances changed after failed import: %d -> %d", len(before), len(after))
	}
	entries, _ := os.ReadDir(filepath.Join(root, "cache", "import-staging"))
	if len(entries) != 0 {
		t.Fatalf("staging left behind: %v", entries)
	}
}

func TestImportPlumeArchiveRejectsExtraEntryAndUnsupportedLoader(t *testing.T) {
	root, _, _ := newContentFixture(t)
	manager := newFixtureManagerForRoot(t, root)
	zipPath := filepath.Join(t.TempDir(), "extra.plume.zip")
	zipPath2 := filepath.Join(t.TempDir(), "unsupported.plume.zip")
	body := "0123456789"
	manifest := strings.Replace(validPlumeManifest, "`"+strings.Repeat("a", 64)+"`", "`"+sha256Hex(body)+"`", 1)
	manifest = strings.Replace(manifest, "`"+strings.Repeat("b", 64)+"`", "`"+sha256Hex("abcde")+"`", 1)
	buildPlumeZip(t, zipPath, manifest, map[string]string{
		"payload/mods/a.jar": body, "payload/config/x.toml": "abcde", "payload/extra.txt": "x",
	})
	if _, err := manager.ImportPlumeArchive(context.Background(), zipPath, "", nil); !errors.Is(err, ErrValidation) {
		t.Fatalf("extra entry err = %v", err)
	}
	forge := strings.Replace(manifest, `"loader":"fabric"`, `"loader":"liteloader"`, 1)
	buildPlumeZip(t, zipPath2, forge, map[string]string{"payload/mods/a.jar": body, "payload/config/x.toml": "abcde"})
	if _, err := manager.ImportPlumeArchive(context.Background(), zipPath2, "", nil); !errors.Is(err, ErrUnsupportedLoader) {
		t.Fatalf("forge err = %v, want ErrUnsupportedLoader", err)
	}
	entries, _ := os.ReadDir(filepath.Join(root, "cache", "import-staging"))
	if len(entries) != 0 {
		t.Fatalf("staging left behind: %v", entries)
	}
}

func TestImportPlumeArchiveCancelledLeavesNothing(t *testing.T) {
	root, id, _ := newContentFixture(t)
	manager := newFixtureManagerForRoot(t, root)
	archive := filepath.Join(t.TempDir(), "instance.plume.zip")
	if _, err := manager.ExportInstance(context.Background(), id, ExportOptions{Format: ExportFormatPlume, DestinationPath: archive}, nil); err != nil {
		t.Fatal(err)
	}
	before, _ := manager.Instances.List()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := manager.ImportPlumeArchive(ctx, archive, "", nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel err = %v, want context.Canceled", err)
	}
	after, _ := manager.Instances.List()
	if len(after) != len(before) {
		t.Fatalf("instances changed after cancel")
	}
}

func TestVerifyPlumeArchiveRejectsMissingFile(t *testing.T) {
	root, id, _ := newContentFixture(t)
	manager := newFixtureManagerForRoot(t, root)
	archive := filepath.Join(t.TempDir(), "instance.plume.zip")
	if _, err := manager.ExportInstance(context.Background(), id, ExportOptions{Format: ExportFormatPlume, DestinationPath: archive}, nil); err != nil {
		t.Fatal(err)
	}
	// Rebuild archive without one payload file.
	zr, err := zip.OpenReader(archive)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, f := range zr.File {
		if f.Name == "payload/mods/example.jar" {
			continue
		}
		rc, _ := f.Open()
		buf := make([]byte, f.UncompressedSize64)
		_, _ = rc.Read(buf)
		rc.Close()
		files[f.Name] = string(buf)
	}
	zr.Close()
	missing := filepath.Join(t.TempDir(), "missing.plume.zip")
	writeZipFixture(t, missing, files)
	if _, err := manager.ImportPlumeArchive(context.Background(), missing, "", nil); !errors.Is(err, ErrValidation) {
		t.Fatalf("missing payload err = %v", err)
	}
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}
