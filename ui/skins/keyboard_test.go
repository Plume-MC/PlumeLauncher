package skins

import (
	"testing"

	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func TestSkinDialogEscapeKeyCloses(t *testing.T) {
	a := appmodel.NewApp()
	a.Skin.Set(appmodel.SkinState{Open: true, UUID: "u1", Name: "Steve", Model: "classic", View: "front"})
	a.SkinOpen.Set(true)
	tt := ui.NewTester(func() { Dialog(a) }, 1024, 900)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Close skin and cape editor"); !ok {
		t.Fatal("close button must have an accessible name")
	}
	tt.Key(0, ui.KeyEscape)
	if a.SkinOpen.Peek() {
		t.Fatal("Escape must close the skin editor")
	}
}
