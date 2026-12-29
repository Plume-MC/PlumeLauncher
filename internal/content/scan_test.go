package content

import (
	"testing"

	"plumelauncher/internal/instances"
)

func TestListContentModsScansEnabledAndDisabled(t *testing.T) {
	dataRoot, id, _ := newContentFixture(t)
	mgr := NewManager(dataRoot, instances.NewManager(dataRoot, instances.LauncherDefaults{}))

	entries, err := mgr.ListContent(id, KindMod)
	if err != nil {
		t.Fatalf("ListContent mods: %v", err)
	}
	byFile := map[string]Entry{}
	for _, e := range entries {
		byFile[e.FileName] = e
	}
	ex, ok := byFile["example.jar"]
	if !ok || !ex.Enabled || ex.Name != "example.jar" {
		t.Errorf("example.jar entry = %+v ok=%v", ex, ok)
	}
	dis, ok := byFile["disabled.jar.disabled"]
	if !ok || dis.Enabled || dis.Name != "disabled.jar" {
		t.Errorf("disabled.jar.disabled entry = %+v ok=%v", dis, ok)
	}
	if _, ok := byFile["notes.txt"]; !ok {
		t.Errorf("notes.txt should be listed as unknown content, got %v", byFile)
	}
}

func TestListContentPacksIncludeFolders(t *testing.T) {
	dataRoot, id, _ := newContentFixture(t)
	mgr := NewManager(dataRoot, instances.NewManager(dataRoot, instances.LauncherDefaults{}))

	entries, err := mgr.ListContent(id, KindResourcePack)
	if err != nil {
		t.Fatalf("ListContent resourcepacks: %v", err)
	}
	var folder *Entry
	for i := range entries {
		if entries[i].Name == "folder-pack" {
			folder = &entries[i]
		}
	}
	if folder == nil || !folder.IsDir {
		t.Errorf("folder-pack should be listed as a directory entry: %+v", entries)
	}
}

func TestListContentRejectsUnsupportedKindAndInstance(t *testing.T) {
	dataRoot, id, _ := newContentFixture(t)
	mgr := NewManager(dataRoot, instances.NewManager(dataRoot, instances.LauncherDefaults{}))
	if _, err := mgr.ListContent(id, KindDatapack); err == nil {
		t.Fatal("datapack kind must go through ListDatapacks")
	}
	if _, err := mgr.ListContent("no-such-instance", KindMod); err == nil {
		t.Fatal("unknown instance must error")
	}
}
