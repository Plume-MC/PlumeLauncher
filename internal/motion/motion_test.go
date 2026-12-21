package motion

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadMissingIsFollowSystem(t *testing.T) {
	m, err := Load(t.TempDir())
	if err != nil || m != FollowSystem {
		t.Fatalf("missing: %q %v", m, err)
	}
}

func TestSaveLoadRoundTripBareForm(t *testing.T) {
	dir := t.TempDir()
	for _, mode := range []Mode{Reduced, Full, FollowSystem} {
		if err := Save(dir, mode); err != nil {
			t.Fatalf("save %q: %v", mode, err)
		}
		got, err := Load(dir)
		if err != nil || got != mode {
			t.Fatalf("roundtrip %q -> %q (%v)", mode, got, err)
		}
	}
	data, _ := os.ReadFile(filepath.Join(dir, "motion.json"))
	if string(data) != "null" {
		t.Fatalf("follow-system must write bare null like Rust, got %q", data)
	}
}

func TestLoadAcceptsObjectFormAndLegacyBool(t *testing.T) {
	dir := t.TempDir()
	cases := map[string]Mode{
		`{"mode":"reduced"}`:       Reduced,
		`{"mode":"full"}`:          Full,
		`{"mode":"follow-system"}`: FollowSystem,
		`true`:                     Reduced,
		`false`:                    Full,
		`null`:                     FollowSystem,
	}
	for raw, want := range cases {
		if err := os.WriteFile(filepath.Join(dir, "motion.json"), []byte(raw), 0o644); err != nil {
			t.Fatal(err)
		}
		got, err := Load(dir)
		if err != nil || got != want {
			t.Fatalf("%s -> %q (%v), want %q", raw, got, err, want)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "motion.json"), []byte("not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(dir); err == nil {
		t.Fatal("malformed motion.json must error")
	}
}
