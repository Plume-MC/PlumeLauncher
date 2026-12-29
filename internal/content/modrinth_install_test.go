package content

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

// installStub serves two versions of one project plus their files.
func installStub(t *testing.T, mgr *Manager) {
	t.Helper()
	client, _ := newStubModrinthClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/version/v1":
			w.Write([]byte(makeVersionJSON(r.Host, "v1", "a.jar", "v1-bytes")))
		case r.URL.Path == "/version/v2":
			w.Write([]byte(makeVersionJSON(r.Host, "v2", "b.jar", "v2-bytes-longer")))
		case r.URL.Path == "/files/a.jar":
			w.Write([]byte("v1-bytes"))
		case r.URL.Path == "/project/proj-x/version":
			w.Write([]byte(`[` + makeVersionJSON(r.Host, "v2", "b.jar", "v2-bytes-longer") + "," + makeVersionJSON(r.Host, "v1", "a.jar", "v1-bytes") + `]`))
		case r.URL.Path == "/files/b.jar":
			w.Write([]byte("v2-bytes-longer"))
		default:
			http.NotFound(w, r)
		}
	})
	mgr.modrinthClient = client
	mgr.validateURL = func(string) error { return nil }
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	digits := ""
	for n > 0 {
		digits = string(rune('0'+n%10)) + digits
		n /= 10
	}
	return digits
}

func makeVersionJSON(host, versionID, fileName, body string) string {
	sha512want, sha1want := hashHexes([]byte(body))
	return `{"id":"` + versionID + `","project_id":"proj-x","version_number":"1.0","game_versions":["1.21.4"],"loaders":["fabric"],"status":"listed","files":[` +
		`{"url":"http://` + host + `/files/` + fileName + `","filename":"` + fileName + `","primary":true,"size":` + itoa(len(body)) +
		`,"hashes":{"sha1":"` + sha1want + `","sha512":"` + sha512want + `"}}]}`
}

func TestInstallModrinthVersionAndUpdate(t *testing.T) {
	mgr, id, gameDir := fixtureManager(t)
	installStub(t, mgr)

	record, err := mgr.InstallModrinthVersion(context.Background(), id, InstallRequest{Kind: "mod", VersionID: "v1"}, nil)
	if err != nil {
		t.Fatalf("install v1: %v", err)
	}
	if record.FileName != "a.jar" || record.ProjectID != "proj-x" {
		t.Fatalf("record = %+v", record)
	}
	if _, err := os.Stat(filepath.Join(gameDir, "mods", "a.jar")); err != nil {
		t.Fatalf("a.jar missing: %v", err)
	}

	// Update to v2 (different file name): old file replaced.
	if _, err := mgr.InstallModrinthVersion(context.Background(), id, InstallRequest{Kind: "mod", VersionID: "v2"}, nil); err != nil {
		t.Fatalf("install v2: %v", err)
	}
	if _, err := os.Stat(filepath.Join(gameDir, "mods", "a.jar")); !os.IsNotExist(err) {
		t.Fatalf("a.jar should be replaced, stat err = %v", err)
	}
	data, err := os.ReadFile(filepath.Join(gameDir, "mods", "b.jar"))
	if err != nil || string(data) != "v2-bytes-longer" {
		t.Fatalf("b.jar = %q, %v", data, err)
	}
	records, err := mgr.InstalledRecords(id)
	if err != nil || len(records) != 1 || records[0].VersionID != "v2" {
		t.Fatalf("records = %+v, %v", records, err)
	}
}

func TestInstallModrinthConflictWithForeignFile(t *testing.T) {
	mgr, id, gameDir := fixtureManager(t)
	installStub(t, mgr)
	writeFileFixture(t, filepath.Join(gameDir, "mods", "a.jar"), "mine")

	_, err := mgr.InstallModrinthVersion(context.Background(), id, InstallRequest{Kind: "mod", VersionID: "v1"}, nil)
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("err = %v, want ErrConflict", err)
	}
	data, _ := os.ReadFile(filepath.Join(gameDir, "mods", "a.jar"))
	if string(data) != "mine" {
		t.Fatalf("foreign file overwritten: %q", data)
	}
}

func TestInstallDatapackRequiresWorld(t *testing.T) {
	mgr, id, gameDir := fixtureManager(t)
	installStub(t, mgr)

	if _, err := mgr.InstallModrinthVersion(context.Background(), id, InstallRequest{Kind: "datapack", VersionID: "v1"}, nil); !errors.Is(err, ErrValidation) {
		t.Fatalf("no-world err = %v, want ErrValidation", err)
	}
	if _, err := mgr.InstallModrinthVersion(context.Background(), id, InstallRequest{Kind: "datapack", VersionID: "v1", World: "MyWorld"}, nil); err != nil {
		t.Fatalf("install datapack: %v", err)
	}
	if _, err := os.Stat(filepath.Join(gameDir, "saves", "MyWorld", "datapacks", "a.jar")); err != nil {
		t.Fatalf("datapack file missing: %v", err)
	}
}

func TestUpdateInstalledModrinthToLatest(t *testing.T) {
	mgr, id, gameDir := fixtureManager(t)
	installStub(t, mgr)

	if _, err := mgr.InstallModrinthVersion(context.Background(), id, InstallRequest{Kind: "mod", VersionID: "v1"}, nil); err != nil {
		t.Fatalf("install v1: %v", err)
	}

	record, updated, err := mgr.UpdateInstalledModrinth(context.Background(), id, "proj-x", nil)
	if err != nil {
		t.Fatalf("UpdateInstalledModrinth: %v", err)
	}
	if !updated || record.VersionID != "v2" {
		t.Fatalf("record = %+v updated=%v, want v2 updated", record, updated)
	}
	if _, err := os.Stat(filepath.Join(gameDir, "mods", "a.jar")); !os.IsNotExist(err) {
		t.Fatalf("old a.jar should be gone, stat err = %v", err)
	}
	if _, err := os.Stat(filepath.Join(gameDir, "mods", "b.jar")); err != nil {
		t.Fatalf("b.jar missing: %v", err)
	}

	// Second run: already latest.
	_, updated, err = mgr.UpdateInstalledModrinth(context.Background(), id, "proj-x", nil)
	if err != nil || updated {
		t.Fatalf("second update = updated=%v err=%v, want no-op", updated, err)
	}
}
