package library

import (
	"testing"
	"time"

	"plumelauncher/internal/instances"
	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func TestDetailEscapeKeyClosesWhenClean(t *testing.T) {
	a := appmodel.NewApp()
	a.SetInstances([]instances.Instance{
		{ID: "a", Name: "Alpha", MCVersion: "1.21", Loader: instances.LoaderVanilla, State: instances.StateReady, CreatedAt: time.Now()},
	})
	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	if err := tt.Click("Open details for Alpha"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEscape)
	if a.DetailOpen.Peek() {
		t.Fatal("Escape must close a clean detail sheet")
	}
	if a.DiscardOpen.Peek() {
		t.Fatal("Escape on a clean sheet must not ask for discard")
	}
}
