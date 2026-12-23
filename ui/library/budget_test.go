package library

import (
	"fmt"
	"testing"
	"time"

	"plumelauncher/internal/instances"
	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

// Typing in the library search re-filters the virtualized grid: the
// frame budget (Fase 11) keeps that path from silently remaking or
// rebinding the whole screen. Measured delta at lock time was
// Made=7, Bindings=4 for a 12-instance grid; bounds leave headroom
// without letting a full rebuild pass.
func TestLibrarySearchFrameBudget(t *testing.T) {
	a := appmodel.NewApp()
	var list []instances.Instance
	for i := 0; i < 12; i++ {
		list = append(list, instances.Instance{ID: fmt.Sprint(i), Name: fmt.Sprintf("Instance %02d", i), MCVersion: "1.20.1", Loader: instances.LoaderFabric, State: instances.StateReady, CreatedAt: time.Date(2026, 1, i+1, 0, 0, 0, 0, time.UTC)})
	}
	a.SetInstances(list)
	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	tt.Frame()
	before := tt.Stats()
	if err := tt.Click("Search instances"); err != nil {
		t.Fatal(err)
	}
	tt.Type("instance 03")
	tt.Frame()
	after := tt.Stats()
	if d := after.Made - before.Made; d > 40 {
		t.Errorf("search remade too many nodes: delta Made=%d (budget 40)", d)
	}
	if d := after.Bindings - before.Bindings; d > 25 {
		t.Errorf("search ran too many bindings: delta Bindings=%d (budget 25)", d)
	}
	if !tt.HasText("Instance 03") || tt.HasText("Instance 04") {
		t.Fatalf("filter broken, texts %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
	if w := tt.OwnedWrites(); len(w) > 0 {
		t.Errorf("view-body writes: %v", w)
	}
	if d := tt.DisposedMemos(); len(d) > 0 {
		t.Errorf("disposed memos used: %v", d)
	}
}
