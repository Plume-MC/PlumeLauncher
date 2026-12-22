package shell

import (
	"testing"

	"plumelauncher/internal/instances"
	"plumelauncher/internal/services"
	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func TestShellShowsInstancesAndEventUpdates(t *testing.T) {
	a := appmodel.NewApp()
	a.SetInstances([]instances.Instance{
		{ID: "a", Name: "Alpha One", MCVersion: "1.21.1", Loader: instances.LoaderFabric, State: instances.StateReady},
	})
	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	if !tt.HasText("Alpha One") || !tt.HasText("Instance Library") || !tt.HasText("Plume Launcher") {
		t.Errorf("instance card missing, texts %q", tt.Texts())
	}
	if !tt.HasText("1 instances") {
		t.Errorf("count missing, texts %q", tt.Texts())
	}
	a.Apply(services.Event{Name: services.EventInstanceState, Data: services.InstanceStateEvent{InstanceID: "a", NewState: "running"}})
	tt.Frame()
	if !tt.HasText("Running") {
		t.Errorf("running state not shown after seam event, texts %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestShellTogglesActivityPanelAndBadge(t *testing.T) {
	a := appmodel.NewApp()
	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	if err := tt.Click("Toggle activity panel"); err != nil {
		t.Fatal(err)
	}
	if !a.Activity.Peek().PanelOpen || !tt.HasText("Activity") {
		t.Errorf("panel did not open, texts %q", tt.Texts())
	}
	if err := tt.Click("Close activity panel"); err != nil {
		t.Fatal(err)
	}
	if a.Activity.Peek().PanelOpen {
		t.Error("panel did not close")
	}
	a.Apply(services.Event{Name: services.EventDownloadProgress, Data: services.DownloadProgressEvent{InstanceID: "i", Status: "downloading"}})
	if !a.Activity.Peek().PanelOpen || activityCount(a) != 1 {
		t.Errorf("download event must open panel with badge 1, count=%d", activityCount(a))
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestShellSettingsAndSetupGate(t *testing.T) {
	a := appmodel.NewApp()
	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	if err := tt.Click("Open settings"); err != nil {
		t.Fatal(err)
	}
	if !a.SettingsOpen.Peek() || !tt.HasText("APPEARANCE") {
		t.Errorf("settings sheet did not open, texts %q", tt.Texts())
	}
	if err := tt.Click("Close settings"); err != nil {
		t.Fatal(err)
	}
	if a.SettingsOpen.Peek() {
		t.Errorf("settings did not close dirty=%v stack=%+v", appmodel.SettingsDirty(a.Settings.Peek()), a.Settings.Peek())
	}
	a.StartSetup()
	tt.Frame()
	if !tt.HasText("Set up once. Launch clean.") || tt.HasText("Instance Library") {
		t.Errorf("setup wizard must replace the shell, texts %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestShellAccountsEntrypoints(t *testing.T) {
	a := appmodel.NewApp()
	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	if err := tt.Click("Sign in"); err != nil {
		t.Fatal(err)
	}
	if !a.AccountsOpen.Peek() || !tt.HasText("No identities yet. Add one below to start playing.") {
		t.Errorf("accounts dialog empty state failed, texts %q", tt.Texts())
	}
	if err := tt.Click("Close accounts"); err != nil {
		t.Fatal(err)
	}
	if a.AccountsOpen.Peek() {
		t.Error("accounts must close")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
