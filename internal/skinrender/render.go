package skinrender

import (
	"image"
	"image/color"
	"math"
)

// Options controls the orthographic camera. Dist/FOV are retained for
// API compatibility with the earlier perspective renderer and ignored.
type Options struct {
	Yaw   float32 // radians; 0 = front view
	Pitch float32 // radians; positive tilts the view from above
	Dist  float32 // ignored
	FOV   float32 // ignored
	Pixel float32 // ignored: the canvas is fit to the requested size
}

// Pose holds bone rotations in radians: [pitch, yaw, roll].
type Pose struct {
	Head, Body, RightArm, LeftArm, RightLeg, LeftLeg [3]float32
	BodyY                                            float32 // whole-model bob upward, model units
	Cape                                             float32 // cape sway around its top edge
}

// Walker is a relaxed walk in place at time t (seconds).
func Walker(t, speed float64) Pose {
	if speed <= 0 {
		speed = 1
	}
	ph := t * speed * 5.2
	s := float32(math.Sin(ph))
	amp := float32(0.55)
	return Pose{
		Head:     [3]float32{0.02, 0.04 * s, 0.02 * s},
		Body:     [3]float32{0.03, 0, 0.015 * s},
		RightArm: [3]float32{-amp * s, 0, 0.05},
		LeftArm:  [3]float32{amp * s, 0, -0.05},
		RightLeg: [3]float32{amp * s, 0, 0},
		LeftLeg:  [3]float32{-amp * s, 0, 0},
		BodyY:    float32(0.5 * (0.5 - 0.5*math.Abs(math.Cos(ph)))),
		Cape:     float32(0.08 * s),
	}
}

// Idle is the standing pose: a soft breath, a small head drift, relaxed
// arms with a gentle swing, and a cape that lags behind the body.
func Idle(t float64) Pose {
	breath := float32(0.035 * math.Sin(t*1.4))
	turn := float32(math.Sin(t * 0.45))
	swing := float32(0.07 * math.Sin(t*1.1+0.6))
	return Pose{
		Head:     [3]float32{breath, 0.12 * turn, 0.03 * float32(math.Sin(t*0.8))},
		Body:     [3]float32{breath * 0.6, 0.04 * turn, 0.02 * float32(math.Sin(t*0.9))},
		RightArm: [3]float32{swing, 0, 0.06 + 0.02*float32(math.Sin(t*1.3))},
		LeftArm:  [3]float32{-swing * 0.8, 0, -0.06 - 0.02*float32(math.Sin(t*1.3))},
		BodyY:    float32(0.06 * (0.5 - 0.5*math.Cos(t*1.4))),
		Cape:     float32(0.05*math.Sin(t*1.1-0.8) + 0.03*math.Sin(t*2.3)),
	}
}

type vec3 struct{ x, y, z float32 }

func rotEuler(v vec3, rx, ry, rz float32) vec3 {
	c, s := cosf(rz), sinf(rz)
	v = vec3{c*v.x - s*v.y, s*v.x + c*v.y, v.z}
	c, s = cosf(rx), sinf(rx)
	v = vec3{v.x, c*v.y - s*v.z, s*v.y + c*v.z}
	c, s = cosf(ry), sinf(ry)
	v = vec3{c*v.x + s*v.z, v.y, -s*v.x + c*v.z}
	return v
}
func cosf(a float32) float32 { return float32(math.Cos(float64(a))) }
func sinf(a float32) float32 { return float32(math.Sin(float64(a))) }

// Geometry uses PlumeMC preview_3d coordinates: x grows right on the
// front view, y grows down from the top of the head, z grows toward the
// viewer. The figure is 32 units tall and 16 (classic) or 14 (slim)
// wide; the camera canvas is 24x40 units so rotation never clips.
const viewW = 24.0
const viewH = 40.0

