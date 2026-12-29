package content

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestScanSkipsSymlinkedMod(t *testing.T) {
	mgr, id, gameDir := fixtureManager(t)
	outside := filepath.Join(gameDir, "..", "outside.jar")
	writeFileFixture(t, outside, "outside bytes")
	linkPath := filepath.Join(gameDir, "mods", "link.jar")
	if err := os.Symlink(outside, linkPath); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}

	entries, err := mgr.ListContent(id, KindMod)
	if err != nil {
		t.Fatalf("ListContent: %v", err)
	}
	for _, e := range entries {
		if e.FileName == "link.jar" {
			t.Fatalf("symlinked mod must be skipped, got %+v", entries)
		}
	}
}

func TestListServersCorruptFileErrors(t *testing.T) {
	mgr, id, gameDir := fixtureManager(t)
	writeFileFixture(t, filepath.Join(gameDir, "servers.dat"), "this is not nbt at all.......")

	if _, err := mgr.ListServers(id); !errors.Is(err, ErrValidation) {
		t.Fatalf("corrupt servers.dat err = %v, want ErrValidation", err)
	}
}

func TestImportWorldFromFolder(t *testing.T) {
	mgr, id, gameDir := fixtureManager(t)

	source := filepath.Join(t.TempDir(), "FolderWorld")
	writeFileFixture(t, filepath.Join(source, "level.dat"), "level")
	writeFileFixture(t, filepath.Join(source, "region", "r.0.0.mca"), "chunk")

	target, err := mgr.ImportWorld(context.Background(), id, source, "FolderW")
	if err != nil {
		t.Fatalf("ImportWorld folder: %v", err)
	}
	if target != "FolderW" {
		t.Fatalf("target = %q", target)
	}
	if _, err := os.Stat(filepath.Join(gameDir, "saves", "FolderW", "level.dat")); err != nil {
		t.Fatalf("imported level.dat missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(gameDir, "saves", "FolderW", "region", "r.0.0.mca")); err != nil {
		t.Fatalf("imported chunk missing: %v", err)
	}
}
