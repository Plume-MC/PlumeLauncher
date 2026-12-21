package appmodel

import (
	"testing"

	"plumelauncher/internal/instances"
	"plumelauncher/internal/services"
)

// fakeActionHome records calls and returns a scripted error via a
// wrapper is not possible (HomeService is concrete); tests cover the
// guard and the no-service path, while the real service is covered by
// internal/services tests.
func TestRunActionGuards(t *testing.T) {
	a := NewApp()
	// No Home service wired: RunAction must be a no-op, not a panic.
	a.RunAction("x", ActionPlay, nil, nil)

	inst, err := instances.NewManager(t.TempDir(), instances.DefaultLauncherDefaults()).Create("X", "1.21", instances.LoaderVanilla)
	if err != nil {
		t.Fatal(err)
	}
	_ = inst
	_ = services.Event{}
}

func TestRunActionIgnoresWhileBusy(t *testing.T) {
	a := NewApp()
	a.Home = &services.HomeService{}
	a.SetActivity(func(v *Activity) { v.BusyID = "other" })
	called := false
	a.RunAction("id", ActionPlay, func(f func()) { called = true }, nil)
	if called {
		t.Fatal("busy guard must skip the action")
	}
}
