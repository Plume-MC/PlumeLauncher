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

func TestFreshStateShowsEquippedCapeOnFigure(t *testing.T) {
	// Regression: a newly opened editor has a zero DraftCapeID, which must
	// mean "follow the profile cape", not "No Cape".
	a := NewApp()
	model := skinrender.NewModel(solidSkinRGBAForCapeTest(), false)
	a.Skin.Set(SkinState{
		Open: true, UUID: "u1", Name: "Steve", Model: "classic", View: "back",
		SkinModel: model,
		Appearance: &services.Appearance{Profile: &skins.Profile{
			ID: "u1", Name: "Steve",
			Capes: []skins.ProfileCape{{ID: "cape-a", State: "ACTIVE", Alias: "Aurora"}},
		}},
		CapePixels: map[string]*image.RGBA{"cape-a": solidCapePixelsForTest()},
	})
	if got := a.Skin.Peek().PreviewCapeID(); got != "cape-a" {
		t.Fatalf("fresh state preview cape = %q, want equipped cape-a", got)
	}
	a.SetSkinModel("classic") // rebuilds geometry and calls applyCape
	if got := a.Skin.Peek().SkinModel; got == nil || got.Cape == nil {
		t.Fatal("equipped cape must attach to the figure on open")
	}
}

func TestPreviewNoCapeHidesUntilDiscard(t *testing.T) {
	a := NewApp()
	model := skinrender.NewModel(solidSkinRGBAForCapeTest(), false)
	a.Skin.Set(SkinState{
		Open: true, UUID: "u1", Name: "Steve", Model: "classic", View: "back",
		SkinModel: model,
		Appearance: &services.Appearance{Profile: &skins.Profile{
			ID: "u1", Name: "Steve",
			Capes: []skins.ProfileCape{{ID: "cape-a", State: "ACTIVE", Alias: "Aurora"}},
		}},
		CapePixels: map[string]*image.RGBA{"cape-a": solidCapePixelsForTest()},
	})
	a.PreviewNoCape()
	st := a.Skin.Peek()
	if st.SkinModel.Cape != nil {
		t.Fatal("No Cape preview must detach the cape from the figure")
	}
	if !st.PendingChanges() {
		t.Fatal("hiding the cape must be staged for Apply")
	}
}

func solidCapePixelsForTest() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 64, 32))
	for y := 0; y < 32; y++ {
		for x := 0; x < 64; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 200, G: 40, B: 220, A: 255})
		}
	}
	return img
}
