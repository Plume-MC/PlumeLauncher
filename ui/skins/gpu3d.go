package skins

import (
	"cmp"
	"math"
	"slices"

	"plumelauncher/internal/skinrender"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// skinGPU samples the atlas (image0, 64x128) with one instanced draw:
// per instance, stride 16 = 4 corners (DIPs) + 4 absolute UVs. The
// fragment shader discards outside the rotated quad (barycentric test)
// and outside opaque texels. Occlusion is painter-sorted far-to-near
// on the Go side (mean depth from ProjectedQuads).
var skinGPU = shader.MustCompile(skinShaderSrc)

const skinShaderSrc = `package main

var Shade float

func Fragment(dst vec4, pos vec2) vec4 {
	c0 := vec2(instanceData(0), instanceData(1))
	c1 := vec2(instanceData(2), instanceData(3))
	c2 := vec2(instanceData(4), instanceData(5))
	c3 := vec2(instanceData(6), instanceData(7))
	uv0 := vec2(instanceData(8), instanceData(9))
	uv1 := vec2(instanceData(10), instanceData(11))
	uv2 := vec2(instanceData(12), instanceData(13))
	uv3 := vec2(instanceData(14), instanceData(15))
	v0 := c1 - c0
	v1 := c2 - c0
	v2 := pos - c0
	det := v0.x*v1.y - v1.x*v0.y
	uv := uv0
	ok := false
	if abs(det) > 0.000000001 {
		s := (v2.x*v1.y - v1.x*v2.y) / det
		t := (v0.x*v2.y - v2.x*v0.y) / det
		if s >= -0.001 && t >= -0.001 && s+t <= 1.001 {
			uv = uv0*(1-s-t) + uv1*s + uv2*t
			ok = true
		}
	}
	if !ok {
		v0 = c2 - c0
		v1 = c3 - c0
		det = v0.x*v1.y - v1.x*v0.y
		if abs(det) > 0.000000001 {
			s := (v2.x*v1.y - v1.x*v2.y) / det
			t := (v0.x*v2.y - v2.x*v0.y) / det
			if s >= -0.001 && t >= -0.001 && s+t <= 1.001 {
				uv = uv0*(1-s-t) + uv2*s + uv3*t
				ok = true
			}
		}
	}
	if !ok { discard() }
	texel := floor(uv * image0Size())
	col := image0At(texel + vec2(0.5, 0.5))
	if col.a < 0.02 { discard() }
	return vec4(col.rgb * Shade, col.a)
}`

func drawSkin3DGPU(p *ui.Painter, r ui.Rect, model *skinrender.Model, atlas *ui.Bitmap, yaw, pitch float32, pose skinrender.Pose) {
	if model == nil || atlas == nil {
		return
	}
	quads := model.ProjectedQuads(pose, skinrender.Options{Yaw: yaw, Pitch: pitch})
	slices.SortStableFunc(quads, func(a, b skinrender.Quad) int {
		return cmp.Compare(quadMeanZ(a), quadMeanZ(b))
	})
	scale := r.W / 24
	if s2 := r.H / 40; s2 < scale {
		scale = s2
	}
	ox := r.X + (r.W-24*scale)/2
	oy := r.Y + (r.H-40*scale)/2
	rects := make([]ui.Rect, 0, len(quads))
	data := make([]float32, 0, len(quads)*16)
	drawPass := func(cape bool) {
		rects = rects[:0]
		data = data[:0]
		bucket := float32(-1)
		flush := func() {
			if len(rects) == 0 {
				return
			}
			// Instance stride is capped at 16 floats, so shade rides a
			// uniform; runs of equal shade keep the painter order intact.
			skinGPU.DrawInstances(p, shader.Instances{Rects: rects, Data: data, Stride: 16}, shader.Options{
				Images:   [4]*ui.Bitmap{atlas},
				Uniforms: map[string]any{"Shade": bucket},
			})
			rects = rects[:0]
			data = data[:0]
		}
		for _, q := range quads {
			if q.Area2 <= 0 || q.Cape != cape {
				continue
			}
			b := float32(math.Round(float64(q.Shade*40)) / 40)
			if bucket >= 0 && b != bucket {
				flush()
			}
			bucket = b
			minX, minY := q.Rects[0][0], q.Rects[0][1]
			maxX, maxY := minX, minY
			for _, c := range q.Rects[1:] {
				if c[0] < minX {
					minX = c[0]
				}
				if c[0] > maxX {
					maxX = c[0]
				}
				if c[1] < minY {
					minY = c[1]
				}
				if c[1] > maxY {
					maxY = c[1]
				}
			}
			rx, ry := ox+minX*scale, oy+minY*scale
			rects = append(rects, ui.Rect{X: rx, Y: ry, W: (maxX - minX) * scale, H: (maxY - minY) * scale})
			var row [16]float32
			for i := 0; i < 4; i++ {
				// Instance-relative corners: Fragment's pos is relative to
				// this rect's top-left, so corners must be too.
				row[2*i] = q.Rects[i][0]*scale - minX*scale
				row[2*i+1] = q.Rects[i][1]*scale - minY*scale
				uOff := float32(0)
				if q.Cape {
					uOff = 64
				}
				row[8+2*i] = (uOff + float32(q.SU) + q.UV[i][0]*float32(q.SW)) / 128
				row[8+2*i+1] = (float32(q.SV) + q.UV[i][1]*float32(q.SH)) / 128
			}
			data = append(data, row[:]...)
		}
		flush()
	}
	// Draw cape before or after the figure depending on which side faces
	// the camera, so painted order stays correct across separate passes.
	if math.Cos(float64(yaw)) < 0 {
		drawPass(false)
		drawPass(true)
	} else {
		drawPass(true)
		drawPass(false)
	}
}

func quadMeanZ(q skinrender.Quad) float32 {
	return (q.Z[0] + q.Z[1] + q.Z[2] + q.Z[3]) / 4
}
