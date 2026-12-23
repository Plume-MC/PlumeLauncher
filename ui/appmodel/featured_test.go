package appmodel

import (
	"testing"
	"time"

	"plumelauncher/internal/instances"
)

func TestFeaturedAutoSpotlightAndShelf(t *testing.T) {
	last := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	a := NewApp()
	a.SetInstances([]instances.Instance{
		{ID: "ready", Name: "Ready", Loader: instances.LoaderVanilla, State: instances.StateReady, CreatedAt: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)},
		{ID: "played", Name: "Played", Loader: instances.LoaderFabric, State: instances.StateStopped, LastPlayedAt: &last, CreatedAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)},
		{ID: "fresh", Name: "Fresh", Loader: instances.LoaderQuilt, State: instances.StateNotInstalled, CreatedAt: time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC)},
	})
	// Played band (2, has last played) beats Ready band (1).
	if got, ok := a.Featured(); !ok || got.ID != "played" {
		t.Fatalf("auto featured = %v,%v want played", got.ID, ok)
	}
	shelf := a.Shelf.Get()
	if len(shelf) != 2 {
		t.Fatalf("shelf len = %d, want 2 (%v)", len(shelf), shelf)
	}
	for _, inst := range shelf {
		if inst.ID == "played" {
			t.Fatal("featured instance must leave the shelf")
		}
	}
	// Rail pick wins when visible.
	a.Selected.Set("fresh")
	if got, ok := a.Featured(); !ok || got.ID != "fresh" {
		t.Fatalf("rail pick featured = %v,%v want fresh", got.ID, ok)
	}
	// Pick filtered out falls back to the auto spotlight.
	a.Query.Set("played")
	if got, ok := a.Featured(); !ok || got.ID != "played" {
		t.Fatalf("filtered-out pick featured = %v,%v want played", got.ID, ok)
	}
	// Running outranks everything (pick cleared first).
	a.Selected.Set("")
	a.Query.Set("")
	a.Store.Update(func(m *Model) { m.States["ready"] = "running" })
	if got, ok := a.Featured(); !ok || got.ID != "ready" {
		t.Fatalf("running featured = %v,%v want ready", got.ID, ok)
	}
	// No instances: no featured, empty shelf.
	b := NewApp()
	if _, ok := b.Featured(); ok {
		t.Fatal("empty app must have no featured instance")
	}
	if len(b.Shelf.Get()) != 0 {
		t.Fatal("empty app shelf must be empty")
	}
}
