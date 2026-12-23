package library

import (
	"testing"

	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func TestCreateDialogBannerAndHint(t *testing.T) {
	a := appmodel.NewApp()
	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	tt.Click("New Instance")
	tt.Frame()
	// Banner title falls back to "New instance", meta shows loader,
	// footer explains why Create is disabled.
	for _, want := range []string{"New instance", "Vanilla", "Add a name to continue", "Isolated install under your game data root."} {
		if !tt.HasText(want) {
			t.Fatalf("missing %q, texts %q", want, tt.Texts())
		}
	}
	// Typed name drives the banner title live (via the name signal).
	a.Create.Update(func(c appmodel.CreateState) appmodel.CreateState {
		c.Name = "Survival"
		c.Version = "1.21"
		return c
	})
	tt.Frame()
	if !tt.HasText("Survival") {
		t.Fatalf("banner must show typed name, texts %q", tt.Texts())
	}
	if !tt.HasText("Ready to create") {
		t.Fatalf("hint must say ready, texts %q", tt.Texts())
	}
	// Switching loader reveals the loader-version hint path.
	a.SetCreateLoader("fabric")
	tt.Frame()
	if !tt.HasText("Fabric") {
		t.Fatalf("banner meta must show Fabric, texts %q", tt.Texts())
	}
	if !tt.HasText("Pick a Minecraft version") {
		t.Fatalf("hint after loader switch, texts %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
