package main

import (
	"testing"

	"github.com/egoist/mygo"

	"plumelauncher/ui/appmodel"
	"plumelauncher/ui/shell"

	"github.com/egoist/mygo/ui"
)

func TestShellMountsWithoutWindow(t *testing.T) {
	a := appmodel.NewApp()
	tt := ui.NewTester(func() { shell.View(a) }, 1600, 900)
	if !tt.HasText("Your Minecraft") {
		t.Errorf("shell title missing, texts %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestInitialWindowSizeFitsWorkArea(t *testing.T) {
	cases := []struct {
		name                             string
		workW, workH                     int
		wantW, wantH, wantMinW, wantMinH int
	}{
		{"design size on 1080p", 1920, 1040, 1920, 1040, 1280, 720},
		{"small laptop", 1360, 728, 1360, 728, 1280, 720},
		{"scaled display", 1088, 582, 1088, 582, 1088, 582},
		{"unknown display", 0, 0, 1920, 1080, 1280, 720},
	}
	for _, c := range cases {
		w, h, mw, mh := initialWindowSize(c.workW, c.workH)
		if w != c.wantW || h != c.wantH || mw != c.wantMinW || mh != c.wantMinH {
			t.Errorf("%s: got (%d,%d,%d,%d), want (%d,%d,%d,%d)", c.name, w, h, mw, mh, c.wantW, c.wantH, c.wantMinW, c.wantMinH)
		}
	}
}

func TestForceMaximized(t *testing.T) {
	states := map[string]mygo.WindowState{
		"main": {Width: 1280, Height: 720, FullScreen: true},
	}
	forceMaximized(states)
	st := states["main"]
	if !st.Maximized || st.FullScreen || st.Width != 1280 || st.Height != 720 {
		t.Fatalf("got %+v", st)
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
