package services

import (
	"testing"
	"time"

	"plumelauncher/internal/instances"
)

func TestLaunchPlaytimeMarkAndAccumulate(t *testing.T) {
	mgr := instances.NewManager(t.TempDir(), instances.DefaultLauncherDefaults())
	inst, err := mgr.Create("Survival", "1.21", instances.LoaderVanilla)
	if err != nil {
		t.Fatal(err)
	}
	svc := &LaunchService{Instances: mgr}
	start := time.Now().Add(-125 * time.Second).Truncate(time.Second)
	svc.markSessionStart(inst.ID, start)
	svc.accumulateSession(inst.ID, start)

	got, err := mgr.Get(inst.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.LastPlayedAt == nil || !got.LastPlayedAt.Equal(start) {
		t.Fatalf("lastPlayedAt = %v, want %v", got.LastPlayedAt, start)
	}
	if got.PlaytimeSeconds < 124 || got.PlaytimeSeconds > 127 {
		t.Fatalf("playtimeSeconds = %d, want ~125", got.PlaytimeSeconds)
	}
	// A session that never started must not accumulate.
	before := got.PlaytimeSeconds
	svc.accumulateSession(inst.ID, time.Time{})
	got, _ = mgr.Get(inst.ID)
	if got.PlaytimeSeconds != before {
		t.Fatalf("zero start must not accumulate: %d -> %d", before, got.PlaytimeSeconds)
	}
}
