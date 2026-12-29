package library

import (
	"testing"

	"plumelauncher/internal/content"
	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func TestModrinthBrowserDialogRendersResults(t *testing.T) {
	a := appmodel.NewApp()
	a.Modrinth.Set(appmodel.ModrinthState{
		Kind: "mod",
		Sort: appmodel.ModrinthSortRelevance,
		Results: []content.SearchHit{
			{ProjectID: "proj-x", Slug: "x", Title: "X Mod", ProjectType: "mod", Downloads: 1200, Description: "Does things"},
		},
	})
	a.ModrinthOpen.Set(true)

	tt := ui.NewTester(func() { ModrinthBrowserDialog(a) }, 1600, 900)
	tt.Frame()
	if !tt.HasText("Modrinth") || !tt.HasText("X Mod") {
		t.Fatalf("browser missing results, texts=%q", tt.Texts())
	}
	if !a.ModrinthOpen.Peek() {
		t.Fatal("dialog should start open")
	}
	if err := tt.Click("Shader packs"); err != nil {
		t.Fatalf("click Shader packs chip: %v texts=%q", err, tt.Texts())
	}
	tt.Frame()
	if a.Modrinth.Peek().Kind != "shaderpack" {
		t.Fatalf("kind after chip = %q, want shaderpack", a.Modrinth.Peek().Kind)
	}
	if err := tt.Click("Close Modrinth browser"); err != nil {
		t.Fatalf("close click: %v texts=%q", err, tt.Texts())
	}
	if a.ModrinthOpen.Peek() {
		t.Fatal("dialog should be closed after close click")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestModrinthDetailVersionPickerAndUpdateLabel(t *testing.T) {
	a := appmodel.NewApp()
	a.Modrinth.Set(appmodel.ModrinthState{
		Kind:              "mod",
		Sort:              appmodel.ModrinthSortRelevance,
		SelectedID:        "proj-x",
		SelectedSlug:      "x",
		SelectedTitle:     "X Mod",
		SelectedVersionID: "v1",
		Results: []content.SearchHit{
			{ProjectID: "proj-x", Slug: "x", Title: "X Mod", ProjectType: "mod", Installed: true, InstalledVersionID: "v1"},
		},
		Versions: []content.Version{
			{ID: "v2", VersionNumber: "2.0", GameVersions: []string{"1.21.4"}, Loaders: []string{"fabric"}},
			{ID: "v1", VersionNumber: "1.0", GameVersions: []string{"1.21.4"}, Loaders: []string{"fabric"}},
		},
	})
	a.ModrinthOpen.Set(true)

	tt := ui.NewTester(func() { ModrinthBrowserDialog(a) }, 1600, 900)
	tt.Frame()
	if !tt.HasText("2.0") || !tt.HasText("1.0") {
		t.Fatalf("versions missing, texts=%q", tt.Texts())
	}
	// v1 is selected and installed, so the primary action is disabled.
	// Switching to v2 turns it into Update.
	if err := tt.Click("2.0"); err != nil {
		t.Fatalf("click version 2.0: %v texts=%q", err, tt.Texts())
	}
	tt.Frame()
	if a.Modrinth.Peek().SelectedVersionID != "v2" {
		t.Fatalf("selected version = %q, want v2", a.Modrinth.Peek().SelectedVersionID)
	}
	if !tt.HasText("Update") {
		t.Fatalf("update action missing, texts=%q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
	_ = content.KindMod
}

func TestModrinthPackUnsupportedLoaderGate(t *testing.T) {
	a := appmodel.NewApp()
	a.Modrinth.Set(appmodel.ModrinthState{
		Kind:              "modpack",
		Sort:              appmodel.ModrinthSortRelevance,
		SelectedID:        "pack-1",
		SelectedSlug:      "demo-pack",
		SelectedTitle:     "Demo Pack",
		SelectedVersionID: "packv-forge",
		Versions: []content.Version{
			{ID: "packv-forge", VersionNumber: "1.0", GameVersions: []string{"1.21.4"}, Loaders: []string{"forge"}},
		},
	})
	a.ModrinthOpen.Set(true)

	tt := ui.NewTester(func() { ModrinthBrowserDialog(a) }, 1600, 900)
	tt.Frame()
	if !tt.HasText("This pack needs Forge or NeoForge, which is not supported yet.") {
		t.Fatalf("unsupported loader notice missing, texts=%q", tt.Texts())
	}
	if !tt.HasText("Install modpack") {
		t.Fatalf("install modpack action missing, texts=%q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
