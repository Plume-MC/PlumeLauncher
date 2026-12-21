package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestStatsBudgetOnOpenDialog(t *testing.T) {
	a := newProbeApp()
	tt := ui.NewTester(a.view, 1600, 900)
	before := tt.Stats()
	if err := tt.Click("Open dialog"); err != nil {
		t.Fatal(err)
	}
	after := tt.Stats()
	deltaBindings := after.Bindings - before.Bindings
	deltaPainted := after.Painted - before.Painted
	if deltaBindings > 200 {
		t.Errorf("bindings delta %d exceeds budget 200", deltaBindings)
	}
	if deltaPainted > 500 {
		t.Errorf("painted delta %d exceeds budget 500", deltaPainted)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
	t.Logf("open-dialog delta: bindings=%d painted=%d made=%d", deltaBindings, deltaPainted, after.Made-before.Made)

	tt.Resize(1024, 640)
	if !tt.HasText("Plume Launcher") {
		t.Errorf("view lost after resize, texts %q", tt.Texts())
	}
}

func TestStatsBudgetOnCloseDialog(t *testing.T) {
	a := newProbeApp()
	tt := ui.NewTester(a.view, 1600, 900)
	if err := tt.Click("Open dialog"); err != nil {
		t.Fatal(err)
	}
	before := tt.Stats()
	tt.Key(0, ui.KeyEscape)
	after := tt.Stats()
	if d := after.Bindings - before.Bindings; d > 200 {
		t.Errorf("close bindings delta %d exceeds budget 200", d)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
	t.Logf("escape-close delta: bindings=%d painted=%d", after.Bindings-before.Bindings, after.Painted-before.Painted)
}
