package appmodel

import (
	"image"
	"image/color"
	"strings"
	"testing"

	"plumelauncher/internal/services"
	"plumelauncher/internal/skinrender"
	"plumelauncher/internal/skins"
)

func TestPreviewCapeDoesNotTouchProfileUntilApply(t *testing.T) {
	a := NewApp()
	a.Skins = services.NewSkinService(t.TempDir())
	a.Post = func(fn func()) { fn() }
	model := skinrender.NewModel(solidSkinRGBAForCapeTest(), false)
	a.Skin.Set(SkinState{
		Open: true, UUID: "u1", Name: "Steve", Model: "classic", View: "back",
		SkinModel: model,
		Appearance: &services.Appearance{Profile: &skins.Profile{
			ID: "u1", Name: "Steve",
			Capes: []skins.ProfileCape{{ID: "cape-a", State: "ACTIVE", Alias: "Aurora"}, {ID: "cape-b", Alias: "Pan"}},
		}},
	})
	a.PreviewCape("cape-b")
	st := a.Skin.Peek()
	if !st.PendingChanges() {
		t.Fatal("staging a cape must mark pending changes")
	}
	if st.EquippedCapeID() != "cape-a" {
		t.Fatalf("profile cape changed without Apply: %q", st.EquippedCapeID())
	}
	solidCape := solidSkinRGBAForCapeTest()
	top := image.NewRGBA(image.Rect(0, 0, 64, 32))
	_ = top
	_ = solidCape
}

func solidSkinRGBAForCapeTest() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 214, G: 170, B: 130, A: 255})
		}
	}
	return img
}

func TestSkinErrorMessageHidesTechnicalCodes(t *testing.T) {
	err := services.NewConflictError("Please wait 10 seconds between skin changes; Minecraft rate-limits these.")
	msg := skinErrorMessage(err)
	if strings.Contains(msg, "[CONFLICT]") || strings.Contains(strings.ToLower(msg), "rate-limit") {
		t.Fatalf("raw technical error leaked: %q", msg)
	}
	if msg == "" {
		t.Fatal("friendly message required")
	}
}
