package library

import (
	"testing"
	"time"

	"plumelauncher/internal/instances"
	"plumelauncher/internal/services"
	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

// TestHomeGridFourColumnsAndAlignedEdge guards the layout feedback:
// four equal-width cards per row at 1920 (the library view alone is
// 1848 wide once the 72px shell rail is accounted for), identical
// width and pitch on partial rows too, and cards flush with the
// header edge. Cards must also share one height across states.
func TestHomeGridFourColumnsAndAlignedEdge(t *testing.T) {
	a := appmodel.NewApp()
	a.SetInstances([]instances.Instance{
		{ID: "main", Name: "Main", MCVersion: "1.20.1", Loader: instances.LoaderVanilla, State: instances.StateReady, CreatedAt: time.Date(2026, 1, 9, 0, 0, 0, 0, time.UTC)},
		{ID: "c1", Name: "Card One", MCVersion: "1.21", Loader: instances.LoaderFabric, State: instances.StateNotInstalled, CreatedAt: time.Date(2026, 1, 8, 0, 0, 0, 0, time.UTC)},
		{ID: "c2", Name: "Card Two", MCVersion: "1.21", Loader: instances.LoaderQuilt, State: instances.StateNotInstalled, CreatedAt: time.Date(2026, 1, 7, 0, 0, 0, 0, time.UTC)},
		{ID: "c3", Name: "Card Three", MCVersion: "1.21", Loader: instances.LoaderVanilla, State: instances.StateCrashed, CreatedAt: time.Date(2026, 1, 6, 0, 0, 0, 0, time.UTC)},
		{ID: "c4", Name: "Card Four", MCVersion: "1.21", Loader: instances.LoaderVanilla, State: instances.StateFailed, CreatedAt: time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)},
		{ID: "c5", Name: "Card Five", MCVersion: "1.21", Loader: instances.LoaderVanilla, State: instances.StateNotInstalled, CreatedAt: time.Date(2026, 1, 4, 0, 0, 0, 0, time.UTC)},
	})
	// Downloading on c2 so the progress strip state is part of the check.
	a.Store.Update(func(m *appmodel.Model) {
		m.States["c2"] = string(instances.StateDownloading)
		m.Downloads["c2"] = services.DownloadProgressEvent{InstanceID: "c2", Status: "downloading", FileProgress: 2, TotalFiles: 5}
	})
	tt := ui.NewTester(func() { View(a) }, 1848, 1080)
	tt.Frame()
	shelf := a.Shelf.Get()
	if len(shelf) != 5 {
		t.Fatalf("shelf len = %d, want 5", len(shelf))
	}
	gears := make([]ui.Rect, 0, len(shelf))
	names := make([]ui.Rect, 0, len(shelf))
	for _, inst := range shelf {
		g, ok := tt.Find("Open details for " + inst.Name)
		if !ok {
			t.Fatalf("gear for %q not found, texts %q", inst.Name, tt.Texts())
		}
		n, ok := tt.Find(inst.Name)
		if !ok {
			t.Fatalf("name for %q not found", inst.Name)
		}
		gears = append(gears, g)
		names = append(names, n)
	}
	// Row 1: four cards, same Y, same name width, equal pitch.
	for i := 1; i < 4; i++ {
		if d := gears[i].Y - gears[0].Y; d > 1 || d < -1 {
			t.Errorf("row 1 card %d Y=%v differs from Y=%v", i, gears[i].Y, gears[0].Y)
		}
		if d := names[i].W - names[0].W; d > 1 || d < -1 {
			t.Errorf("row 1 card %d width=%v differs from %v", i, names[i].W, names[0].W)
		}
	}
	pitch := gears[1].X - gears[0].X
	for i := 2; i < 4; i++ {
		if d := (gears[i].X - gears[i-1].X) - pitch; d > 1 || d < -1 {
			t.Errorf("row 1 card %d pitch = %v, want %v", i, gears[i].X-gears[i-1].X, pitch)
		}
	}
	// Partial row (card five) keeps the same card width and left column
	// X as row 1 — the bug this test exists for.
	if d := gears[4].X - gears[0].X; d > 1 || d < -1 {
		t.Errorf("second row first card X=%v, want %v (same column)", gears[4].X, gears[0].X)
	}
	if d := names[4].W - names[0].W; d > 1 || d < -1 {
		t.Errorf("second row card width=%v, want %v", names[4].W, names[0].W)
	}
	if gears[4].Y <= gears[0].Y {
		t.Errorf("fifth card must wrap below row 1: Y=%v row1=%v", gears[4].Y, gears[0].Y)
	}
	// Equal height across states: gear Y minus name Y is constant when
	// cards stretch to the same row height.
	for i := 1; i < 4; i++ {
		d0 := gears[0].Y - names[0].Y
		di := gears[i].Y - names[i].Y
		if d := di - d0; d > 1 || d < -1 {
			t.Errorf("card %d inner height offset=%v differs from card 0 offset=%v", i, di, d0)
		}
	}
	// Left edge: title left edge equals first card name X minus 77
	// (16 padding + 1 + 48 icon + 12 gap). No inset now.
	title, ok := tt.Find("Your Minecraft")
	if !ok {
		t.Fatal("title not found")
	}
	if d := (names[0].X - 77) - title.X; d > 4 || d < -4 {
		t.Errorf("grid left edge %v not flush with title left edge %v (diff %v)", names[0].X-77, title.X, d)
	}
	// Right edge: last card in row 1's gear right edge + 17 (16 padding +
	// 1 border is gone; gear sits at padding edge) equals New Instance right.
	newBtn, ok := tt.Find("New Instance")
	if !ok {
		t.Fatal("New Instance button not found")
	}
	contentRight := newBtn.X + newBtn.W
	cardRight := gears[3].X + gears[3].W + 16
	if d := cardRight - contentRight; d > 2 || d < -2 {
		t.Errorf("grid right edge %v not flush with header right edge %v (diff %v)", cardRight, contentRight, d)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

// TestHomeGridNarrowWidthColumns checks the 1280 window floor (1208
// content width once the 72px rail is on screen, rendered here as
// 1208 wide library view): 3 equal columns, partial row same width.
func TestHomeGridNarrowWidthColumns(t *testing.T) {
	a := appmodel.NewApp()
	var list []instances.Instance
	for i := 0; i < 6; i++ {
		list = append(list, instances.Instance{
			ID: "n" + string(rune('a'+i)), Name: "Narrow " + string(rune('A'+i)), MCVersion: "1.21",
			Loader: instances.LoaderVanilla, State: instances.StateNotInstalled,
			CreatedAt: time.Date(2026, 1, i+1, 0, 0, 0, 0, time.UTC),
		})
	}
	list[0].State = instances.StateReady
	a.SetInstances(list)
	tt := ui.NewTester(func() { View(a) }, 1208, 900)
	tt.Frame()
	shelf := a.Shelf.Get()
	if len(shelf) != 5 {
		t.Fatalf("shelf len = %d, want 5", len(shelf))
	}
	var widths []float32
	var xs []float32
	for _, inst := range shelf {
		r, ok := tt.Find(inst.Name)
		if !ok {
			t.Fatalf("name %q not found", inst.Name)
		}
		widths = append(widths, r.W)
		xs = append(xs, r.X)
	}
	// 3 columns: card 4 starts row 2 under column 1 (same X).
	if xs[3] != xs[0] {
		t.Errorf("fourth card X=%v, want %v (row 2 column 1)", xs[3], xs[0])
	}
	if xs[1] <= xs[0] || xs[2] <= xs[1] {
		t.Errorf("unexpected card X order %v", xs)
	}
	for i := 1; i < len(widths); i++ {
		if d := widths[i] - widths[0]; d > 1 || d < -1 {
			t.Errorf("card %d width=%v differs from %v", i, widths[i], widths[0])
		}
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
