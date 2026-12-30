package content

import (
	"archive/zip"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

func TestExportMRPackIncludesOverridesAndTrackedFiles(t *testing.T) {
	root, id, gameDir := newContentFixture(t)
	manager := newFixtureManagerForRoot(t, root)
	if err := manager.Instances.UpdateLoaderVersion(id, "0.20.1"); err != nil {
		t.Fatal(err)
	}
	writeFileFixture(t, filepath.Join(gameDir, "config", "x.toml"), "cfg=1")
	tracked := "tracked-mod-bytes"
	writeFileFixture(t, filepath.Join(gameDir, "mods", "tracked.jar"), tracked)
	sha512sum, sha1sum := hashHexes([]byte(tracked))
	client, _ := newStubModrinthClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/version/v-tracked":
			w.Write([]byte(`{"id":"t1","project_id":"p-tracked","version_number":"1.0","game_versions":["1.21.4"],"loaders":["fabric"],"status":"listed","files":[{"url":"http://` + r.Host + `/files/tracked.jar","filename":"tracked.jar","primary":true,"size":18,"hashes":{"sha1":"` + sha1sum + `","sha512":"` + sha512sum + `"}}],"dependencies":[]}`))
		case "/files/tracked.jar":
			w.Write([]byte(tracked))
		default:
			http.NotFound(w, r)
		}
	})
	manager.ModrinthClient = client
	manager.ValidateURL = func(string) error { return nil }
	if err := manager.recordInstalled(gameDir, InstalledRecord{FileName: "tracked.jar", Kind: "mod", ProjectID: "p-tracked", VersionID: "v-tracked", SHA1: sha1sum, Source: "modrinth"}); err != nil {
		t.Fatal(err)
	}

	dest := filepath.Join(t.TempDir(), "out.mrpack")
	res, err := manager.ExportInstance(context.Background(), id, ExportOptions{Format: ExportFormatMRPack, DestinationPath: dest}, nil)
	if err != nil {
		t.Fatalf("ExportInstance: %v", err)
	}
	if res.FileCount == 0 {
		t.Fatal("expected exported files")
	}
	zr, err := zip.OpenReader(dest)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	entries := map[string]bool{}
	var manifest ModpackIndex
	for _, f := range zr.File {
		entries[f.Name] = true
		if f.Name == "modrinth.index.json" {
			rc, _ := f.Open()
			if err := json.NewDecoder(rc).Decode(&manifest); err != nil {
				t.Fatal(err)
			}
			rc.Close()
		}
	}
	if !entries["overrides/mods/example.jar"] || !entries["overrides/config/x.toml"] {
		t.Fatalf("missing overrides: %v", entries)
	}
	if entries["overrides/mods/tracked.jar"] {
		t.Fatal("tracked file must be a files[] entry, not an override")
	}
	if entries["overrides/saves/MyWorld/level.dat"] || entries["overrides/screenshots/shot.png"] {
		t.Fatal("worlds/screenshots must be excluded")
	}
	if manifest.Dependencies["minecraft"] != "1.21.4" || manifest.Dependencies["fabric-loader"] != "0.20.1" {
		t.Fatalf("dependencies = %v", manifest.Dependencies)
	}
	if len(manifest.Files) != 1 || manifest.Files[0].Path != "mods/tracked.jar" || len(manifest.Files[0].Downloads) == 0 || manifest.Files[0].Downloads[0] == "" {
		t.Fatalf("files = %+v", manifest.Files)
	}

	// Round-trip: import the exported pack back with the same stub client.
	manager.ModrinthClient = client
	imported, err := manager.ImportMRPack(context.Background(), dest, "Reimported", nil)
	if err != nil {
		t.Fatalf("ImportMRPack: %v", err)
	}
	newGame, _ := manager.GameDir(imported.InstanceID)
	if data, err := os.ReadFile(filepath.Join(newGame, "mods", "tracked.jar")); err != nil || string(data) != tracked {
		t.Fatalf("tracked.jar = %q, %v", data, err)
	}
	if cfg, err := os.ReadFile(filepath.Join(newGame, "config", "x.toml")); err != nil || string(cfg) != "cfg=1" {
		t.Fatalf("config = %q, %v", cfg, err)
	}
	inst, _ := manager.Instances.Get(imported.InstanceID)
	if inst.LoaderVersion != "0.20.1" || inst.MCVersion != "1.21.4" {
		t.Fatalf("round-trip instance = %+v", inst)
	}
}

func TestExportMRPackRequiresLoaderVersion(t *testing.T) {
	root, id, _ := newContentFixture(t)
	manager := newFixtureManagerForRoot(t, root)
	if _, err := manager.ExportInstance(context.Background(), id, ExportOptions{Format: ExportFormatMRPack, DestinationPath: filepath.Join(t.TempDir(), "x.mrpack")}, nil); err == nil {
		t.Fatal("expected error for fabric instance without loader version")
	}
}
