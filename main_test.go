package main

import (
	"testing"

	"plumelauncher/ui/appmodel"
	"plumelauncher/ui/shell"

	"github.com/egoist/mygo/ui"
)

func TestShellMountsWithoutWindow(t *testing.T) {
	a := appmodel.NewApp()
	tt := ui.NewTester(func() { shell.View(a) }, 1600, 900)
	if !tt.HasText("Instance Library") {
		t.Errorf("shell title missing, texts %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestShouldAskBeforeClose(t *testing.T) {
	cases := []struct {
		allowClose, busy, want bool
	}{
		{false, true, true},
		{true, true, false},
		{false, false, false},
		{true, false, false},
	}
	for _, c := range cases {
		if got := shouldAskBeforeClose(c.allowClose, c.busy); got != c.want {
			t.Errorf("shouldAskBeforeClose(allow=%v busy=%v) = %v want %v", c.allowClose, c.busy, got, c.want)
		}
	}
}
