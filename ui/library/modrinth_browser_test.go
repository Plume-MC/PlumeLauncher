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
	if tt.HasText("This pack needs Forge or NeoForge, which is not supported yet.") {
		t.Fatalf("forge pack must no longer show unsupported notice, texts=%q", tt.Texts())
	}
	if !tt.HasText("Install modpack") {
		t.Fatalf("install modpack action missing, texts=%q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestModrinthDetailShowsProjectIcon(t *testing.T) {
	a := appmodel.NewApp()
	png1x1 := []byte{
		0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0x00, 0x00, 0x00, 0x0D,
		0x49, 0x48, 0x44, 0x52, 0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x06, 0x00, 0x00, 0x00, 0x1F, 0x15, 0xC4, 0x89, 0x00, 0x00, 0x00,
		0x0A, 0x49, 0x44, 0x41, 0x54, 0x78, 0x9C, 0x63, 0x00, 0x01, 0x00, 0x00,
		0x05, 0x00, 0x01, 0x0D, 0x0A, 0x2D, 0xB4, 0x00, 0x00, 0x00, 0x00, 0x49,
		0x45, 0x4E, 0x44, 0xAE, 0x42, 0x60, 0x82,
	}
	bmp, err := ui.DecodeBitmap(png1x1)
	if err != nil {
		t.Fatalf("DecodeBitmap fixture: %v", err)
	}
	a.Modrinth.Set(appmodel.ModrinthState{
		Kind:              "mod",
		Sort:              appmodel.ModrinthSortRelevance,
		SelectedID:        "proj-x",
		SelectedSlug:      "x",
		SelectedTitle:     "X Mod",
		SelectedVersionID: "v1",
		Icons:             map[string]*ui.Bitmap{"proj-x": bmp},
		Versions:          []content.Version{{ID: "v1", VersionNumber: "1.0", GameVersions: []string{"1.21.4"}, Loaders: []string{"fabric"}}},
	})
	a.ModrinthOpen.Set(true)

	tt := ui.NewTester(func() { ModrinthBrowserDialog(a) }, 1600, 900)
	tt.Frame()
	if !tt.HasText("X Mod") {
		t.Fatalf("detail title missing, texts=%q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestModrinthBrowserLoadingStates(t *testing.T) {
	a := appmodel.NewApp()
	a.Modrinth.Set(appmodel.ModrinthState{
		Kind:            "mod",
		Sort:            appmodel.ModrinthSortRelevance,
		Loading:         true,
		SelectedID:      "proj-x",
		SelectedTitle:   "X Mod",
		LoadingVersions: true,
	})
	a.ModrinthOpen.Set(true)

	tt := ui.NewTester(func() { ModrinthBrowserDialog(a) }, 1600, 900)
	tt.Frame()
	if !tt.HasText("Searching Modrinth...") {
		t.Fatalf("search loading missing, texts=%q", tt.Texts())
	}
	if !tt.HasText("Loading versions...") {
		t.Fatalf("versions loading missing, texts=%q", tt.Texts())
	}
	if tt.HasText("No compatible versions for this instance.") {
		t.Fatalf("must not flash no-compatible while loading, texts=%q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestModrinthBrowserPagerShowsPages(t *testing.T) {
	a := appmodel.NewApp()
	a.Modrinth.Set(appmodel.ModrinthState{
		Kind:  "mod",
		Sort:  appmodel.ModrinthSortRelevance,
		Page:  1,
		Total: 60, // 3 pages of 25
		Results: []content.SearchHit{
			{ProjectID: "proj-x", Slug: "x", Title: "X Mod", ProjectType: "mod", Downloads: 1200, Description: "Does things"},
		},
	})
	a.ModrinthOpen.Set(true)

	tt := ui.NewTester(func() { ModrinthBrowserDialog(a) }, 1600, 900)
	tt.Frame()
	if !tt.HasText("Page 1 of 3") {
		t.Fatalf("pager missing, texts=%q", tt.Texts())
	}
	if tt.HasText("Per page") || tt.HasText("Load more results") {
		t.Fatalf("old controls must be gone, texts=%q", tt.Texts())
	}
	if err := tt.Click("Page 2"); err != nil {
		t.Fatalf("click Page 2: %v", err)
	}
	if got := a.Modrinth.Peek().Page; got != 2 {
		t.Fatalf("page after click = %d, want 2", got)
	}
	if err := tt.Click("Last page"); err != nil {
		t.Fatalf("click Last: %v", err)
	}
	if got := a.Modrinth.Peek().Page; got != 3 {
		t.Fatalf("page after last = %d, want 3", got)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestModrinthFilterBarChangesVersionAndLoader(t *testing.T) {
	a := appmodel.NewApp()
	a.Modrinth.Set(appmodel.ModrinthState{
		Kind:           "mod",
		Sort:           appmodel.ModrinthSortRelevance,
		Page:           1,
		FilterVersion:  "1.21.4",
		FilterLoader:   "fabric",
		VersionOptions: []string{"1.21.4", "1.20.1"},
	})
	a.ModrinthOpen.Set(true)

	tt := ui.NewTester(func() { ModrinthBrowserDialog(a) }, 1600, 900)
	tt.Frame()
	if !tt.HasText("1.21.4") || !tt.HasText("Fabric") {
		t.Fatalf("filter defaults missing, texts=%q", tt.Texts())
	}
	if err := tt.Click("Loader filter"); err != nil {
		t.Fatalf("open loader filter: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Quilt"); err != nil {
		t.Fatalf("pick Quilt: %v texts=%q", err, tt.Texts())
	}
	tt.Frame()
	if got := a.Modrinth.Peek().FilterLoader; got != "quilt" {
		t.Fatalf("loader filter = %q, want quilt", got)
	}
	if err := tt.Click("Minecraft version filter"); err != nil {
		t.Fatalf("open version filter: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Any version"); err != nil {
		t.Fatalf("pick Any version: %v texts=%q", err, tt.Texts())
	}
	tt.Frame()
	if got := a.Modrinth.Peek().FilterVersion; got != "" {
		t.Fatalf("version filter = %q, want empty (any)", got)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
