package library

import (
	"testing"

	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func TestCreateDialogListsAdditionalLoaders(t *testing.T) {
	a := appmodel.NewApp()
	a.OpenCreate()
	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	tt.Frame()
	for _, want := range []string{"Forge", "NeoForge", "Legacy Fabric", "Fabric", "Quilt", "Vanilla"} {
		if !tt.HasText(want) {
			t.Fatalf("missing loader %q, texts=%q", want, tt.Texts())
		}
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
