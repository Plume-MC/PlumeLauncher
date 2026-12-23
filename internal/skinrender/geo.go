package skinrender

import "math"

// Quad is one textured face in screen space, ready for any rasterizer:
// the CPU image renderer here, or a GPU shader that samples the atlas.
type Quad struct {
	Rects  [4][2]float32 // canvas units (24x40 view), corners in faceDef order
	UV     [4][2]float32 // per-corner (u,v) in 0..1 over the face rect
	SU, SV int
	SW, SH int
	Z      [4]float32 // depth per corner (larger = nearer)
	Area2  float32    // signed screen area *2; <=0 faces away (CPU culls these)
	Shade  float32    // view-space face shading multiplier in (0,1]
	Cape   bool       // quad samples the cape texture instead of the skin atlas
}

// ProjectedQuads returns every face of the posed model (both layers) in
// canvas coordinates (viewW x viewH, y down), with per-corner depth.
func (m *Model) ProjectedQuads(pose Pose, o Options) []Quad {
	fw := m.figureWidth()
	center := [2]float32{fw / 2, 16}
	shift := [2]float32{(viewW - fw) / 2, (viewH - 32) / 2}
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
	var out []Quad
	for p := Part(0); p < numParts; p++ {
		pr := poseOf(pose, p)
		if p == PartBody {
			pr = [3]float32{}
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
			for _, f := range faces {
				var pts [4]pt
				for i, cn := range f.corners {
					v := cn
					rel := vec3{v.x - piv.x, v.y - piv.y, v.z - piv.z}
					r := rotEuler(rel, pr[0], pr[1], pr[2])
					wv := vec3{r.x + piv.x, r.y + piv.y - pose.BodyY, r.z + piv.z}
					pts[i] = rotate(wv)
				}
				area2 := (pts[1].x-pts[0].x)*(pts[2].y-pts[0].y) - (pts[1].y-pts[0].y)*(pts[2].x-pts[0].x)
				q := Quad{SU: f.su, SV: f.sv, SW: f.sw, SH: f.sh, Area2: area2, Shade: faceShade(pts)}
				for i := range pts {
					q.Rects[i] = [2]float32{pts[i].x, pts[i].y}
					q.Z[i] = pts[i].z
					q.UV[i] = f.uv[i]
				}
				out = append(out, q)
			}
		}
	}
	if cape := m.capeFaces(); len(cape) > 0 {
		piv := capePivot(m)
		for _, f := range cape {
			var pts [4]pt
			for i, cn := range f.corners {
				rel := vec3{cn.x - piv.x, cn.y - piv.y, cn.z - piv.z}
				yOff := cn.y - piv.y
				r := rotEuler(rel, pose.Cape*(1+yOff*0.04), 0, 0)
				wv := vec3{r.x + piv.x, r.y + piv.y - pose.BodyY, r.z + piv.z}
				pts[i] = rotate(wv)
			}
			area2 := (pts[1].x-pts[0].x)*(pts[2].y-pts[0].y) - (pts[1].y-pts[0].y)*(pts[2].x-pts[0].x)
			q := Quad{SU: f.su, SV: f.sv, SW: f.sw, SH: f.sh, Area2: area2, Shade: faceShade(pts), Cape: true}
			for i := range pts {
				q.Rects[i] = [2]float32{pts[i].x, pts[i].y}
				q.Z[i] = pts[i].z
				q.UV[i] = f.uv[i]
			}
			out = append(out, q)
		}
	}
	return out
}

// faceShade returns a per-face brightness from the view-space normal:
// light comes from above-front, so front faces are brightest and
// side/top faces sit darker, like skinview3d. pts are view-space
// corners with depth in z (larger = nearer); y grows downward.
func faceShade(pts [4]pt) float32 {
	v1x, v1y, v1z := pts[1].x-pts[0].x, pts[1].y-pts[0].y, pts[1].z-pts[0].z
	v2x, v2y, v2z := pts[3].x-pts[0].x, pts[3].y-pts[0].y, pts[3].z-pts[0].z
	nx := v1y*v2z - v1z*v2y
	ny := v1z*v2x - v1x*v2z
	nz := v1x*v2y - v1y*v2x
	l := math.Sqrt(float64(nx*nx + ny*ny + nz*nz))
	if l == 0 {
		return 1
	}
	z := float64(nz) / l
	if z < 0 {
		z = 0
	}
	up := -float64(ny) / l
	if up < 0 {
		up = 0
	}
	shade := 0.68 + 0.32*z + 0.10*up
	if shade > 1 {
		shade = 1
	}
	return float32(shade)
}
