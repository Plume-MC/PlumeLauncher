package accounts

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"

	"plumelauncher/internal/services"
	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func TestAvatarSwitchesToSkinHeadWhenBitmapArrives(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			img.Set(x, y, color.RGBA{R: 214, G: 170, B: 130, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	bmp, err := ui.DecodeBitmap(buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}

	a := appmodel.NewApp()
	acc := services.Account{UUID: "u1", Username: "mantap", Type: "microsoft", Selected: true}
	tt := ui.NewTester(func() { Avatar(a, acc, 44) }, 200, 200)
	if !tt.HasText("M") {
		t.Fatalf("initial tile expected before bitmap, texts %q", tt.Texts())
	}
	a.Store.Update(func(m *appmodel.Model) {
		if m.Icons == nil {
			m.Icons = map[string]*ui.Bitmap{}
		}
		m.Icons["u1"] = bmp.Pixelated()
	})
	tt.Frame()
	if tt.HasText("M") {
		t.Fatalf("avatar must switch to skin head after bitmap arrives, texts %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
