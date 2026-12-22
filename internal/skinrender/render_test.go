package skinrender

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"testing"
	"time"
)

func solidSkin(w, h int, c color.RGBA) *image.RGBA {
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			m.SetRGBA(x, y, c)
		}
	}
	return m
}

func TestRendererPaints(t *testing.T) {
	m := NewModel(solidSkin(64, 64, color.RGBA{200, 40, 40, 255}), false)
	img := m.Render(200, 300, Pose{}, Options{})
	if a := img.RGBAAt(0, 0).A; a != 0 {
		t.Fatalf("corner should be transparent, got A=%d", a)
	}
	painted := 0
	for y := 0; y < 300; y++ {
		for x := 0; x < 200; x++ {
			if img.RGBAAt(x, y).A != 0 {
				painted++
			}
		}
	}
	if painted < 1000 {
		t.Fatalf("only %d px painted", painted)
	}
}

func TestWalkerPose(t *testing.T) {
	a, b := Walker(0, 1), Walker(0.8, 1)
	if a.RightLeg[0] == b.RightLeg[0] {
		t.Fatal("walk pose did not change")
	}
	if (a.RightLeg[0] > 0) == (a.LeftLeg[0] > 0) && a.RightLeg[0] != 0 {
		t.Fatal("legs must counter-swing")
	}
	if (a.RightArm[0] > 0) == (a.RightLeg[0] > 0) && a.RightArm[0] != 0 {
		t.Fatal("arms must counter-swing against same-side leg")
	}
}

func TestDetectSlim(t *testing.T) {
	if DetectSlim(solidSkin(64, 128, color.RGBA{10, 20, 30, 255})) {
		t.Fatal("opaque arm column should read classic")
	}
	slim := solidSkin(64, 128, color.RGBA{10, 20, 30, 255})
	for y := 16; y < 32; y++ {
		slim.SetRGBA(46, y, color.RGBA{})
	}
	if !DetectSlim(slim) {
		t.Fatal("zeroed arm column should read slim")
	}
	if DetectSlim(solidSkin(64, 64, color.RGBA{10, 20, 30, 255})) {
		t.Fatal("64-row skin is never slim")
	}
}

// TestRealSkins renders the bundled sample skins and, with
// MC_PREVIEW_DIR set, writes PNGs for visual inspection.
func TestRealSkins(t *testing.T) {
	dir := os.Getenv("MC_PREVIEW_DIR")
	for _, tc := range []struct {
		path string
		slim bool
		name string
	}{
		{"testdata/steve.png", false, "steve"},
		{"testdata/alex.png", true, "alex"},
		{"testdata/alex-slim.png", true, "alexslim"},
	} {
		f, err := os.Open(tc.path)
		if err != nil {
			t.Logf("skip %s: %v", tc.path, err)
			continue
		}
		img, err := png.Decode(f)
		f.Close()
		if err != nil {
			t.Fatalf("%s: %v", tc.path, err)
		}
		m := NewModel(img, tc.slim)
		t.Logf("%s bounds=%v slim=%v", tc.name, img.Bounds(), tc.slim)
		if dir != "" {
			os.MkdirAll(dir, 0o755)
		}
		if dir != "" {
			tpose := m.Render(360, 540, Pose{}, Options{Yaw: 0, Pixel: 2})
			if wf, err := os.Create(dir + "/" + tc.name + "_tpose.png"); err == nil {
				png.Encode(wf, tpose)
				wf.Close()
			}
		}
		for _, tc2 := range []struct {
			yaw float32
			tag string
		}{{0, "front"}, {0.7, "yaw07"}, {1.57, "side"}, {3.14, "back"}} {
			yaw := tc2.yaw
			start := time.Now()
			out := m.Render(360, 540, Walker(0.3, 1), Options{Yaw: yaw, Pixel: 2})
			if yaw == 0 {
				t.Logf("%s render: %v", tc.name, time.Since(start))
			}
			painted := 0
			for y := 0; y < out.Bounds().Dy(); y++ {
				for x := 0; x < out.Bounds().Dx(); x++ {
					if out.RGBAAt(x, y).A != 0 {
						painted++
					}
				}
			}
			if painted < 2000 {
				t.Errorf("%s yaw=%.2f: only %d px", tc.name, yaw, painted)
			}
			if dir != "" {
				if wf, err := os.Create(dir + "/" + tc.name + "_" + tc2.tag + ".png"); err == nil {
					png.Encode(wf, out)
					wf.Close()
				}
			}
		}
	}
}
