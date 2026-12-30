package metadata

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveLegacyFabricUsesOfficialMetadata(t *testing.T) {
	dir := t.TempDir()
	cache := filepath.Join(dir, "versions")
	if err := os.MkdirAll(cache, 0o755); err != nil {
		t.Fatal(err)
	}
	versions := []byte(`[{"loader":{"version":"0.16.9","maven":"net.fabricmc:fabric-loader:0.16.9","stable":true},"intermediary":{"version":"1.8.9","maven":"net.fabricmc:intermediary:1.8.9","stable":true},"launcherMeta":{"mainClass":{"client":"net.fabricmc.loader.impl.launch.knot.KnotClient"},"libraries":{"common":[{"name":"org.ow2.asm:asm:9.10.1","url":"https://maven.legacyfabric.net/"}]}},"hashed":{"version":"1.8.9","maven":"net.fabricmc:intermediary:1.8.9:v2"}}]`)
	if err := os.WriteFile(filepath.Join(cache, "legacyfabric-1.8.9.json"), versions, 0o644); err != nil {
		t.Fatal(err)
	}
	client := NewClient(dir)
	got, err := client.LoaderVersions(t.Context(), "legacyfabric", "1.8.9")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != "0.16.9" {
		t.Fatalf("versions = %v", got)
	}
	games := []byte(`[{"version":"1.8.9","stable":true}]`)
	if err := os.WriteFile(filepath.Join(cache, "legacyfabric-game-versions.json"), games, 0o644); err != nil {
		t.Fatal(err)
	}
	supported, err := client.SupportedLoaderVersions(t.Context(), "legacyfabric")
	if err != nil {
		t.Fatal(err)
	}
	if len(supported) != 1 || supported[0] != "1.8.9" {
		t.Fatalf("game versions = %v", supported)
	}
}