type partDef struct {
	part   Part
	origin vec3   // min corner (x0,y0,z0)
	size   vec3   // box size (inflated on the overlay layer)
	tex    [3]int // uninflated atlas face dimensions
	region [2]int // atlas origin of the box
}

func (m *Model) figureWidth() float32 {
	if m.Slim {
		return 14
	}
	return 16
}

func (m *Model) armWidth() float32 {
	if m.Slim {
		return 3
	}
	return 4
}

func (m *Model) parts(layer int) []partDef {
	fw := m.figureWidth()
	armW := m.armWidth()
	bodyX := (fw - 8) / 2
	ai := int(armW)
	base := []partDef{
		{PartHead, vec3{bodyX, 0, -4}, vec3{8, 8, 8}, [3]int{8, 8, 8}, [2]int{0, 0}},
		{PartBody, vec3{bodyX, 8, -2}, vec3{8, 12, 4}, [3]int{8, 12, 4}, [2]int{16, 16}},
		{PartRightArm, vec3{bodyX - armW, 8, -2}, vec3{armW, 12, 4}, [3]int{ai, 12, 4}, [2]int{40, 16}},
		{PartLeftArm, vec3{bodyX + 8, 8, -2}, vec3{armW, 12, 4}, [3]int{ai, 12, 4}, [2]int{32, 48}},
		{PartRightLeg, vec3{bodyX, 20, -2}, vec3{4, 12, 4}, [3]int{4, 12, 4}, [2]int{0, 16}},
		{PartLeftLeg, vec3{bodyX + 4, 20, -2}, vec3{4, 12, 4}, [3]int{4, 12, 4}, [2]int{16, 48}},
	}
	if layer == 0 {
		return base
	}
	overlayRegion := map[Part][2]int{
		PartHead: {32, 0}, PartBody: {16, 32}, PartRightArm: {40, 32},
		PartLeftArm: {48, 48}, PartRightLeg: {0, 32}, PartLeftLeg: {0, 48},
	}
	out := make([]partDef, len(base))
	for i, p := range base {
		e := float32(0.25)
		if p.part == PartHead {
			e = 0.5
		}
		out[i] = partDef{
			part:   p.part,
			origin: vec3{p.origin.x - e, p.origin.y - e, p.origin.z - e},
			size:   vec3{p.size.x + 2*e, p.size.y + 2*e, p.size.z + 2*e},
			tex:    p.tex,
			region: overlayRegion[p.part],
		}
	}
	return out
}

func (m *Model) pivot(p Part) vec3 {
	fw := m.figureWidth()
	armW := m.armWidth()
	bodyX := (fw - 8) / 2
	switch p {
	case PartHead, PartBody:
		return vec3{fw / 2, 8, 0}
	case PartRightArm:
		return vec3{bodyX + armW/2, 8, 0}
	case PartLeftArm:
		return vec3{bodyX + 8 + armW/2, 8, 0}
	case PartRightLeg:
		return vec3{bodyX + 2, 20, 0}
	case PartLeftLeg:
		return vec3{bodyX + 6, 20, 0}
	}
	return vec3{}
}

type faceDef struct {
	corners [4]vec3 // CCW seen from outside, in y-down figure space
	uv      [4][2]float32
	su, sv  int
	sw, sh  int
}

