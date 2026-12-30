package content

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

func buildPackZip(t *testing.T, host, loaderKey string) []byte {
	t.Helper()
	sha512want, sha1want := hashHexes([]byte("a-bytes"))
	deps := `{"minecraft":"1.21.4","` + loaderKey + `":"1.0"}`
	index := `{"formatVersion":1,"game":"minecraft","versionId":"1.0.0","name":"Demo Pack","dependencies":` + deps + `,"files":[` +
		`{"path":"mods/a.jar","hashes":{"sha1":"` + sha1want + `","sha512":"` + sha512want + `"},"downloads":["http://` + host + `/packfiles/a.jar"],"fileSize":7,"env":{"client":"required","server":"optional"}},` +
		`{"path":"mods/server.jar","hashes":{"sha1":"` + sha1want + `"},"downloads":["http://` + host + `/packfiles/a.jar"],"fileSize":7,"env":{"client":"unsupported","server":"required"}}]}`

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, body := range map[string]string{
		"modrinth.index.json":     index,
		"overrides/config/x.toml": "override-config",
	} {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestInstallModpackCreatesInstanceWithFilesAndOverrides(t *testing.T) {
	mgr, id, _ := fixtureManager(t)
	before, err := mgr.Instances.List()
	if err != nil {
		t.Fatal(err)
	}

	var packBytes []byte
	client, _ := newStubModrinthClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/version/packv1":
			packBytes = buildPackZip(t, r.Host, "fabric-loader")
			sha512want, sha1want := hashHexes(packBytes)
			w.Write([]byte(`{"id":"packv1","project_id":"pack-proj","version_number":"1.0","game_versions":["1.21.4"],"loaders":["fabric"],"status":"listed","files":[{"url":"http://` + r.Host + `/files/pack.mrpack","filename":"pack.mrpack","primary":true,"size":` + itoa(len(packBytes)) + `,"hashes":{"sha1":"` + sha1want + `","sha512":"` + sha512want + `"}}],"dependencies":[]}`))
		case "/files/pack.mrpack":
			w.Write(packBytes)
		case "/packfiles/a.jar":
			w.Write([]byte("a-bytes"))
		default:
			http.NotFound(w, r)
		}
	})
	mgr.ModrinthClient = client
	mgr.ValidateURL = func(string) error { return nil }

	result, err := mgr.InstallModpack(context.Background(), "packv1", "", nil)
	if err != nil {
		t.Fatalf("InstallModpack: %v", err)
	}
	if result.InstanceID == "" || result.InstanceID == id {
		t.Fatalf("result = %+v", result)
	}
	instDir, err := mgr.Instances.Dir(result.InstanceID)
	if err != nil {
		t.Fatal(err)
	}
	gameDir := filepath.Join(instDir, ".minecraft")
	data, err := os.ReadFile(filepath.Join(gameDir, "mods", "a.jar"))
	if err != nil || string(data) != "a-bytes" {
		t.Fatalf("mods/a.jar = %q, %v", data, err)
	}
	if _, err := os.Stat(filepath.Join(gameDir, "mods", "server.jar")); !os.IsNotExist(err) {
		t.Fatalf("server-only file must be skipped, stat err = %v", err)
	}
	cfg, err := os.ReadFile(filepath.Join(gameDir, "config", "x.toml"))
	if err != nil || string(cfg) != "override-config" {
		t.Fatalf("override = %q, %v", cfg, err)
	}
	after, err := mgr.Instances.List()
	if err != nil || len(after) != len(before)+1 {
		t.Fatalf("instances before=%d after=%d err=%v", len(before), len(after), err)
	}
}

func TestInstallModpackRejectsUnsupportedLoaderWithoutInstance(t *testing.T) {
	mgr, _, _ := fixtureManager(t)
	before, _ := mgr.Instances.List()

	var packBytes []byte
	client, _ := newStubModrinthClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/version/packforge":
			packBytes = buildPackZip(t, r.Host, "forge")
			sha512want, sha1want := hashHexes(packBytes)
			w.Write([]byte(`{"id":"packforge","project_id":"pack-proj","version_number":"1.0","game_versions":["1.21.4"],"loaders":["forge"],"status":"listed","files":[{"url":"http://` + r.Host + `/files/pack.mrpack","filename":"pack.mrpack","primary":true,"size":` + itoa(len(packBytes)) + `,"hashes":{"sha1":"` + sha1want + `","sha512":"` + sha512want + `"}}],"dependencies":[]}`))
		case "/files/pack.mrpack":
			w.Write(packBytes)
		case "/packfiles/a.jar":
			w.Write([]byte("a-bytes"))
		default:
			http.NotFound(w, r)
		}
	})
	mgr.ModrinthClient = client
	mgr.ValidateURL = func(string) error { return nil }

	_, err := mgr.InstallModpack(context.Background(), "packforge", "", nil)
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("err = %v, want ErrValidation (unsupported loader)", err)
	}
	after, _ := mgr.Instances.List()
	if len(after) != len(before) {
		t.Fatalf("instances before=%d after=%d, want unchanged", len(before), len(after))
	}
}
func TestInstallModpackUsesNameOverride(t *testing.T) {
	mgr, _, _ := fixtureManager(t)
	var packBytes []byte
	client, _ := newStubModrinthClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/version/packnamed":
			packBytes = buildPackZip(t, r.Host, "fabric-loader")
			sha512want, sha1want := hashHexes(packBytes)
			w.Write([]byte(`{"id":"packnamed","project_id":"pack-proj","version_number":"1.0","game_versions":["1.21.4"],"loaders":["fabric"],"status":"listed","files":[{"url":"http://` + r.Host + `/files/pack.mrpack","filename":"pack.mrpack","primary":true,"size":` + itoa(len(packBytes)) + `,"hashes":{"sha1":"` + sha1want + `","sha512":"` + sha512want + `"}}],"dependencies":[]}`))
		case "/files/pack.mrpack":
			w.Write(packBytes)
		case "/packfiles/a.jar":
			w.Write([]byte("a-bytes"))
		default:
			http.NotFound(w, r)
		}
	})
	mgr.ModrinthClient = client
	mgr.ValidateURL = func(string) error { return nil }

	result, err := mgr.InstallModpack(context.Background(), "packnamed", "Custom Name", nil)
	if err != nil {
		t.Fatalf("InstallModpack: %v", err)
	}
	if result.InstanceName != "Custom Name" {
		t.Fatalf("instance name = %q, want Custom Name", result.InstanceName)
	}
}
