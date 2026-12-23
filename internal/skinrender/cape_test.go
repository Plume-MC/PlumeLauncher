package skinrender

import (
	"image"
	"image/color"
	"math"
	"testing"
)

func solidModelWithCape() *Model {
	skin := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			skin.SetRGBA(x, y, color.RGBA{R: 214, G: 170, B: 130, A: 255})
		}
	}
	cape := image.NewRGBA(image.Rect(0, 0, 64, 32))
	for y := 0; y < 32; y++ {
		for x := 0; x < 64; x++ {
			cape.SetRGBA(x, y, color.RGBA{R: 255, G: 0, B: 255, A: 255})
		}
	}
	m := NewModel(skin, false)
	m.SetCape(cape)
	return m
}

func capePixels(img *image.RGBA) int {
	n := 0
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := img.RGBAAt(x, y)
			if c.R > 200 && c.G < 80 && c.B > 200 && c.A > 0 {
				n++
			}
		}
	}
	return n
}

func TestCapeRendersOnBackAndNotFront(t *testing.T) {
	m := solidModelWithCape()
	back := m.Render(96, 128, Idle(0), Options{Yaw: float32(math.Pi)})
	front := m.Render(96, 128, Idle(0), Options{Yaw: 0})
	if n := capePixels(back); n < 200 {
		t.Fatalf("back view must show cape, magenta pixels=%d", n)
	}
	if n, fn := capePixels(back), capePixels(front); fn >= n/2 {
		t.Fatalf("front view must not show the cape like the back (front=%d back=%d)", fn, n)
	}
}

func TestProjectedQuadsIncludeCapeAndCombinedAtlas(t *testing.T) {
	m := solidModelWithCape()
	capes := 0
	for _, q := range m.ProjectedQuads(Idle(0), Options{Yaw: float32(math.Pi)}) {
		if q.Cape {
			capes++
		}
	}
	if capes < 2 {
		t.Fatalf("cape quads=%d, want front+back planes", capes)
	}
	atlas := m.Atlas128()
	if got := atlas.RGBAAt(64+2, 2); got.R != 255 || got.B != 255 {
		t.Fatalf("combined atlas missing cape at x=64: %+v", got)
	}
	if got := atlas.RGBAAt(2, 2); got.R != 214 {
		t.Fatalf("combined atlas missing skin at origin: %+v", got)
	}
}
