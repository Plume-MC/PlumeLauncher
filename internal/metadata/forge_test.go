package metadata

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func buildForgeInstaller(t *testing.T, versionJSON, profileJSON string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, body := range map[string]string{"version.json": versionJSON, "install_profile.json": profileJSON} {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(body))
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestResolveForgeParsesInstallerAndProfile(t *testing.T) {
	dir := t.TempDir()
	cache := filepath.Join(dir, "versions")
	if err := os.MkdirAll(cache, 0o755); err != nil {
		t.Fatal(err)
	}
	base := map[string]any{"id": "1.20.1", "type": "release", "mainClass": "net.minecraft.client.main.Main", "assetIndex": map[string]string{"id": "5", "url": "https://example.invalid/a.json"}}
	baseRaw, _ := json.Marshal(base)
	if err := os.WriteFile(filepath.Join(cache, "1.20.1.json"), baseRaw, 0o644); err != nil {
		t.Fatal(err)
	}
	versionJSON := `{"id":"1.20.1-forge-47.3.0","inheritsFrom":"1.20.1","mainClass":"cpw.mods.bootstraplauncher.BootstrapLauncher","libraries":[{"name":"net.minecraftforge:forge:1.20.1-47.3.0","url":"https://maven.minecraftforge.net/"}],"arguments":{"game":[],"jvm":["-p","${library_directory}/x"]}}`
	profileJSON := `{"spec":1,"profile":"forge","version":"1.20.1-forge-47.3.0","minecraft":"1.20.1","libraries":[{"name":"net.minecraftforge:installertools:1.3.0","url":"https://maven.minecraftforge.net/"}],"processors":[{"sides":["client"],"jar":"net.minecraftforge:installertools:1.3.0","classpath":["net.minecraftforge:installertools:1.3.0"],"args":["--task","MCP_DATA"],"outputs":{}}]}`
	installer := buildForgeInstaller(t, versionJSON, profileJSON)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/installer.jar":
			w.Write(installer)
		case r.URL.Path == "/installer.jar.sha1":
			// sha1 of installer computed below is served via header set before handler
			w.Write([]byte(installerSHA1(t, installer)))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := NewClient(dir)
	client.httpClient = srv.Client()
	// Point installer URL to stub via cache seeding: write installer and skip download.
	installerPath := client.InstallerCachePath("forge", "1.20.1", "47.3.0")
	if err := os.MkdirAll(filepath.Dir(installerPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(installerPath, installer, 0o644); err != nil {
		t.Fatal(err)
	}
	detail, err := client.resolveInstallerLoader(context.Background(), "forge", "1.20.1", "47.3.0", "https://maven.minecraftforge.net/net/minecraftforge/forge/1.20.1-47.3.0/forge-1.20.1-47.3.0-installer.jar", "https://maven.minecraftforge.net/")
	if err != nil {
		t.Fatalf("resolveInstallerLoader: %v", err)
	}
	if detail.ID != "1.20.1-forge-47.3.0" || detail.Jar != "1.20.1" || detail.MainClass != "cpw.mods.bootstraplauncher.BootstrapLauncher" {
		t.Fatalf("detail = %+v", detail)
	}
	if len(detail.ProcessorLibraries) != 1 || detail.ProcessorLibraries[0].Name != "net.minecraftforge:installertools:1.3.0" {
		t.Fatalf("processor libraries = %+v", detail.ProcessorLibraries)
	}
	plan := ResolvePlan(*detail, CurrentSystem())
	foundProcessor := false
	for _, a := range plan.Artifacts {
		if a.URL != "" && len(a.Path) > 0 && (a.Path == "libraries/net/minecraftforge/installertools/1.3.0/installertools-1.3.0.jar") {
			foundProcessor = true
		}
	}
	if !foundProcessor {
		t.Fatalf("processor library missing from plan: %+v", plan.Artifacts)
	}
}

func installerSHA1(t *testing.T, data []byte) string {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "i-*")
	if err != nil {
		t.Fatal(err)
	}
	name := f.Name()
	_, _ = f.Write(data)
	f.Close()
	sum, err := fileSHA1ForTest(name)
	if err != nil {
		t.Fatal(err)
	}
	return sum
}

func fileSHA1ForTest(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha1.Sum(data)
	return hex.EncodeToString(sum[:]), nil
}
