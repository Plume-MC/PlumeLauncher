package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func newProbeApp() *app {
	a := &app{
		items:       ui.NewSignalFunc[[]instance](nil, nil),
		dialogOpen:  ui.NewSignal(false),
		alertOpen:   ui.NewSignal(false),
		sheetOpen:   ui.NewSignal(false),
		alertResult: ui.NewSignal(""),
	}
	return a
}

func TestDialogOpensAndEscapeCloses(t *testing.T) {
	a := newProbeApp()
	tt := ui.NewTester(a.view, 1600, 900)
	if err := tt.Click("Open dialog"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Probe dialog") {
		t.Errorf("dialog content missing, texts %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("Probe dialog") {
		t.Errorf("dialog still open after Escape, texts %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestSheetOpensAndCloseButtonWorks(t *testing.T) {
	a := newProbeApp()
	tt := ui.NewTester(a.view, 1600, 900)
	if err := tt.Click("Open sheet"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Instance settings") {
		t.Errorf("sheet content missing, texts %q", tt.Texts())
	}
	if err := tt.Click("Close sheet"); err != nil {
		t.Fatal(err)
	}
	if tt.HasText("Instance settings") {
		t.Errorf("sheet still open, texts %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestAlertKeepOpenRecordsResult(t *testing.T) {
	a := newProbeApp()
	a.startDummy()
	defer a.killDummy()
	tt := ui.NewTester(a.view, 1600, 900)
	if err := tt.Click("Ask close"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Minecraft is still running") {
		t.Errorf("alert missing, texts %q", tt.Texts())
	}
	if err := tt.Click("Keep open"); err != nil {
		t.Fatal(err)
	}
	if got := a.alertResult.Peek(); got != "keep-open" {
		t.Errorf("alert result = %q, want keep-open", got)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