// facesOf ports PlumeMC part_faces (mirroring skinview3d setUVs): sides
// are character-right, front, character-left, back strips; top/bottom
// strips have the back edge as their top row.
func facesOf(p partDef) [6]faceDef {
	x0, y0, z0 := p.origin.x, p.origin.y, p.origin.z
	x1, y1, z1 := x0+p.size.x, y0+p.size.y, z0+p.size.z
	rx, ry := p.region[0], p.region[1]
	w, h, d := p.tex[0], p.tex[1], p.tex[2]
	tl := [2]float32{0, 0}
	tr := [2]float32{1, 0}
	br := [2]float32{1, 1}
	bl := [2]float32{0, 1}
	quad := [4][2]float32{tl, tr, br, bl}
	front := faceDef{[4]vec3{{x0, y0, z1}, {x1, y0, z1}, {x1, y1, z1}, {x0, y1, z1}}, quad, rx + d, ry + d, w, h}
	back := faceDef{[4]vec3{{x1, y0, z0}, {x0, y0, z0}, {x0, y1, z0}, {x1, y1, z0}}, quad, rx + d + w + d, ry + d, w, h}
	right := faceDef{[4]vec3{{x0, y0, z0}, {x0, y0, z1}, {x0, y1, z1}, {x0, y1, z0}}, quad, rx, ry + d, d, h}
	left := faceDef{[4]vec3{{x1, y0, z1}, {x1, y0, z0}, {x1, y1, z0}, {x1, y1, z1}}, quad, rx + d + w, ry + d, d, h}
	top := faceDef{[4]vec3{{x0, y0, z0}, {x1, y0, z0}, {x1, y0, z1}, {x0, y0, z1}}, quad, rx + d, ry, w, d}
	bottomUV := [4][2]float32{bl, br, tr, tl}
	bottom := faceDef{[4]vec3{{x0, y1, z1}, {x1, y1, z1}, {x1, y1, z0}, {x0, y1, z0}}, bottomUV, rx + d + w, ry, w, d}
	return [6]faceDef{front, back, right, left, top, bottom}
}

