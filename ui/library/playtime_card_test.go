package library

import (
	"testing"
	"time"

	"plumelauncher/internal/instances"
	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func TestPlaytimeLabel(t *testing.T) {
	last := time.Date(2026, 12, 22, 10, 57, 0, 0, time.UTC)
	cases := []struct {
		inst instances.Instance
		want string
	}{
		{instances.Instance{}, ""},
		{instances.Instance{PlaytimeSeconds: 45}, "45s played"},
		{instances.Instance{PlaytimeSeconds: 1500}, "25m played"},
		{instances.Instance{PlaytimeSeconds: 3961, LastPlayedAt: &last}, "1h 06m played · last 22 Dec 10:57"},
		{instances.Instance{LastPlayedAt: &last}, "last 22 Dec 10:57"},
	}
	for _, c := range cases {
		if got := playtimeLabel(c.inst); got != c.want {
			t.Errorf("playtimeLabel(%+v) = %q want %q", c.inst, got, c.want)
		}
	}
}

func TestLibraryCardShowsPlaytime(t *testing.T) {
	last := time.Date(2026, 12, 22, 10, 57, 0, 0, time.UTC)
	a := appmodel.NewApp()
	a.SetInstances([]instances.Instance{
		{ID: "old", Name: "old", MCVersion: "1.10.2", Loader: instances.LoaderVanilla, State: instances.StateStopped, CreatedAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), PlaytimeSeconds: 3961, LastPlayedAt: &last},
		{ID: "new", Name: "fresh", MCVersion: "1.21", Loader: instances.LoaderFabric, State: instances.StateNotInstalled, CreatedAt: time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)},
	})
	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	if !tt.HasText("1h 06m played · last 22 Dec 10:57") {
		t.Fatalf("played card must show playtime meta, texts %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
