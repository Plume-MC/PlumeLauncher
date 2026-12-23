package skinrender

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"testing"
)

// faceColors: top=red, bottom=darkred, -x=green, front=blue, +x=yellow, back=magenta
var faceColors = [6]color.RGBA{
	{255, 0, 0, 255}, {128, 0, 0, 255}, {0, 200, 0, 255}, {0, 0, 255, 255}, {255, 200, 0, 255}, {200, 0, 200, 255},
}

func TestDebugFaces(t *testing.T) {
	dir := os.Getenv("MC_PREVIEW_DIR")
	if dir == "" {
		t.Skip("no dir")
	}
	skin := image.NewRGBA(image.Rect(0, 0, 64, 128))
	boxes := layout(false)
	for p := Part(0); p < numParts; p++ {
		for layer := 0; layer < 2; layer++ {
			fr := faceRects(boxes[p][layer])
			for fi, r := range fr {
				c := faceColors[fi]
				if layer == 1 {
					c.A = 0 // outer transparent for debug clarity
					continue
				}
				// vary by part: scale brightness
				f := float32(1) - float32(p)*0.08
				c.R = uint8(float32(c.R) * f)
				c.G = uint8(float32(c.G) * f)
				c.B = uint8(float32(c.B) * f)
				for y := r[1]; y < r[3]; y++ {
					for x := r[0]; x < r[2]; x++ {
						if x < 64 && y < 128 {
							skin.SetRGBA(x, y, c)
						}
					}
				}
			}
		}
	}
	m := &Model{Skin: skin, Slim: false, Boxes: boxes}
	for _, tc := range []struct {
		name string
		yaw  float32
		pit  float32
	}{
		{"dbg_front", 0, 0}, {"dbg_back", 3.14159, 0}, {"dbg_top", 0, 1.2}, {"dbg_side", 1.5708, 0},
	} {
		out := m.Render(240, 400, Pose{}, Options{Yaw: tc.yaw, Pitch: tc.pit, Pixel: 1})
		f, _ := os.Create(dir + "/" + tc.name + ".png")
		png.Encode(f, out)
		f.Close()
	}
}