func (m *Model) capeFaces() []faceDef {
	if m.Cape == nil {
		return nil
	}
	fw := m.figureWidth()
	const (
		cols = 7
		rows = 8
	)
	cx := fw / 2
	yTop, yBot := float32(7.4), float32(25.6)
	// A curved drape: the cloth hugs the shoulders, then rolls outward into
	// a soft flare at the hem so shading changes smoothly across the fall.
	drape := func(t float32) float32 { return -2.35 - 0.55*t - 2.55*t*t }
	halfAt := func(t float32) float32 { return 5 + 0.9*t*t }
	// The cross-section is a soft arc that opens a little toward the hem.
	wrap := func(u, t float32) float32 {
		sx := (u - 0.5) * 2
		return (0.78 + 0.22*t) * sx * sx
	}
	thick := float32(0.55)
	pos := func(x, y, u, t float32, front bool) vec3 {
		z := drape(t) + wrap(u, t)
		if front {
			z += thick
		}
		return vec3{x, y, z}
	}
	var out []faceDef
	for row := 0; row < rows; row++ {
		t0 := float32(row) / rows
		t1 := float32(row+1) / rows
		ya := yTop + (yBot-yTop)*t0
		yb := yTop + (yBot-yTop)*t1
		ybDraw, t1Draw := yb, t1
		if row < rows-1 {
			ybDraw += 0.12
			t1Draw = (ybDraw - yTop) / (yBot - yTop)
		}
		for col := 0; col < cols; col++ {
			u0 := float32(col) / cols
			u1 := float32(col+1) / cols
			ha, hb := halfAt(t0), halfAt(t1Draw)
			xa := cx - ha + 2*ha*u0
			xb := cx - ha + 2*ha*u1
			xaBot := cx - hb + 2*hb*u0
			xbTop := cx - hb + 2*hb*u1
			xa -= 0.055
			xb += 0.055
			xaBot -= 0.055
			xbTop += 0.055
			backUV := [4][2]float32{{u1, t0}, {u0, t0}, {u0, t1}, {u1, t1}}
			frontUV := [4][2]float32{{u0, t0}, {u1, t0}, {u1, t1}, {u0, t1}}
			out = append(out,
				faceDef{
					corners: [4]vec3{
						pos(xb, ya, u1, t0, false), pos(xa, ya, u0, t0, false),
						pos(xaBot, ybDraw, u0, t1Draw, false), pos(xbTop, ybDraw, u1, t1Draw, false),
					},
					uv: backUV, su: 1, sv: 0, sw: 10, sh: 16,
				},
				faceDef{
					corners: [4]vec3{
						pos(xa, ya, u0, t0, true), pos(xb, ya, u1, t0, true),
						pos(xbTop, ybDraw, u1, t1Draw, true), pos(xaBot, ybDraw, u0, t1Draw, true),
					},
					uv: frontUV, su: 1, sv: 0, sw: 10, sh: 16,
				},
			)
		}
		// Left and right thickness edges for this band, both windings so
		// either side shows when the model turns.
		for _, col := range []int{0, cols - 1} {
			u := float32(col) / cols
			ha, hb := halfAt(t0), halfAt(t1Draw)
			xTop := cx - ha + 2*ha*u
			xBot := cx - hb + 2*hb*u
			uvEdge := [4][2]float32{{0, t0}, {1, t0}, {1, t1}, {0, t1}}
			out = append(out,
				faceDef{
					corners: [4]vec3{
						pos(xTop, ya, u, t0, false), pos(xTop, ya, u, t0, true),
						pos(xBot, ybDraw, u, t1Draw, true), pos(xBot, ybDraw, u, t1Draw, false),
					},
					uv: uvEdge, su: 1, sv: 0, sw: 10, sh: 16,
				},
				faceDef{
					corners: [4]vec3{
						pos(xTop, ya, u, t0, true), pos(xTop, ya, u, t0, false),
						pos(xBot, ybDraw, u, t1Draw, false), pos(xBot, ybDraw, u, t1Draw, true),
					},
					uv: uvEdge, su: 1, sv: 0, sw: 10, sh: 16,
				},
			)
		}
	}
	// Bottom hem thickness strip.
	bh := halfAt(1)
	for col := 0; col < cols; col++ {
		u0 := float32(col) / cols
		u1 := float32(col+1) / cols
		xa := cx - bh + 2*bh*u0
		xb := cx - bh + 2*bh*u1
		uvHem := [4][2]float32{{u0, 0.98}, {u1, 0.98}, {u1, 1}, {u0, 1}}
		out = append(out,
			faceDef{
				corners: [4]vec3{
					pos(xa, yBot, u0, 1, false), pos(xb, yBot, u1, 1, false),
					pos(xb, yBot, u1, 1, true), pos(xa, yBot, u0, 1, true),
				},
				uv: uvHem, su: 1, sv: 0, sw: 10, sh: 16,
			},
			faceDef{
				corners: [4]vec3{
					pos(xa, yBot, u0, 1, true), pos(xb, yBot, u1, 1, true),
					pos(xb, yBot, u1, 1, false), pos(xa, yBot, u0, 1, false),
				},
				uv: uvHem, su: 1, sv: 0, sw: 10, sh: 16,
			},
		)
	}
	return out
}

func capePivot(m *Model) vec3 {
	return vec3{m.figureWidth() / 2, 7.6, -2.45}
}

func poseOf(p Pose, part Part) [3]float32 {
	switch part {
	case PartHead:
		return p.Head
	case PartBody:
		return p.Body
	case PartRightArm:
		return p.RightArm
	case PartLeftArm:
		return p.LeftArm
	case PartRightLeg:
		return p.RightLeg
	case PartLeftLeg:
		return p.LeftLeg
	}
	return [3]float32{}
}

type pt struct{ x, y, z float32 }

