package library

import (
	"testing"
	"time"

	"plumelauncher/internal/instances"
	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func TestMetaLine(t *testing.T) {
	last := time.Date(2026, 12, 22, 10, 57, 0, 0, time.UTC)
	cases := []struct {
		inst instances.Instance
		want string
	}{
		{instances.Instance{MCVersion: "1.20.1"}, "1.20.1 · 0m · Never played"},
		{instances.Instance{MCVersion: "1.20.1", PlaytimeSeconds: 45}, "1.20.1 · under a minute · Never played"},
		{instances.Instance{MCVersion: "26.4", PlaytimeSeconds: 1500}, "26.4 · 25m · Never played"},
		{instances.Instance{MCVersion: "26.4", PlaytimeSeconds: 3961, LastPlayedAt: &last}, "26.4 · 1h 6m · 22 Dec 2026, 10:57"},
		{instances.Instance{MCVersion: "26.4", PlaytimeSeconds: 3 * 3600}, "26.4 · 3h · Never played"},
	}
	for _, c := range cases {
		if got := metaLine(c.inst); got != c.want {
			t.Errorf("metaLine(%+v) = %q want %q", c.inst, got, c.want)
		}
	}
}

func TestLibraryShowsPlaytimeMeta(t *testing.T) {
	last := time.Date(2026, 12, 22, 10, 57, 0, 0, time.UTC)
	a := appmodel.NewApp()
	a.SetInstances([]instances.Instance{
		{ID: "old", Name: "old", MCVersion: "1.10.2", Loader: instances.LoaderVanilla, State: instances.StateStopped, CreatedAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), PlaytimeSeconds: 3961, LastPlayedAt: &last},
		{ID: "new", Name: "fresh", MCVersion: "1.21", Loader: instances.LoaderFabric, State: instances.StateNotInstalled, CreatedAt: time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)},
	})
	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	// "old" has the played band, so it is the featured hero; its meta
	// line renders there instead of on a shelf card.
	if !tt.HasText("1.10.2 · 1h 6m · 22 Dec 2026, 10:57") {
		t.Fatalf("featured meta line missing, texts %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
