package library

import (
	"testing"
	"time"

	"plumelauncher/internal/instances"
	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func TestDetailMemoryPresetSetsMaxOnly(t *testing.T) {
	a := appmodel.NewApp()
	a.SetInstances([]instances.Instance{
		{ID: "a", Name: "Alpha", MCVersion: "1.21", Loader: instances.LoaderVanilla, State: instances.StateReady, CreatedAt: time.Now()},
	})
	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	if err := tt.Click("Instance settings"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if appmodel.DetailDirty(a.Detail.Peek()) {
		t.Fatalf("opening detail dirtied draft: %+v", a.Detail.Peek().Draft)
	}
	beforeMin := a.Detail.Peek().Draft.MinRamMB
	if err := tt.Click("8 GB"); err != nil {
		t.Fatalf("click 8 GB preset: %v texts=%q", err, tt.Texts())
	}
	tt.Frame()
	d := a.Detail.Peek().Draft
	if d.MaxRamMB != "8192" {
		t.Fatalf("preset must set MaxRamMB=8192, got %q draft=%+v", d.MaxRamMB, d)
	}
	if d.MinRamMB != beforeMin {
		t.Fatalf("preset must not touch MinRamMB: before=%q after=%q", beforeMin, d.MinRamMB)
	}
	if !tt.HasText("1 unsaved") {
		t.Fatalf("one field should be dirty, texts %q", tt.Texts())
	}
	if err := tt.Click("Revert changes"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if appmodel.DetailDirty(a.Detail.Peek()) {
		t.Fatal("revert must clear dirty")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
