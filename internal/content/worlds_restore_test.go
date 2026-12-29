package content

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestRestoreWorldRoundTrip(t *testing.T) {
	mgr, id, gameDir := fixtureManager(t)

	archive, err := mgr.BackupWorld(context.Background(), id, "MyWorld")
	if err != nil {
		t.Fatalf("BackupWorld: %v", err)
	}
	worldDir := filepath.Join(gameDir, "saves", "MyWorld")
	if err := os.RemoveAll(worldDir); err != nil {
		t.Fatal(err)
	}

	target, err := mgr.RestoreWorld(context.Background(), id, archive)
	if err != nil {
		t.Fatalf("RestoreWorld: %v", err)
	}
	if target != "MyWorld" {
		t.Fatalf("target = %q, want MyWorld", target)
	}
	if _, err := os.Stat(filepath.Join(worldDir, "level.dat")); err != nil {
		t.Fatalf("restored level.dat missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(worldDir, "datapacks", "data-pack.zip")); err != nil {
		t.Fatalf("restored datapack missing: %v", err)
	}

	// Second restore conflicts with the existing world.
	if _, err := mgr.RestoreWorld(context.Background(), id, archive); !errors.Is(err, ErrConflict) {
		t.Fatalf("second restore err = %v, want ErrConflict", err)
	}
}

func TestImportWorldFromZipWithTopFolder(t *testing.T) {
	mgr, id, gameDir := fixtureManager(t)

	zipPath := filepath.Join(t.TempDir(), "world.zip")
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, body := range map[string]string{
		"Imported/level.dat":        "level",
		"Imported/region/r.0.0.mca": "chunk",
	} {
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
	if err := os.WriteFile(zipPath, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}

	target, err := mgr.ImportWorld(context.Background(), id, zipPath, "ImportedW")
	if err != nil {
		t.Fatalf("ImportWorld: %v", err)
	}
	if target != "ImportedW" {
		t.Fatalf("target = %q", target)
	}
	if _, err := os.Stat(filepath.Join(gameDir, "saves", "ImportedW", "level.dat")); err != nil {
		t.Fatalf("imported level.dat missing: %v", err)
	}
}

func TestImportWorldRejectsZipSlip(t *testing.T) {
	mgr, id, gameDir := fixtureManager(t)

	zipPath := filepath.Join(t.TempDir(), "evil.zip")
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("../evil.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte("evil")); err != nil {
		t.Fatal(err)
	}
	w, err = zw.Create("level.dat")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte("level")); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(zipPath, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := mgr.ImportWorld(context.Background(), id, zipPath, "EvilW"); !errors.Is(err, ErrValidation) {
		t.Fatalf("zip-slip import err = %v, want ErrValidation", err)
	}
	if _, err := os.Stat(filepath.Join(gameDir, "saves", "evil.txt")); !os.IsNotExist(err) {
		t.Fatalf("evil.txt escaped into saves, stat err = %v", err)
	}
}
