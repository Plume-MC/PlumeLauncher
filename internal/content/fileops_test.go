package content

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"plumelauncher/internal/instances"
)

func fixtureManager(t *testing.T) (*Manager, string, string) {
	t.Helper()
	dataRoot, id, gameDir := newContentFixture(t)
	return NewManager(dataRoot, instances.NewManager(dataRoot, instances.LauncherDefaults{})), id, gameDir
}

func TestSetContentEnabledRoundTripPreservesBytes(t *testing.T) {
	mgr, id, gameDir := fixtureManager(t)
	jarPath := filepath.Join(gameDir, "mods", "example.jar")
	before, err := os.ReadFile(jarPath)
	if err != nil {
		t.Fatal(err)
	}

	if err := mgr.SetContentEnabled(id, KindMod, "example.jar", false); err != nil {
		t.Fatalf("disable: %v", err)
	}
	if _, err := os.Stat(jarPath); !os.IsNotExist(err) {
		t.Fatalf("example.jar should be renamed away, stat err = %v", err)
	}
	after, err := os.ReadFile(jarPath + disabledSuffix)
	if err != nil {
		t.Fatalf("read disabled: %v", err)
	}
	if string(before) != string(after) {
		t.Fatal("disable changed file bytes")
	}

	// Disabling again is a no-op.
	if err := mgr.SetContentEnabled(id, KindMod, "example.jar", false); err != nil {
		t.Fatalf("disable again: %v", err)
	}

	if err := mgr.SetContentEnabled(id, KindMod, "example.jar", true); err != nil {
		t.Fatalf("enable: %v", err)
	}
	if _, err := os.Stat(jarPath); err != nil {
		t.Fatalf("example.jar should be back: %v", err)
	}
}

func TestSetContentEnabledConflictWhenTargetExists(t *testing.T) {
	mgr, id, gameDir := fixtureManager(t)
	writeFileFixture(t, filepath.Join(gameDir, "mods", "clash.jar"), "a")
	writeFileFixture(t, filepath.Join(gameDir, "mods", "clash.jar"+disabledSuffix), "b")

	err := mgr.SetContentEnabled(id, KindMod, "clash.jar", false)
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("disable clash err = %v, want ErrConflict", err)
	}
}

func TestRemoveContentAndTraversalGuard(t *testing.T) {
	mgr, id, gameDir := fixtureManager(t)

	if err := mgr.RemoveContent(id, KindMod, "notes.txt"); err != nil {
		t.Fatalf("remove notes: %v", err)
	}
	if _, err := os.Stat(filepath.Join(gameDir, "mods", "notes.txt")); !os.IsNotExist(err) {
		t.Fatalf("notes.txt should be gone, stat err = %v", err)
	}

	if err := mgr.RemoveContent(id, KindMod, "../saves/MyWorld/level.dat"); !errors.Is(err, ErrValidation) {
		t.Fatalf("traversal remove err = %v, want ErrValidation", err)
	}
	if _, err := os.Stat(filepath.Join(gameDir, "saves", "MyWorld", "level.dat")); err != nil {
		t.Fatalf("level.dat must survive traversal attempt: %v", err)
	}
}

func TestDatapackEnableDisableAndRemove(t *testing.T) {
	mgr, id, gameDir := fixtureManager(t)
	dpPath := filepath.Join(gameDir, "saves", "MyWorld", "datapacks", "data-pack.zip")

	if err := mgr.SetDatapackEnabled(id, "MyWorld", "data-pack.zip", false); err != nil {
		t.Fatalf("disable datapack: %v", err)
	}
	if _, err := os.Stat(dpPath + disabledSuffix); err != nil {
		t.Fatalf("disabled datapack missing: %v", err)
	}
	if err := mgr.SetDatapackEnabled(id, "MyWorld", "data-pack.zip", true); err != nil {
		t.Fatalf("enable datapack: %v", err)
	}
	if err := mgr.RemoveDatapack(id, "MyWorld", "data-pack.zip"); err != nil {
		t.Fatalf("remove datapack: %v", err)
	}
	if _, err := os.Stat(dpPath); !os.IsNotExist(err) {
		t.Fatalf("datapack should be removed, stat err = %v", err)
	}
}
