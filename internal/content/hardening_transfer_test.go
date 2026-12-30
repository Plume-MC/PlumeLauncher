package content

import (
	"archive/zip"
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"plumelauncher/internal/instances"
)

func TestRoundTripAllFormatsPreserveInstanceMetadata(t *testing.T) {
	root, id, gameDir := newContentFixture(t)
	manager := newFixtureManagerForRoot(t, root)
	if err := manager.Instances.UpdateLoaderVersion(id, "0.20.1"); err != nil {
		t.Fatal(err)
	}
	settings := instances.Settings{
		MinRamMB: instances.IntPtr(1024), MaxRamMB: instances.IntPtr(4096),
		ResolutionW: instances.IntPtr(1280), ResolutionH: instances.IntPtr(720),
		WindowMode: instances.StringPtr("windowed"), JVMArgs: instances.StringPtr("-XX:+UseG1GC"),
	}
	if err := manager.Instances.UpdateSettings(id, settings); err != nil {
		t.Fatal(err)
	}
	writeFileFixture(t, filepath.Join(gameDir, "options.txt"), "fov:90")
	writeFileFixture(t, filepath.Join(gameDir, "config", "x.toml"), "cfg=1")
	writeFileFixture(t, filepath.Join(gameDir, "saves", "MyWorld", "level.dat"), "level")

	cases := []struct {
		format       string
		file         string
		includeWorld bool
		settingsOK   bool
		loaderVer    string
	}{
		{ExportFormatPlume, "rt.plume.zip", true, true, "0.20.1"},
		{ExportFormatPrism, "rt-prism.zip", true, true, "0.20.1"},
	}
	for _, tc := range cases {
		dest := filepath.Join(t.TempDir(), tc.file)
		if _, err := manager.ExportInstance(context.Background(), id, ExportOptions{Format: tc.format, DestinationPath: dest, IncludeWorlds: tc.includeWorld}, nil); err != nil {
			t.Fatalf("%s export: %v", tc.format, err)
		}
		preview, err := manager.PreviewImport(context.Background(), dest)
		if err != nil || preview.Format != tc.format {
			t.Fatalf("%s preview = %+v, %v", tc.format, preview, err)
		}
		res, err := manager.ImportInstance(context.Background(), dest, ImportOptions{Name: "RT " + tc.format, IncludeWorlds: tc.includeWorld}, nil)
		if err != nil {
			t.Fatalf("%s import: %v", tc.format, err)
		}
		inst, err := manager.Instances.Get(res.InstanceID)
		if err != nil {
			t.Fatal(err)
		}
		if inst.MCVersion != "1.21.4" || inst.Loader != "fabric" || inst.LoaderVersion != tc.loaderVer {
			t.Errorf("%s metadata = %+v", tc.format, inst)
		}
		if tc.settingsOK {
			if inst.Settings.MaxRamMB == nil || *inst.Settings.MaxRamMB != 4096 || inst.Settings.ResolutionW == nil || *inst.Settings.ResolutionW != 1280 {
				t.Errorf("%s settings = %+v", tc.format, inst.Settings)
			}
			if inst.Settings.JavaPath != nil || inst.Settings.WrapperCommand != nil {
				t.Errorf("%s leaked non-portable settings: %+v", tc.format, inst.Settings)
			}
		}
		ng, _ := manager.GameDir(res.InstanceID)
		for _, rel := range []string{"mods/example.jar", "resourcepacks/test-pack.zip", "config/x.toml", "options.txt", "saves/MyWorld/level.dat"} {
			if _, err := os.Stat(filepath.Join(ng, filepath.FromSlash(rel))); err != nil {
				t.Errorf("%s missing %s: %v", tc.format, rel, err)
			}
		}
		if _, err := os.Stat(filepath.Join(ng, "screenshots")); !os.IsNotExist(err) {
			t.Errorf("%s exported screenshots", tc.format)
		}
	}
}

func TestImportPlumeCanSkipWorlds(t *testing.T) {
	root, id, _ := newContentFixture(t)
	manager := newFixtureManagerForRoot(t, root)
	archive := filepath.Join(t.TempDir(), "with-worlds.plume.zip")
	if _, err := manager.ExportInstance(context.Background(), id, ExportOptions{Format: ExportFormatPlume, DestinationPath: archive, IncludeWorlds: true}, nil); err != nil {
		t.Fatal(err)
	}
	res, err := manager.ImportInstance(context.Background(), archive, ImportOptions{Name: "No Worlds", IncludeWorlds: false}, nil)
	if err != nil {
		t.Fatal(err)
	}
	ng, _ := manager.GameDir(res.InstanceID)
	if _, err := os.Stat(filepath.Join(ng, "saves")); !os.IsNotExist(err) {
		t.Fatalf("saves should be skipped when includeWorlds=false: %v", err)
	}
	if _, err := os.Stat(filepath.Join(ng, "mods", "example.jar")); err != nil {
		t.Fatalf("mods missing: %v", err)
	}
}

