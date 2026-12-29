package library

import (
	"testing"
	"time"

	"plumelauncher/internal/content"
	"plumelauncher/internal/instances"
	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func TestContentTabListsModsAndSwitches(t *testing.T) {
	a := appmodel.NewApp()
	a.SetInstances([]instances.Instance{
		{ID: "a", Name: "Alpha", MCVersion: "1.21.4", Loader: instances.LoaderFabric, State: instances.StateReady, CreatedAt: time.Now()},
	})
	a.Content.Set(appmodel.ContentState{
		InstanceID: "a",
		Tab:        appmodel.ContentTabMods,
		Entries: []content.Entry{
			{Kind: content.KindMod, Name: "example.jar", FileName: "example.jar", Enabled: true, Valid: true, ModID: "example", ModName: "Example Mod", Version: "1.2.3"},
		},
	})

	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	if err := tt.Click("Instance settings"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Settings") {
		t.Fatalf("missing Settings tab, texts=%q", tt.Texts())
	}
	if !tt.HasText("Example Mod") {
		t.Fatalf("missing mod entry, texts=%q", tt.Texts())
	}
	if !tt.HasText("Disable") || !tt.HasText("Remove") {
		t.Fatalf("missing row actions, texts=%q", tt.Texts())
	}

	if err := tt.Click("Worlds"); err != nil {
		t.Fatalf("click Worlds tab: %v texts=%q", err, tt.Texts())
	}
	tt.Frame()
	if !tt.HasText("No worlds listed yet.") {
		t.Fatalf("worlds placeholder missing, texts=%q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestContentScreenshotsTabListsEntries(t *testing.T) {
	a := appmodel.NewApp()
	a.SetInstances([]instances.Instance{
		{ID: "a", Name: "Alpha", MCVersion: "1.21.4", Loader: instances.LoaderFabric, State: instances.StateReady, CreatedAt: time.Now()},
	})
	a.Content.Set(appmodel.ContentState{
		InstanceID: "a",
		Tab:        appmodel.ContentTabScreenshots,
		Screenshots: []content.Screenshot{
			{Name: "shot.png", Width: 2, Height: 3},
		},
	})

	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	if err := tt.Click("Instance settings"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("shot.png") {
		t.Fatalf("missing screenshot entry, texts=%q", tt.Texts())
	}
	if !tt.HasText("Open") || !tt.HasText("Remove") {
		t.Fatalf("missing screenshot actions, texts=%q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestContentTabsEmptyStates(t *testing.T) {
	a := appmodel.NewApp()
	a.SetInstances([]instances.Instance{
		{ID: "a", Name: "Alpha", MCVersion: "1.21.4", Loader: instances.LoaderFabric, State: instances.StateReady, CreatedAt: time.Now()},
	})
	a.Content.Set(appmodel.ContentState{InstanceID: "a", Tab: appmodel.ContentTabMods})

	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	if err := tt.Click("Instance settings"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("No mods installed.") {
		t.Fatalf("mods empty state missing, texts=%q", tt.Texts())
	}

	steps := []struct{ tab, want string }{
		{"Resource packs", "No resource packs installed."},
		{"Shader packs", "No shader packs installed."},
		{"Datapacks", "No datapacks installed."},
		{"Servers", "No servers listed yet."},
		{"Screenshots", "No screenshots yet."},
	}
	for _, step := range steps {
		if err := tt.Click(step.tab); err != nil {
			t.Fatalf("click %s: %v texts=%q", step.tab, err, tt.Texts())
		}
		tt.Frame()
		if !tt.HasText(step.want) {
			t.Fatalf("after %s want %q, texts=%q", step.tab, step.want, tt.Texts())
		}
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestDetailSettingsIsDefaultTab(t *testing.T) {
	a := appmodel.NewApp()
	a.SetInstances([]instances.Instance{
		{ID: "a", Name: "Alpha", MCVersion: "1.21.4", Loader: instances.LoaderFabric, State: instances.StateReady, CreatedAt: time.Now()},
	})

	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	if err := tt.Click("Instance settings"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Identity") || !tt.HasText("Memory") {
		t.Fatalf("settings tab should be default and visible, texts=%q", tt.Texts())
	}

	if err := tt.Click("Mods"); err != nil {
		t.Fatalf("click Mods tab: %v texts=%q", err, tt.Texts())
	}
	tt.Frame()
	if !tt.HasText("No mods installed.") {
		t.Fatalf("mods tab body missing, texts=%q", tt.Texts())
	}

	if err := tt.Click("Settings"); err != nil {
		t.Fatalf("click Settings tab: %v texts=%q", err, tt.Texts())
	}
	tt.Frame()
	if !tt.HasText("Identity") {
		t.Fatalf("settings tab body missing after returning, texts=%q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestDetailSheetAtMinimumWindowSize(t *testing.T) {
	a := appmodel.NewApp()
	a.SetInstances([]instances.Instance{
		{ID: "a", Name: "Alpha", MCVersion: "1.21.4", Loader: instances.LoaderFabric, State: instances.StateReady, CreatedAt: time.Now()},
	})

	tt := ui.NewTester(func() { View(a) }, 1024, 640)
	if err := tt.Click("Instance settings"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Identity") {
		t.Fatalf("settings tab missing at minimum size, texts=%q", tt.Texts())
	}
	if err := tt.Click("Mods"); err != nil {
		t.Fatalf("click Mods at minimum size: %v texts=%q", err, tt.Texts())
	}
	tt.Frame()
	if !tt.HasText("No mods installed.") {
		t.Fatalf("mods body missing at minimum size, texts=%q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestBrowseModrinthButtonVisibilityByTab(t *testing.T) {
	a := appmodel.NewApp()
	a.SetInstances([]instances.Instance{
		{ID: "a", Name: "Alpha", MCVersion: "1.21.4", Loader: instances.LoaderFabric, State: instances.StateReady, CreatedAt: time.Now()},
	})
	a.Content.Set(appmodel.ContentState{InstanceID: "a", Tab: appmodel.ContentTabMods})

	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	if err := tt.Click("Instance settings"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Browse Modrinth") {
		t.Fatalf("browse button missing on Mods tab, texts=%q", tt.Texts())
	}
	if err := tt.Click("Settings"); err != nil {
		t.Fatalf("click Settings tab: %v texts=%q", err, tt.Texts())
	}
	tt.Frame()
	if tt.HasText("Browse Modrinth") {
		t.Fatalf("browse button must be hidden on Settings tab, texts=%q", tt.Texts())
	}
	if err := tt.Click("Screenshots"); err != nil {
		t.Fatalf("click Screenshots tab: %v texts=%q", err, tt.Texts())
	}
	tt.Frame()
	if tt.HasText("Browse Modrinth") {
		t.Fatalf("browse button must be hidden on Screenshots tab, texts=%q", tt.Texts())
	}
}
