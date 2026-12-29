package content

import (
	"os"
	"path/filepath"
	"testing"

	"plumelauncher/internal/instances"
)

func TestListModsInspectsFabricMetadata(t *testing.T) {
	dataRoot, id, _ := newContentFixture(t)
	mgr := NewManager(dataRoot, instances.NewManager(dataRoot, instances.LauncherDefaults{}))

	entries, err := mgr.ListContent(id, KindMod)
	if err != nil {
		t.Fatalf("ListContent mods: %v", err)
	}
	byName := map[string]Entry{}
	for _, e := range entries {
		byName[e.Name] = e
	}
	ex := byName["example.jar"]
	if ex.ModID != "example" || ex.ModName != "Example Mod" || ex.Version != "1.2.3" {
		t.Errorf("example.jar metadata = %+v", ex)
	}
	off := byName["disabled.jar"]
	if off.ModID != "offmod" {
		t.Errorf("disabled.jar metadata = %+v", off)
	}
}

func TestListModsCorruptJarMarkedNotInspected(t *testing.T) {
	dataRoot, id, gameDir := newContentFixture(t)
	if err := os.WriteFile(filepath.Join(gameDir, "mods", "broken.jar"), []byte("not a zip"), 0o644); err != nil {
		t.Fatal(err)
	}
	mgr := NewManager(dataRoot, instances.NewManager(dataRoot, instances.LauncherDefaults{}))

	entries, err := mgr.ListContent(id, KindMod)
	if err != nil {
		t.Fatalf("ListContent mods: %v", err)
	}
	for _, e := range entries {
		if e.Name == "broken.jar" {
			if e.Valid || e.Issue == "" {
				t.Errorf("broken.jar entry = %+v, want invalid with issue", e)
			}
			return
		}
	}
	t.Fatal("broken.jar missing from scan")
}
