package skinrender

import (
	"image"
	_ "image/png"
	"os"
	"testing"
)

func TestQuadShadeFrontBrightest(t *testing.T) {
	f, err := os.Open("testdata/steve.png")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	m := NewModel(img, false)
	quads := m.ProjectedQuads(Idle(0), Options{})
	if len(quads) == 0 {
		t.Fatal("no quads projected")
	}
	maxShade, minShade := float32(0), float32(2)
	for _, q := range quads {
		if q.Shade <= 0 || q.Shade > 1 {
			t.Fatalf("shade out of range: %v", q.Shade)
		}
		if q.Shade > maxShade {
			maxShade = q.Shade
		}
		if q.Shade < minShade {
			minShade = q.Shade
		}
	}
	if maxShade < 0.95 {
		t.Fatalf("front faces should shade near 1.0, max=%v", maxShade)
	}
	if minShade >= maxShade {
		t.Fatalf("expected darker side/back faces: min=%v max=%v", minShade, maxShade)
	}
}