func TestImportNameCollisionCreatesSeparateInstances(t *testing.T) {
	root, id, _ := newContentFixture(t)
	manager := newFixtureManagerForRoot(t, root)
	archive := filepath.Join(t.TempDir(), "dup.plume.zip")
	if _, err := manager.ExportInstance(context.Background(), id, ExportOptions{Format: ExportFormatPlume, DestinationPath: archive}, nil); err != nil {
		t.Fatal(err)
	}
	before, _ := manager.Instances.List()
	a, err := manager.ImportPlumeArchive(context.Background(), archive, "Same Name", nil)
	if err != nil {
		t.Fatal(err)
	}
	b, err := manager.ImportPlumeArchive(context.Background(), archive, "Same Name", nil)
	if err != nil {
		t.Fatal(err)
	}
	after, _ := manager.Instances.List()
	if len(after) != len(before)+2 || a.InstanceID == b.InstanceID {
		t.Fatalf("expected two distinct instances, got %+v %+v", a, b)
	}
	da, _ := manager.Instances.Dir(a.InstanceID)
	db, _ := manager.Instances.Dir(b.InstanceID)
	if da == db {
		t.Fatalf("instances share directory %q", da)
	}
}

func TestArchiveSafetyMatrixAcrossFormats(t *testing.T) {
	root, _, _ := newContentFixture(t)
	manager := newFixtureManagerForRoot(t, root)
	before, _ := manager.Instances.List()
	symlinkZip := filepath.Join(t.TempDir(), "symlink.zip")
	writeRawZip(t, symlinkZip, []zipEntrySpec{
		{name: "instance.cfg", body: prismInstanceCfg},
		{name: "mmc-pack.json", body: prismMMCPack},
		{name: ".minecraft/mods/link.jar", body: "/etc/passwd", symlink: true},
	})
	if _, err := manager.ImportPrism(context.Background(), symlinkZip, "", false, nil); !errors.Is(err, ErrValidation) {
		t.Fatalf("symlink prism err = %v", err)
	}
	dupZip := filepath.Join(t.TempDir(), "dup.zip")
	writeRawZip(t, dupZip, []zipEntrySpec{
		{name: "modrinth.index.json", body: `{"formatVersion":1,"game":"minecraft","name":"Dup","dependencies":{"minecraft":"1.21.4"},"files":[]}`},
		{name: "overrides/a.txt", body: "one"},
		{name: "overrides/a.txt", body: "two"},
	})
	if _, err := manager.ImportMRPack(context.Background(), dupZip, "", nil); !errors.Is(err, ErrValidation) {
		t.Fatalf("duplicate mrpack err = %v", err)
	}
	absZip := filepath.Join(t.TempDir(), "abs.zip")
	writeRawZip(t, absZip, []zipEntrySpec{
		{name: "/absolute.txt", body: "bad"},
	})
	if _, err := manager.PreviewImport(context.Background(), absZip); !errors.Is(err, ErrValidation) {
		t.Fatalf("absolute path err = %v", err)
	}
	truncated := filepath.Join(t.TempDir(), "truncated.zip")
	if err := os.WriteFile(truncated, []byte("PK\x03\x04broken"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := manager.PreviewImport(context.Background(), truncated); !errors.Is(err, ErrValidation) {
		t.Fatalf("truncated err = %v", err)
	}
	after, _ := manager.Instances.List()
	if len(after) != len(before) {
		t.Fatalf("failed imports changed instances: %d -> %d", len(before), len(after))
	}
	if entries, _ := os.ReadDir(filepath.Join(root, "cache", "import-staging")); len(entries) != 0 {
		t.Fatalf("staging left behind: %v", entries)
	}
}

func TestExportFailureKeepsExistingDestination(t *testing.T) {
	root, id, _ := newContentFixture(t)
	manager := newFixtureManagerForRoot(t, root)
	dest := filepath.Join(t.TempDir(), "existing.zip")
	if err := os.WriteFile(dest, []byte("old-content"), 0o644); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := manager.ExportInstance(ctx, id, ExportOptions{Format: ExportFormatPlume, DestinationPath: dest}, nil); err == nil {
		t.Fatal("cancelled export should fail")
	}
	data, err := os.ReadFile(dest)
	if err != nil || string(data) != "old-content" {
		t.Fatalf("destination modified by failed export: %q, %v", data, err)
	}
}

func TestMRPackExportFallsBackToOverridesWhenURLUntrusted(t *testing.T) {
	root, id, gameDir := newContentFixture(t)
	manager := newFixtureManagerForRoot(t, root)
	if err := manager.Instances.UpdateLoaderVersion(id, "0.20.1"); err != nil {
		t.Fatal(err)
	}
	body := "tracked"
	_, sha1sum := hashHexes([]byte(body))
	writeFileFixture(t, filepath.Join(gameDir, "mods", "remote.jar"), body)
	client, _ := newStubModrinthClient(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/version/") {
			w.Write([]byte(`{"id":"t1","project_id":"p","version_number":"1","game_versions":["1.21.4"],"loaders":["fabric"],"status":"listed","files":[{"url":"https://evil.example/file.jar","filename":"remote.jar","primary":true,"size":7,"hashes":{"sha1":"` + sha1sum + `"}}]}`))
			return
		}
		http.NotFound(w, r)
	})
	manager.ModrinthClient = client
	if err := manager.recordInstalled(gameDir, InstalledRecord{FileName: "remote.jar", Kind: "mod", ProjectID: "p", VersionID: "v1", SHA1: sha1sum, Source: "modrinth"}); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(t.TempDir(), "fallback.mrpack")
	if _, err := manager.ExportInstance(context.Background(), id, ExportOptions{Format: ExportFormatMRPack, DestinationPath: dest}, nil); err != nil {
		t.Fatal(err)
	}
	zr, err := zip.OpenReader(dest)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	found := false
	for _, f := range zr.File {
		if f.Name == "overrides/mods/remote.jar" {
			found = true
		}
	}
	if !found {
		t.Fatal("untrusted URL should fall back to overrides")
	}
}
