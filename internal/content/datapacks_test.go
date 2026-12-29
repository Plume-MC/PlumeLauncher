package content

import (
	"os"
	"path/filepath"
	"testing"

	"plumelauncher/internal/instances"
)

func TestListDatapacksValidatesPackMcmeta(t *testing.T) {
	dataRoot, id, _ := newContentFixture(t)
	mgr := NewManager(dataRoot, instances.NewManager(dataRoot, instances.LauncherDefaults{}))

	entries, err := mgr.ListDatapacks(id)
	if err != nil {
		t.Fatalf("ListDatapacks: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("entries = %+v, want 1", entries)
	}
	e := entries[0]
	if e.World != "MyWorld" || e.Name != "data-pack.zip" || !e.Valid || e.PackFormat != 48 {
		t.Errorf("datapack entry = %+v", e)
	}
}

func TestListDatapacksMarksInvalidDatapacks(t *testing.T) {
	dataRoot, id, gameDir := newContentFixture(t)
	writeZipFixture(t, filepath.Join(gameDir, "saves", "MyWorld", "datapacks", "no-meta.zip"), map[string]string{
		"data.json": `{}`,
	})
	if err := os.WriteFile(filepath.Join(gameDir, "saves", "MyWorld", "datapacks", "broken.zip"), []byte("nope"), 0o644); err != nil {
		t.Fatal(err)
	}
	mgr := NewManager(dataRoot, instances.NewManager(dataRoot, instances.LauncherDefaults{}))

	entries, err := mgr.ListDatapacks(id)
	if err != nil {
		t.Fatalf("ListDatapacks: %v", err)
	}
	byName := map[string]Entry{}
	for _, e := range entries {
		byName[e.Name] = e
	}
	if e := byName["no-meta.zip"]; e.Valid || e.Issue == "" {
		t.Errorf("no-meta.zip = %+v, want invalid with issue", e)
	}
	if e := byName["broken.zip"]; e.Valid || e.Issue == "" {
		t.Errorf("broken.zip = %+v, want invalid with issue", e)
	}
}
