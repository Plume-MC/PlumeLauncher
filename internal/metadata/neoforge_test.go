package metadata

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNeoForgeMCVersionMapping(t *testing.T) {
	cases := map[string]string{
		"1.20.1-47.1.106": "1.20.1",
		"21.0.14":         "1.21",
		"21.1.90":         "1.21.1",
		"20.2.3-beta":     "1.20.2",
		"26.4.0.15-beta":  "26.4",
		"26.4.1.5-beta":   "26.4.1",
	}
	for raw, want := range cases {
		got, ok := NeoForgeMCVersion(raw)
		if !ok || got != want {
			t.Errorf("NeoForgeMCVersion(%q) = %q, %v; want %q", raw, got, ok, want)
		}
	}
	for _, bad := range []string{"", "garbage", "1.2"} {
		if _, ok := NeoForgeMCVersion(bad); ok {
			t.Errorf("NeoForgeMCVersion(%q) accepted invalid input", bad)
		}
	}
}

func TestNeoForgeVersionsUseOwnMetadata(t *testing.T) {
	dir := t.TempDir()
	cache := filepath.Join(dir, "versions")
	if err := os.MkdirAll(cache, 0o755); err != nil {
		t.Fatal(err)
	}
	modern := `{"versions":["21.1.90","21.1.89-beta","20.2.3-beta","26.4.1.5-beta"]}`
	legacy := `{"versions":["1.20.1-47.1.106"]}`
	if err := os.WriteFile(filepath.Join(cache, "neoforge-versions.json"), []byte(modern), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cache, "neoforge-legacy-versions.json"), []byte(legacy), 0o644); err != nil {
		t.Fatal(err)
	}
	client := NewClient(dir)
	games, err := client.NeoForgeGameVersions(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	wantGames := []string{"26.4.1", "1.21.1", "1.20.2", "1.20.1"}
	if len(games) != len(wantGames) {
		t.Fatalf("games = %v, want %v", games, wantGames)
	}
	for i := range wantGames {
		if games[i] != wantGames[i] {
			t.Fatalf("games = %v, want %v", games, wantGames)
		}
	}
	loaders, err := client.NeoForgeLoaderVersions(t.Context(), "1.20.1")
	if err != nil || len(loaders) != 1 || loaders[0] != "1.20.1-47.1.106" {
		t.Fatalf("legacy loaders = %v, %v", loaders, err)
	}
	if _, err := client.NeoForgeLoaderVersions(t.Context(), "1.7.10"); err == nil {
		t.Fatal("unsupported game version must fail")
	}
}
