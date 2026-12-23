package instances

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPlaytimeFieldsRoundTripAndOmit(t *testing.T) {
	m := NewManager(t.TempDir(), DefaultLauncherDefaults())
	inst, err := m.Create("Survival", "1.21", LoaderVanilla)
	if err != nil {
		t.Fatal(err)
	}
	// Fresh instance: annex fields must be absent from disk.
	dir, err := m.Dir(inst.ID)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "instance.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "lastPlayedAt") || strings.Contains(string(raw), "playtimeSeconds") {
		t.Fatalf("fresh instance must omit annex fields: %s", raw)
	}

	at := time.Date(2026, 12, 22, 10, 30, 0, 0, time.UTC)
	if err := m.MarkPlayed(inst.ID, at); err != nil {
		t.Fatal(err)
	}
	if err := m.AccumulatePlaytime(inst.ID, 3661); err != nil {
		t.Fatal(err)
	}
	if err := m.AccumulatePlaytime(inst.ID, 61); err != nil {
		t.Fatal(err)
	}
	if err := m.AccumulatePlaytime(inst.ID, 0); err != nil {
		t.Fatal(err)
	}
	if err := m.AccumulatePlaytime(inst.ID, -5); err != nil {
		t.Fatal(err)
	}
	got, err := m.Get(inst.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.LastPlayedAt == nil || !got.LastPlayedAt.Equal(at) {
		t.Fatalf("lastPlayedAt = %v, want %v", got.LastPlayedAt, at)
	}
	if got.PlaytimeSeconds != 3722 {
		t.Fatalf("playtimeSeconds = %d, want 3722", got.PlaytimeSeconds)
	}
	raw, _ = os.ReadFile(filepath.Join(dir, "instance.json"))
	if !strings.Contains(string(raw), "lastPlayedAt") || !strings.Contains(string(raw), "playtimeSeconds") {
		t.Fatalf("annex fields must persist: %s", raw)
	}
	// Legacy-shaped JSON (no annex fields) still loads with zero values.
	legacy := []byte(`{"schemaVersion":1,"id":"` + inst.ID + `","name":"Survival","mcVersion":"1.21","loader":"vanilla","state":"not-installed","settings":{},"createdAt":"2026-01-01T00:00:00Z","updatedAt":"2026-01-01T00:00:00Z"}`)
	if err := os.WriteFile(filepath.Join(dir, "instance.json"), legacy, 0o644); err != nil {
		t.Fatal(err)
	}
	old, err := m.Get(inst.ID)
	if err != nil {
		t.Fatal(err)
	}
	if old.LastPlayedAt != nil || old.PlaytimeSeconds != 0 {
		t.Fatalf("legacy file must read as never played: %+v", old)
	}
}
