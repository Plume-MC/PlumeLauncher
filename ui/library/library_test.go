package library

import (
	"testing"
	"time"

	"plumelauncher/internal/instances"
	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func fixtureApp() *appmodel.App {
	a := appmodel.NewApp()
	a.SetInstances([]instances.Instance{
		{ID: "a", Name: "Alpha", MCVersion: "1.20.1", Loader: instances.LoaderVanilla, State: instances.StateReady, CreatedAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)},
		{ID: "b", Name: "Beta", MCVersion: "1.21", Loader: instances.LoaderFabric, State: instances.StateNotInstalled, CreatedAt: time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)},
	})
	return a
}

func TestLibraryShowsCardsAndEmptyState(t *testing.T) {
	a := fixtureApp()
	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	for _, want := range []string{"Instance Library", "2 instances", "Alpha", "Beta", "1.20.1", "vanilla", "fabric", "Ready"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q, texts %q", want, tt.Texts())
		}
	}
	if tt.HasText("Not installed") {
		t.Errorf("not-installed card must hide the state chip like Wails")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}

	empty := appmodel.NewApp()
	t2 := ui.NewTester(func() { View(empty) }, 1600, 900)
	if !t2.HasText("No instances yet") || !t2.HasText("0 instances") {
		t.Errorf("empty state missing, texts %q", t2.Texts())
	}
	if u := t2.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestLibrarySearchAndFilterUpdateGrid(t *testing.T) {
	a := fixtureApp()
	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	if err := tt.Click("Search instances"); err != nil {
		t.Fatal(err)
	}
	tt.Type("bet")
	if tt.HasText("Alpha") {
		t.Errorf("search should hide Alpha, texts %q", tt.Texts())
	}
	if !tt.HasText("Beta") {
		t.Errorf("search should keep Beta, texts %q", tt.Texts())
	}
	if err := tt.Click("Filter by loader"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Vanilla"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("No matching instances.") {
		t.Errorf("empty filter message missing, texts %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
