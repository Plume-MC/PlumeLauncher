// Package skinrender renders a Minecraft player skin (64x64 classic or
// 64x128 modern atlas) into a 2D image with a small software perspective
// rasterizer — standard library only, no GPU. Bone rotations reproduce
// the game's walk/idle poses. Atlas layout verified against skinview3d.
package skinrender

import (
	"image"
	"image/color"
	"image/draw"
)

// Part identifies one of the six body parts.
type Part int

const (
	PartHead Part = iota
	PartBody
	PartRightArm
	PartLeftArm
	PartRightLeg
	PartLeftLeg
	numParts
)

// Box is one textured cuboid: size in model units (1 unit = 1 texel) at
// UV origin (U,V) in the atlas. Expand inflates the geometry for the
// outer layer; the UV rect is unchanged.
type Box struct {
	W, H, D float32
	U, V    int
	Expand  float32
}

// Model is a decoded skin normalized onto a transparent 64x128 canvas.
type Model struct {
	Skin  *image.RGBA
	Cape  *image.RGBA
	Slim  bool
	Boxes [numParts][2]Box // [part][0]=inner, [1]=outer
}

// SetCape attaches an optional cape texture (usually 64x32) to the model.
func (m *Model) SetCape(img image.Image) {
	if img == nil {
		m.Cape = nil
		return
	}
	b := img.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(out, out.Bounds(), img, b.Min, draw.Src)
	m.Cape = out
}

// Atlas128 combines the skin atlas and optional cape into one 128x128
// bitmap for the GPU path: skin at x=0, cape at x=64.
func (m *Model) Atlas128() *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, 128, 128))
	copyInto(out, m.Skin, 0, 0, 64, 128)
	copyInto(out, m.Cape, 64, 0, 64, 32)
	return out
}

func copyInto(dst, src *image.RGBA, dx, dy, maxW, maxH int) {
	if src == nil {
		return
	}
	b := src.Bounds()
	for y := 0; y < maxH && y < b.Dy() && dy+y < dst.Bounds().Dy(); y++ {
		for x := 0; x < maxW && x < b.Dx() && dx+x < dst.Bounds().Dx(); x++ {
			dst.SetRGBA(dx+x, dy+y, src.RGBAAt(b.Min.X+x, b.Min.Y+y))
		}
	}
}

func layout(slim bool) [numParts][2]Box {
	armW := float32(4)
	if slim {
		armW = 3
	}
	return [numParts][2]Box{
		PartHead: {
			{W: 8, H: 8, D: 8, U: 0, V: 0},
			{W: 8, H: 8, D: 8, U: 32, V: 0, Expand: 0.5},
		},
		PartBody: {
			{W: 8, H: 12, D: 4, U: 16, V: 16},
			{W: 8, H: 12, D: 4, U: 16, V: 32, Expand: 0.25},
		},
		PartRightArm: {
			{W: armW, H: 12, D: 4, U: 40, V: 16},
			{W: armW, H: 12, D: 4, U: 40, V: 32, Expand: 0.25},
		},
		PartLeftArm: {
			{W: armW, H: 12, D: 4, U: 32, V: 48},
			{W: armW, H: 12, D: 4, U: 48, V: 48, Expand: 0.25},
		},
		PartRightLeg: {
			{W: 4, H: 12, D: 4, U: 0, V: 16},
			{W: 4, H: 12, D: 4, U: 0, V: 32, Expand: 0.25},
		},
		PartLeftLeg: {
			{W: 4, H: 12, D: 4, U: 16, V: 48},
			{W: 4, H: 12, D: 4, U: 16, V: 32, Expand: 0.25},
		},
	}
}

// NewModel builds a Model from any skin image. A 64x64 (pre-1.8) skin
// mirrors the right arm/leg onto the left. Transparent base texels
// become black, as the game paints them.
func NewModel(img image.Image, slim bool) *Model {
	b := img.Bounds()
	skin := image.NewRGBA(image.Rect(0, 0, 64, 128))
	for y := 0; y < b.Dy() && y < 128; y++ {
		for x := 0; x < b.Dx() && x < 64; x++ {
			skin.SetRGBA(x, y, color.RGBAModel.Convert(img.At(b.Min.X+x, b.Min.Y+y)).(color.RGBA))
		}
	}
	if b.Dy() == 64 {
		copyRegion(skin, 0, 16, 16, 48, 16, 16)  // right leg -> left leg
		copyRegion(skin, 40, 16, 32, 48, 16, 16) // right arm -> left arm
	}
	boxes := layout(slim)
	// Only the base layer is black-filled: transparent texels on the
	// outer layer must show the base underneath. (Fill layout(p) so a
	// later slim/classic rebuild of this atlas keeps the same fill.)
	fl := layout(false)
	for p := Part(0); p < numParts; p++ {
		for _, f := range faceRects(fl[p][0]) {
			for y := f[1]; y < f[3]; y++ {
				for x := f[0]; x < f[2]; x++ {
					if x < 64 && y < 128 && skin.RGBAAt(x, y).A == 0 {
						skin.SetRGBA(x, y, color.RGBA{0, 0, 0, 255})
					}
				}
			}
		}
	}
	return &Model{Skin: skin, Slim: slim, Boxes: boxes}
}

// DetectSlim reports whether a skin uses the slim (Alex) arm model.
// A 64x128 skin zeroes the unused 4th column of the right arm; the
// packed 64x64 slim file leaves the last two columns of the right-arm
// box (x=54..55) empty.
func DetectSlim(skin *image.RGBA) bool {
	if skin.Bounds().Dy() == 64 {
		nonzero := 0
		for y := 20; y < 32; y++ {
			for x := 54; x < 56; x++ {
				if skin.RGBAAt(x, y).A != 0 {
					nonzero++
				}
			}
		}
		return nonzero == 0
	}
	if skin.Bounds().Dy() != 128 {
		return false
	}
	nonzero := 0
	for y := 16; y < 32; y++ {
		if skin.RGBAAt(46, y).A != 0 {
			nonzero++
		}
	}
	return nonzero < 4
}

func copyRegion(dst *image.RGBA, sx, sy, dx, dy, w, h int) {
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if sx+x < 64 && sy+y < 128 && dx+x < 64 && dy+y < 128 {
				dst.SetRGBA(dx+x, dy+y, dst.RGBAAt(sx+x, sy+y))
			}
		}
	}
}

// faceRects returns the six faces of a box in atlas order:
// top, bottom, -x, front(+z), +x, back(-z), each as [u0, v0, u1, v1].
func faceRects(b Box) [6][4]int {
	u, v := b.U, b.V
	w, h, d := int(b.W), int(b.H), int(b.D)
	return [6][4]int{
		{u + d, v, u + d + w, v + d},
		{u + d + w, v, u + d + 2*w, v + d},
		{u, v + d, u + d, v + d + h},
		{u + d, v + d, u + d + w, v + d + h},
		{u + d + w, v + d, u + 2*d + w, v + d + h},
		{u + 2*d + w, v + d, u + 2*d + 2*w, v + d + h},
	}
}
