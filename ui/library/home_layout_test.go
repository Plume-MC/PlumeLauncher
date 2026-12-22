package library

import (
	"testing"
	"time"

	"plumelauncher/internal/instances"
	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

// TestHomeGridFourColumnsAndAlignedEdge guards the layout feedback:
// four cards per row at 1920 (the library view alone is 1848 wide
// once the 72px shell rail is accounted for), equal pitch, and the
// card grid shares the same right edge as the header/hero/toolbar
// above it (inset 6 compensates the GridView cell padding).
func TestHomeGridFourColumnsAndAlignedEdge(t *testing.T) {
	a := appmodel.NewApp()
	a.SetInstances([]instances.Instance{
		{ID: "main", Name: "Main", MCVersion: "1.20.1", Loader: instances.LoaderVanilla, State: instances.StateReady, CreatedAt: time.Date(2026, 1, 9, 0, 0, 0, 0, time.UTC)},
		{ID: "c1", Name: "Card One", MCVersion: "1.21", Loader: instances.LoaderFabric, State: instances.StateNotInstalled, CreatedAt: time.Date(2026, 1, 8, 0, 0, 0, 0, time.UTC)},
		{ID: "c2", Name: "Card Two", MCVersion: "1.21", Loader: instances.LoaderQuilt, State: instances.StateNotInstalled, CreatedAt: time.Date(2026, 1, 7, 0, 0, 0, 0, time.UTC)},
		{ID: "c3", Name: "Card Three", MCVersion: "1.21", Loader: instances.LoaderVanilla, State: instances.StateNotInstalled, CreatedAt: time.Date(2026, 1, 6, 0, 0, 0, 0, time.UTC)},
		{ID: "c4", Name: "Card Four", MCVersion: "1.21", Loader: instances.LoaderVanilla, State: instances.StateNotInstalled, CreatedAt: time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)},
		{ID: "c5", Name: "Card Five", MCVersion: "1.21", Loader: instances.LoaderVanilla, State: instances.StateNotInstalled, CreatedAt: time.Date(2026, 1, 4, 0, 0, 0, 0, time.UTC)},
	})
	tt := ui.NewTester(func() { View(a) }, 1848, 1080)
	tt.Frame()
	shelf := a.Shelf.Get()
	if len(shelf) != 5 {
		t.Fatalf("shelf len = %d, want 5", len(shelf))
	}
	var row1 []ui.Rect
	for _, inst := range shelf[:4] {
		r, ok := tt.Find("Open details for " + inst.Name)
		if !ok {
			t.Fatalf("gear for %q not found, texts %q", inst.Name, tt.Texts())
		}
		row1 = append(row1, r)
	}
	// Four cards share one row: same Y and equal pitch (1px tolerance).
	for i := 1; i < len(row1); i++ {
		if d := row1[i].Y - row1[0].Y; d > 1 || d < -1 {
			t.Errorf("card %d Y=%v differs from row Y=%v", i, row1[i].Y, row1[0].Y)
		}
	}
	pitch := row1[1].X - row1[0].X
	if pitch <= 0 {
		t.Fatalf("cards must lay out left to right, pitch=%v", pitch)
	}
	for i := 2; i < len(row1); i++ {
		if d := (row1[i].X - row1[i-1].X) - pitch; d > 1 || d < -1 {
			t.Errorf("card %d pitch = %v, want %v", i, row1[i].X-row1[i-1].X, pitch)
		}
	}
	// Fifth card wraps to the next row.
	last, ok := tt.Find("Open details for " + shelf[4].Name)
	if !ok {
		t.Fatalf("fifth gear not found")
	}
	if last.Y <= row1[0].Y {
		t.Errorf("fifth card must wrap below row 1: Y=%v row1=%v", last.Y, row1[0].Y)
	}
	// Right edges align: card right = gear right + 17 (16 padding + 1
	// border); header button right is the shared content edge.
	newBtn, ok := tt.Find("New Instance")
	if !ok {
		t.Fatal("New Instance button not found")
	}
	cardRight := row1[3].X + row1[3].W + 17
	contentRight := newBtn.X + newBtn.W
	if d := cardRight - contentRight; d > 2 || d < -2 {
		t.Errorf("grid right edge %v not flush with header right edge %v (diff %v)", cardRight, contentRight, d)
	}
	// Left edges align: first card's name text starts 76px inside the
	// card (16 padding + 1 border + 48 icon + 12 gap is 77 incl border);
	// compare with the title's left text edge.
	title, ok := tt.Find("Your Minecraft")
	if !ok {
		t.Fatal("title not found")
	}
	name, ok := tt.Find(shelf[0].Name)
	if !ok {
		t.Fatal("first card name not found")
	}
	cardLeft := name.X - 77
	if d := cardLeft - title.X; d > 4 || d < -4 {
		t.Errorf("grid left edge %v not flush with title left edge %v (diff %v)", cardLeft, title.X, d)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
