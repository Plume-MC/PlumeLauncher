package library

import (
	"testing"
	"time"

	"plumelauncher/internal/instances"
	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func countText(tt *ui.Tester, want string) int {
	n := 0
	for _, s := range tt.Texts() {
		if s == want {
			n++
		}
	}
	return n
}

func TestFeaturedHeroExcludesFromGridAndFollowsPick(t *testing.T) {
	a := appmodel.NewApp()
	a.SetInstances([]instances.Instance{
		{ID: "a", Name: "Alpha", MCVersion: "1.20.1", Loader: instances.LoaderVanilla, State: instances.StateReady, CreatedAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)},
		{ID: "b", Name: "Beta", MCVersion: "1.21", Loader: instances.LoaderQuilt, State: instances.StateNotInstalled, CreatedAt: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)},
	})
	tt := ui.NewTester(func() { View(a) }, 1920, 1080)
	tt.Frame()
	// Alpha (band 1) is the auto spotlight: name renders once (hero
	// only, excluded from the shelf grid).
	if n := countText(tt, "Alpha"); n != 1 {
		t.Fatalf("Alpha name count = %d, want 1 (hero only), texts %q", n, tt.Texts())
	}
	if !tt.HasText("Ready") || !tt.HasText("Vanilla") {
		t.Fatalf("hero pills missing, texts %q", tt.Texts())
	}
	// Rail pick features Beta even though its band is lowest; its
	// state pill only exists in the hero.
	a.Selected.Set("b")
	tt.Frame()
	if !tt.HasText("Not installed") {
		t.Fatalf("picked Beta must move to the hero, texts %q", tt.Texts())
	}
	if n := countText(tt, "Beta"); n != 1 {
		t.Fatalf("Beta name count = %d, want 1 (hero only), texts %q", n, tt.Texts())
	}
	// Alpha falls back to a shelf card with its Install/Play action.
	if _, ok := tt.Find("Play Alpha"); !ok {
		t.Fatalf("Alpha shelf card action missing, texts %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
