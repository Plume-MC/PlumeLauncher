package skins

import (
	"image"
	"image/color"
	"math"
	"testing"

	"plumelauncher/internal/skinrender"
	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func solidSkinRGBA() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			img.Set(x, y, color.RGBA{R: 214, G: 170, B: 130, A: 255})
		}
	}
	for _, e := range [][2]int{{10, 12}, {13, 12}} {
		img.Set(e[0], e[1], color.RGBA{R: 255, G: 255, B: 255, A: 255})
		img.Set(e[0]+1, e[1], color.RGBA{R: 40, G: 30, B: 110, A: 255})
	}
	return img
}

func TestSkinViewPresetsYawAndPitchClamp(t *testing.T) {
	a := appmodel.NewApp()
	a.SetSkinView("back")
	if d := math.Abs(float64(a.Skin.Peek().Yaw - math.Pi)); d > 1e-4 {
		t.Fatalf("back view yaw = %v, want pi", a.Skin.Peek().Yaw)
	}
	a.SetSkinView("front")
	if a.Skin.Peek().Yaw != 0 {
		t.Fatalf("front view yaw = %v, want 0", a.Skin.Peek().Yaw)
	}
	a.SetSkinYawPitch(1.5, 5)
	if got := a.Skin.Peek(); got.Pitch != 0.9 || got.Yaw != 1.5 {
		t.Fatalf("pitch must clamp to 0.9, got yaw=%v pitch=%v", got.Yaw, got.Pitch)
	}
	a.SetSkinYawPitch(0, -5)
	if got := a.Skin.Peek(); got.Pitch != -0.9 {
		t.Fatalf("pitch must clamp to -0.9, got %v", got.Pitch)
	}
}

func TestSkinDialog3DRendersSeededModel(t *testing.T) {
	a := appmodel.NewApp()
	a.Skin.Set(appmodel.SkinState{
		Open:      true,
		UUID:      "u1",
		Name:      "Steve",
		Model:     "classic",
		View:      "front",
		SkinModel: skinrender.NewModel(solidSkinRGBA(), false),
	})
	a.SkinOpen.Set(true)
	tt := ui.NewTester(func() { Dialog(a) }, 1024, 900)
	tt.Frame()
	for _, want := range []string{"Skin & Cape", "Drag to rotate", "Front", "Back"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q, texts %q", want, tt.Texts())
		}
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
	if d := tt.DisposedMemos(); len(d) > 0 {
		t.Errorf("disposed memos used: %v", d)
	}
}