func quadUV(pts [4]pt, uv [4][2]float32, x, y float32) (u, v, z float32, ok bool) {
	bary := func(a, b, c pt) (float32, float32, float32, bool) {
		v0x, v0y := b.x-a.x, b.y-a.y
		v1x, v1y := c.x-a.x, c.y-a.y
		v2x, v2y := x-a.x, y-a.y
		det := v0x*v1y - v1x*v0y
		if math.Abs(float64(det)) < 1e-9 {
			return 0, 0, 0, false
		}
		s := (v2x*v1y - v1x*v2y) / det
		t := (v0x*v2y - v2x*v0y) / det
		if s < -1e-4 || t < -1e-4 || s+t > 1+1e-4 {
			return 0, 0, 0, false
		}
		return s, t, a.z + s*(b.z-a.z) + t*(c.z-a.z), true
	}
	if s, t, z, ok1 := bary(pts[0], pts[1], pts[2]); ok1 {
		return uv[0][0]*(1-s-t) + uv[1][0]*s + uv[2][0]*t,
			uv[0][1]*(1-s-t) + uv[1][1]*s + uv[2][1]*t, z, true
	}
	if s, t, z, ok2 := bary(pts[0], pts[2], pts[3]); ok2 {
		return uv[0][0]*(1-s-t) + uv[2][0]*s + uv[3][0]*t,
			uv[0][1]*(1-s-t) + uv[2][1]*s + uv[3][1]*t, z, true
	}
	return 0, 0, 0, false
}

