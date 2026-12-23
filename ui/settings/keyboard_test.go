package settings

import (
	"testing"

	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func TestSettingsEscapeKeyClosesAndGuardsDirty(t *testing.T) {
	// Clean: Escape closes straight away.
	a := appmodel.NewApp()
	a.OpenSettings()
	tt := ui.NewTester(func() { Sheet(a) }, 1024, 640)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Close settings"); !ok {
		t.Fatal("close button must have an accessible name")
	}
	tt.Key(0, ui.KeyEscape)
	if a.SettingsOpen.Peek() {
		t.Fatal("Escape must close clean settings")
	}
	if a.SettingsDiscardOpen.Peek() {
		t.Fatal("Escape on clean settings must not ask for discard")
	}

	// Dirty: Escape reopens behind the discard confirmation.
	b := appmodel.NewApp()
	b.OpenSettings()
	b.SetMotionMode("reduced")
	tt2 := ui.NewTester(func() { Sheet(b) }, 1024, 640)
	tt2.Key(0, ui.KeyEscape)
	if !b.SettingsOpen.Peek() {
		t.Fatal("Escape on dirty settings must reopen the sheet")
	}
	if !b.SettingsDiscardOpen.Peek() {
		t.Fatal("Escape on dirty settings must ask for discard")
	}
}
