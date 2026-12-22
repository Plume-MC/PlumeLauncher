package library

import (
	"testing"
	"time"

	"plumelauncher/internal/instances"
	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func TestDetailBackdropCloseAsksDiscardWhenDirty(t *testing.T) {
	a := appmodel.NewApp()
	a.SetInstances([]instances.Instance{
		{ID: "a", Name: "Alpha", MCVersion: "1.21", Loader: instances.LoaderVanilla, State: instances.StateReady, CreatedAt: time.Now()},
	})
	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	if err := tt.Click("Open details for Alpha"); err != nil {
		t.Fatal(err)
	}
	a.UpdateDetailDraft(func(d *appmodel.SettingsDraft) { d.MinRamMB = "1024" })
	tt.Frame()
	a.DetailOpen.Set(false) // backdrop click / Escape path
	tt.Frame()
	if !a.DetailOpen.Peek() {
		t.Fatal("dirty detail sheet must reopen behind the discard confirmation")
	}
	if !a.DiscardOpen.Peek() || !tt.HasText("Discard unsaved changes?") {
		t.Fatalf("discard confirmation missing, texts %q", tt.Texts())
	}
	if err := tt.Click("Discard"); err != nil {
		t.Fatal(err)
	}
	if a.DetailOpen.Peek() {
		t.Fatal("detail sheet must close after discard")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