// Render draws the model into a w x h RGBA image (transparent
// background). Orthographic projection: yaw 0/pitch 0 is the front
// view, exactly as in PlumeMC preview_3d.rs. The figure is fit into
// the frame without distortion and centered with transparent margins.
func (m *Model) Render(w, h int, pose Pose, o Options) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	if w <= 0 || h <= 0 {
		return out
	}
	scale := math.Min(float64(w)/viewW, float64(h)/viewH)
	if scale < 1 {
		scale = 1
	}
	// Supersample 2x for smooth silhouette edges (bilinear downsample).
	sup := 2
	outW := int(viewW*scale*float64(sup) + 0.5)
	outH := int(viewH*scale*float64(sup) + 0.5)
	if outW > w*sup {
		outW = w * sup
	}
	if outH > h*sup {
		outH = h * sup
	}
	buf := image.NewRGBA(image.Rect(0, 0, outW, outH))
	zbuf := make([]float32, outW*outH)
	for i := range zbuf {
		zbuf[i] = float32(math.Inf(-1))
	}
	fw := m.figureWidth()
	center := [2]float32{fw / 2, 16}
	shift := [2]float32{(viewW - fw) / 2, (viewH - 32) / 2}
	fscale := float32(scale) * float32(sup)
	rotate := func(v vec3) pt {
		sy, cy := sinf(o.Yaw), cosf(o.Yaw)
		sp, cp := sinf(o.Pitch), cosf(o.Pitch)
		x, y, z := v.x-center[0], v.y-center[1], v.z
		x1 := x*cy + z*sy
		z1 := -x*sy + z*cy
		y2 := y*cp - z1*sp
		z2 := y*sp + z1*cp
		return pt{x1 + center[0] + shift[0], y2 + center[1] + shift[1], z2}
	}

	raster := func(faces []faceDef, tex *image.RGBA) {
		if tex == nil {
			return
		}
		for _, f := range faces {
			var pts [4]pt
			for i, cn := range f.corners {
				pts[i] = rotate(cn)
			}
			area2 := (pts[1].x-pts[0].x)*(pts[2].y-pts[0].y) - (pts[1].y-pts[0].y)*(pts[2].x-pts[0].x)
			if area2 <= 0 {
				continue
			}
			shade := faceShade(pts)
			minX, maxX := pts[0].x, pts[0].x
			minY, maxY := pts[0].y, pts[0].y
			for _, q := range pts[1:] {
				if q.x < minX {
					minX = q.x
				}
				if q.x > maxX {
					maxX = q.x
				}
				if q.y < minY {
					minY = q.y
				}
				if q.y > maxY {
					maxY = q.y
				}
			}
			px0 := int(math.Floor(float64(minX * fscale)))
			px1 := int(math.Ceil(float64(maxX * fscale)))
			py0 := int(math.Floor(float64(minY * fscale)))
			py1 := int(math.Ceil(float64(maxY * fscale)))
			if px0 < 0 {
				px0 = 0
			}
			if py0 < 0 {
				py0 = 0
			}
			if px1 > outW {
				px1 = outW
			}
			if py1 > outH {
				py1 = outH
			}
			for py := py0; py < py1; py++ {
				for px := px0; px < px1; px++ {
					fx := (float32(px) + 0.5) / fscale
					fy := (float32(py) + 0.5) / fscale
					u, v, z, ok := quadUV(pts, f.uv, fx, fy)
					if !ok {
						continue
					}
					zi := py*outW + px
					if z <= zbuf[zi] {
						continue
					}
					tx := f.su + int(u*float32(f.sw))
					if tx >= f.su+f.sw {
						tx = f.su + f.sw - 1
					}
					ty := f.sv + int(v*float32(f.sh))
					if ty >= f.sv+f.sh {
						ty = f.sv + f.sh - 1
					}
					tb := tex.Bounds()
					if tx < tb.Min.X || ty < tb.Min.Y || tx >= tb.Max.X || ty >= tb.Max.Y {
						continue
					}
					c := tex.RGBAAt(tx, ty)
					if c.A == 0 {
						continue
					}
					zbuf[zi] = z
					buf.SetRGBA(px, py, color.RGBA{uint8(float32(c.R) * shade), uint8(float32(c.G) * shade), uint8(float32(c.B) * shade), c.A})
				}
			}
		}
	}

	for p := Part(0); p < numParts; p++ {
		pr := poseOf(pose, p)
		if p == PartBody {
			pr = [3]float32{} // body stays upright; bob comes from BodyY
		}
		piv := m.pivot(p)
		for layer := 0; layer < 2; layer++ {
			var pd partDef
			for _, d := range m.parts(layer) {
				if d.part == p {
					pd = d
				}
			}
			faces := facesOf(pd)
			for fi := range faces {
				for ci := range faces[fi].corners {
					v := faces[fi].corners[ci]
					rel := vec3{v.x - piv.x, v.y - piv.y, v.z - piv.z}
					r := rotEuler(rel, pr[0], pr[1], pr[2])
					faces[fi].corners[ci] = vec3{r.x + piv.x, r.y + piv.y - pose.BodyY, r.z + piv.z}
				}
			}
			raster(faces[:], m.Skin)
		}
	}
	if cape := m.capeFaces(); len(cape) > 0 {
		piv := capePivot(m)
		for fi := range cape {
			for ci := range cape[fi].corners {
				v := cape[fi].corners[ci]
				rel := vec3{v.x - piv.x, v.y - piv.y, v.z - piv.z}
				// Lower bands lag a touch more than the top, so the cloth
				// ripples instead of swinging as one rigid card.
				yOff := cape[fi].corners[ci].y - piv.y
				angle := pose.Cape * (1 + yOff*0.04)
				r := rotEuler(rel, angle, 0, 0)
				cape[fi].corners[ci] = vec3{r.x + piv.x, r.y + piv.y - pose.BodyY, r.z + piv.z}
			}
		}
		raster(cape, m.Cape)
	}

	ox, oy := (w*sup-outW)/2, (h*sup-outH)/2
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var r, g, b, a uint32
			for dy := 0; dy < sup; dy++ {
				for dx := 0; dx < sup; dx++ {
					sx, sy := x*sup-ox+dx, y*sup-oy+dy
					if sx < 0 || sy < 0 || sx >= outW || sy >= outH {
						continue
					}
					c := buf.RGBAAt(sx, sy)
					r += uint32(c.R)
					g += uint32(c.G)
					b += uint32(c.B)
					a += uint32(c.A)
				}
			}
			n := uint32(sup * sup)
			out.SetRGBA(x, y, color.RGBA{uint8(r / n), uint8(g / n), uint8(b / n), uint8(a / n)})
		}
	}
	return out
}

// ShadeFace is kept for API compatibility. The orthographic renderer
// samples texels unshaded, like PlumeMC/skinview3d default materials.
func ShadeFace(face int) float32 {
	switch face {
	case 0:
		return 1.0
	case 1:
		return 0.5
	default:
		return 0.8
	}
}
