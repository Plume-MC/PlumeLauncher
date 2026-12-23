package appmodel

import (
	"testing"
	"time"

	"plumelauncher/internal/instances"
)

func TestFilteredRecentSort(t *testing.T) {
	at := func(day int) time.Time { return time.Date(2026, 12, day, 12, 0, 0, 0, time.UTC) }
	played := func(day int) *time.Time { return &[]time.Time{at(day)}[0] }
	a := NewApp()
	a.SetInstances([]instances.Instance{
		{ID: "b", Name: "bravo", CreatedAt: at(22)},
		{ID: "a", Name: "alpha", CreatedAt: at(1), LastPlayedAt: played(20)},
		{ID: "c", Name: "charlie", CreatedAt: at(2), LastPlayedAt: played(22)},
		{ID: "d", Name: "delta", CreatedAt: at(3), LastPlayedAt: played(20)},
	})
	a.SetView(func(v *ViewState) { v.Sort = "recent" })
	got := a.Filtered.Get()
	var ids []string
	for _, inst := range got {
		ids = append(ids, inst.ID)
	}
	// Latest played first; equal lastPlayed falls back to newer CreatedAt;
	// never-played last.
	want := []string{"c", "d", "a", "b"}
	if len(ids) != len(want) {
		t.Fatalf("ids = %v, want %v", ids, want)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Fatalf("ids = %v, want %v", ids, want)
		}
	}
}
