package library

import (
	"testing"

	"plumelauncher/internal/content"
	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func TestCreateDialogBannerAndHint(t *testing.T) {
	a := appmodel.NewApp()
	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	tt.Click("New Instance")
	tt.Frame()
	// Banner title falls back to "New instance", meta shows loader,
	// footer explains why Create is disabled.
	for _, want := range []string{"New instance", "Vanilla", "Add a name to continue", "Isolated install under your game data root."} {
		if !tt.HasText(want) {
			t.Fatalf("missing %q, texts %q", want, tt.Texts())
		}
	}
	// Typed name drives the banner title live (via the name signal).
	a.Create.Update(func(c appmodel.CreateState) appmodel.CreateState {
		c.Name = "Survival"
		c.Version = "1.21"
		return c
	})
	tt.Frame()
	if !tt.HasText("Survival") {
		t.Fatalf("banner must show typed name, texts %q", tt.Texts())
	}
	if !tt.HasText("Ready to create") {
		t.Fatalf("hint must say ready, texts %q", tt.Texts())
	}
	// Switching loader reveals the loader-version hint path.
	a.SetCreateLoader("fabric")
	tt.Frame()
	if !tt.HasText("Fabric") {
		t.Fatalf("banner meta must show Fabric, texts %q", tt.Texts())
	}
	if !tt.HasText("Pick a Minecraft version") {
		t.Fatalf("hint after loader switch, texts %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestCreateDialogModrinthModeToggle(t *testing.T) {
	a := appmodel.NewApp()
	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	if err := tt.Click("New Instance"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Isolated install under your game data root.") {
		t.Fatalf("manual form missing, texts=%q", tt.Texts())
	}
	if err := tt.Click("Modrinth"); err != nil {
		t.Fatalf("click Modrinth source: %v texts=%q", err, tt.Texts())
	}
	tt.Frame()
	if a.Create.Peek().Mode != appmodel.CreateModeModrinth {
		t.Fatalf("mode = %q, want modrinth", a.Create.Peek().Mode)
	}
	if !tt.HasText("Install a Modrinth modpack as a new instance") || !tt.HasText("Search Modrinth") {
		t.Fatalf("modrinth view missing, texts=%q", tt.Texts())
	}
	if !tt.HasText("Minecraft version filter") {
		t.Fatalf("modpacks need a version filter, texts=%q", tt.Texts())
	}
	if err := tt.Click("Manual"); err != nil {
		t.Fatalf("click Manual source: %v texts=%q", err, tt.Texts())
	}
	tt.Frame()
	if a.Create.Peek().Mode == appmodel.CreateModeModrinth {
		t.Fatalf("mode = %q, want manual", a.Create.Peek().Mode)
	}
	if !tt.HasText("Isolated install under your game data root.") {
		t.Fatalf("manual form missing after switching back, texts=%q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestCreateDialogModrinthShowsSelectedPack(t *testing.T) {
	a := appmodel.NewApp()
	a.OpenCreate()
	a.SetCreateMode(appmodel.CreateModeModrinth)
	a.Modrinth.Set(appmodel.ModrinthState{
		Kind:              "modpack",
		Sort:              appmodel.ModrinthSortRelevance,
		Page:              1,
		ForCreate:         true,
		SelectedID:        "pack-1",
		SelectedSlug:      "demo-pack",
		SelectedTitle:     "Demo Pack",
		SelectedVersionID: "v1",
		Versions:          []content.Version{{ID: "v1", VersionNumber: "1.0", GameVersions: []string{"1.21.4"}, Loaders: []string{"fabric"}}},
	})
	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	tt.Frame()
	if !tt.HasText("Demo Pack") || !tt.HasText("1.0") {
		t.Fatalf("selected pack/version missing, texts=%q", tt.Texts())
	}
	if !tt.HasText("Install modpack") {
		t.Fatalf("install modpack action missing, texts=%q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestCreateModrinthShowsPackInstallBanner(t *testing.T) {
	a := appmodel.NewApp()
	a.OpenCreate()
	a.SetCreateMode(appmodel.CreateModeModrinth)
	a.PackInstall.Set(appmodel.PackInstallState{Active: true, PackTitle: "Demo Pack", Version: "1.0", Done: 5 << 20, Total: 10 << 20})
	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	tt.Frame()
	for _, want := range []string{"Installing modpack", "Demo Pack · 1.0", "Downloading 5.0 MB of 10.0 MB", "Cancel install"} {
		if !tt.HasText(want) {
			t.Errorf("create dialog missing %q, texts %q", want, tt.Texts())
		}
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
