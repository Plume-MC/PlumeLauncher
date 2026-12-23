package shell

import (
	"testing"
	"time"

	"plumelauncher/internal/instances"
	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func TestRailMedallionFeaturesInstance(t *testing.T) {
	a := appmodel.NewApp()
	a.SetInstances([]instances.Instance{
		{ID: "a", Name: "Alpha", MCVersion: "1.20.1", Loader: instances.LoaderVanilla, State: instances.StateReady, CreatedAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)},
		{ID: "b", Name: "Beta", MCVersion: "1.21", Loader: instances.LoaderQuilt, State: instances.StateRunning, CreatedAt: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)},
	})
	tt := ui.NewTester(func() { View(a) }, 1920, 1080)
	tt.Frame()
	if err := tt.Click("Beta"); err != nil {
		t.Fatalf("click rail medallion: %v", err)
	}
	if got := a.Selected.Peek(); got != "b" {
		t.Fatalf("rail click must feature Beta, Selected=%q", got)
	}
	if err := tt.Click("Create instance"); err != nil {
		t.Fatalf("click rail create: %v", err)
	}
	if !a.CreateOpen.Peek() {
		t.Fatal("rail create must open the create dialog")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
