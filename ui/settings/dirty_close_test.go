package settings

import (
	"testing"

	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

// A backdrop click or Escape closes the sheet through the framework
// signal directly; with unsaved changes that path must reopen the
// sheet behind the discard confirmation instead of dropping the draft.
func TestSettingsBackdropCloseAsksDiscardWhenDirty(t *testing.T) {
	a := appmodel.NewApp()
	a.OpenSettings()
	a.SetMotionMode("reduced")
	tt := ui.NewTester(func() { Sheet(a) }, 1024, 640)
	tt.Frame()
	if !a.SettingsOpen.Peek() {
		t.Fatal("settings must start open")
	}
	a.SettingsOpen.Set(false) // what backdrop click / Escape does
	tt.Frame()
	if !a.SettingsOpen.Peek() {
		t.Fatal("dirty settings must reopen behind the discard confirmation")
	}
	if !a.SettingsDiscardOpen.Peek() || !tt.HasText("Discard unsaved settings?") {
		t.Fatalf("discard confirmation missing, texts %q", tt.Texts())
	}
	if err := tt.Click("Discard"); err != nil {
		t.Fatal(err)
	}
	if a.SettingsOpen.Peek() {
		t.Fatal("settings must close after discard")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestSettingsBackdropCloseCleanStaysClosed(t *testing.T) {
	a := appmodel.NewApp()
	a.OpenSettings()
	tt := ui.NewTester(func() { Sheet(a) }, 1024, 640)
	a.SettingsOpen.Set(false)
	tt.Frame()
	if a.SettingsOpen.Peek() {
		t.Fatal("clean settings must stay closed")
	}
	if a.SettingsDiscardOpen.Peek() {
		t.Fatal("clean close must not ask for discard")
	}
}
