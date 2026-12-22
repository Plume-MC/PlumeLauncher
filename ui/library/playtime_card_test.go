package library

import (
	"testing"
	"time"

	"plumelauncher/internal/instances"
	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func TestMetaSegments(t *testing.T) {
	last := time.Date(2026, 12, 22, 10, 57, 0, 0, time.UTC)
	cases := []struct {
		inst instances.Instance
		want []string
	}{
		{instances.Instance{MCVersion: "1.20.1"}, []string{"world:1.20.1", "clock:0m", "calendar:Never played"}},
		{instances.Instance{MCVersion: "1.20.1", PlaytimeSeconds: 45}, []string{"world:1.20.1", "clock:under a minute", "calendar:Never played"}},
		{instances.Instance{MCVersion: "26.4", PlaytimeSeconds: 1500}, []string{"world:26.4", "clock:25m", "calendar:Never played"}},
		{instances.Instance{MCVersion: "26.4", PlaytimeSeconds: 3961, LastPlayedAt: &last}, []string{"world:26.4", "clock:1h 6m", "calendar:22 Dec 2026, 10:57"}},
		{instances.Instance{MCVersion: "26.4", PlaytimeSeconds: 3 * 3600}, []string{"world:26.4", "clock:3h", "calendar:Never played"}},
	}
	for _, c := range cases {
		segs := metaSegments(c.inst)
		if len(segs) != len(c.want) {
			t.Fatalf("metaSegments(%+v) len = %d, want %d", c.inst, len(segs), len(c.want))
		}
		for i, want := range c.want {
			if got := segs[i].icon + ":" + segs[i].text; got != want {
				t.Errorf("metaSegments(%+v)[%d] = %q want %q", c.inst, i, got, want)
			}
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
	// segments render there instead of on a shelf card.
	for _, want := range []string{"1.10.2", "1h 6m", "22 Dec 2026, 10:57"} {
		if !tt.HasText(want) {
			t.Fatalf("featured meta segment %q missing, texts %q", want, tt.Texts())
		}
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
