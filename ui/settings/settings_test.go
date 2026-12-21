package settings

import (
	"testing"

	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func TestSettingsSheetTabsAndMotion(t *testing.T) {
	a := appmodel.NewApp()
	a.OpenSettings()
	tt := ui.NewTester(func() { Sheet(a) }, 1024, 640)
	if !tt.HasText("Settings") || !tt.HasText("GLOBAL INSTANCES") {
		t.Fatalf("general tab missing, texts %q", tt.Texts())
	}
	for _, tab := range []string{"Java", "Data", "About"} {
		if err := tt.Click(tab); err != nil {
			t.Fatalf("click %s: %v", tab, err)
		}
	}
	if !tt.HasText("Plume Launcher") || !tt.HasText("v1.2.0") {
		t.Errorf("about tab missing, texts %q", tt.Texts())
	}
	if err := tt.Click("General"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Reduce motion"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Reduced"); err != nil {
		t.Fatal(err)
	}
	if a.Settings.Peek().MotionMode != "reduced" {
		t.Errorf("motion mode = %q, want reduced", a.Settings.Peek().MotionMode)
	}
	if !tt.HasText("Unsaved changes") {
		t.Errorf("dirty label missing, texts %q", tt.Texts())
	}
	if err := tt.Click("Close settings"); err != nil {
		t.Fatal(err)
	}
	if !a.SettingsDiscardOpen.Peek() || !tt.HasText("Discard unsaved settings?") {
		t.Errorf("discard alert missing, texts %q", tt.Texts())
	}
	if err := tt.Click("Discard"); err != nil {
		t.Fatal(err)
	}
	if a.SettingsOpen.Peek() {
		t.Error("settings must close after discard")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestSettingsDataTabShowsNotice(t *testing.T) {
	a := appmodel.NewApp()
	a.OpenSettings()
	a.SetSettingsTab(2)
	tt := ui.NewTester(func() { Sheet(a) }, 1024, 640)
	if !tt.HasText("DATA ROOT") || !tt.HasText("Open data folder") || !tt.HasText("Open logs") {
		t.Errorf("data tab missing, texts %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
