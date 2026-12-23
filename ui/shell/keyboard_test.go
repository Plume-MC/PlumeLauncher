package shell

import (
	"testing"

	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func TestTopBarIconButtonsHaveAccessibleNames(t *testing.T) {
	a := appmodel.NewApp()
	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	for _, name := range []string{"Open settings", "Toggle activity panel", "Sign in"} {
		if _, ok := tt.AccessByRole(ui.RoleButton, name); !ok {
			t.Errorf("top bar button %q must have an accessible name", name)
		}
	}
}
