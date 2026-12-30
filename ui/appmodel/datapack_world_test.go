package appmodel

import (
	"os"
	"path/filepath"
	"testing"

	"plumelauncher/internal/content"
	"plumelauncher/internal/instances"
	"plumelauncher/internal/services"
)

func TestSetModrinthWorldRefreshesDatapackInstalledStatus(t *testing.T) {
	dataRoot := t.TempDir()
	mgr := instances.NewManager(dataRoot, instances.LauncherDefaults{})
	inst, err := mgr.CreateWithLoaderVersion("Worlds", "1.20.1", instances.LoaderQuilt, "0.26.0")
	if err != nil {
		t.Fatal(err)
	}
	instDir, _ := mgr.Dir(inst.ID)
	gameDir := filepath.Join(instDir, ".minecraft")
	sidecar := `{"schemaVersion":1,"items":[{"fileName":"terra.zip","kind":"datapack","world":"New World","projectId":"proj-x","versionId":"v1","source":"modrinth"}]}`
	if err := os.WriteFile(filepath.Join(gameDir, ".plume-content.json"), []byte(sidecar), 0o644); err != nil {
		t.Fatal(err)
	}
	app := NewApp()
	app.ContentSvc = services.NewContentService(dataRoot, mgr)
	app.Modrinth.Set(ModrinthState{
		InstanceID: inst.ID,
		Kind:       "datapack",
		World:      "New World",
		SelectedID: "proj-x",
		Results:    []content.SearchHit{{ProjectID: "proj-x", Title: "Terralith", Installed: true, InstalledVersionID: "v1"}},
	})
	app.SetModrinthWorld("hamba_penat")
	waitFor(t, func() bool {
		st := app.Modrinth.Peek()
		return st.World == "hamba_penat" && len(st.Results) == 1 && !st.Results[0].Installed
	})
	app.SetModrinthWorld("New World")
	waitFor(t, func() bool {
		st := app.Modrinth.Peek()
		return st.World == "New World" && len(st.Results) == 1 && st.Results[0].Installed && st.Results[0].InstalledVersionID == "v1"
	})
}
