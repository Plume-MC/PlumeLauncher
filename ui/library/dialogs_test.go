package library

import (
	"testing"
	"time"

	"plumelauncher/internal/instances"
	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func TestCreateDialogOpensAndValidates(t *testing.T) {
	a := appmodel.NewApp()
	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	if err := tt.Click("Create instance"); err != nil {
		t.Fatal(err)
	}
	if !a.CreateOpen.Peek() || !tt.HasText("Isolated install under your game data root.") {
		t.Errorf("create dialog not open, texts %q", tt.Texts())
	}
	// With no Home service the version list is empty, so Create stays disabled.
	if a.Create.Peek().Version != "" {
		t.Errorf("version should be empty without service")
	}
	if err := tt.Click("Close"); err != nil {
		t.Fatal(err)
	}
	if a.CreateOpen.Peek() {
		t.Error("create dialog must close")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestDetailSheetRenameDraftAndDiscard(t *testing.T) {
	a := appmodel.NewApp()
	a.SetInstances([]instances.Instance{
		{ID: "a", Name: "Alpha", MCVersion: "1.21", Loader: instances.LoaderVanilla, State: instances.StateReady, CreatedAt: time.Now()},
	})
	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	if err := tt.Click("Open details for Alpha"); err != nil {
		t.Fatal(err)
	}
	if !a.DetailOpen.Peek() || !tt.HasText("Performance") || !tt.HasText("Instance icon") {
		t.Errorf("detail sheet missing sections, texts %q", tt.Texts())
	}
	a.UpdateDetailDraft(func(d *appmodel.SettingsDraft) { d.MinRamMB = "1024" })
	tt.Frame()
	if !tt.HasText("1 unsaved") {
		t.Errorf("unsaved counter missing, texts %q", tt.Texts())
	}
	if err := tt.Click("Close instance details"); err != nil {
		t.Fatal(err)
	}
	if !a.DiscardOpen.Peek() || !tt.HasText("Discard unsaved changes?") {
		t.Errorf("discard alert missing, texts %q", tt.Texts())
	}
	if err := tt.Click("Discard"); err != nil {
		t.Fatal(err)
	}
	if a.DetailOpen.Peek() {
		t.Error("detail sheet must close after discard")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestDeleteDialogConfirmRequiresService(t *testing.T) {
	a := appmodel.NewApp()
	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	a.RequestDelete("id1", "Mantap")
	tt.Frame()
	if !tt.HasText("Delete instance?") || !tt.HasText("Mantap") {
		t.Errorf("delete alert missing, texts %q", tt.Texts())
	}
	if err := tt.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	if a.DeleteOpen.Peek() {
		t.Error("delete alert must close on Cancel")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
