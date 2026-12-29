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

func TestDownloadMismatchKeepsExistingFile(t *testing.T) {
	payload := []byte("new-bytes")
	_, sha1want := hashHexes([]byte("expected-other"))
	client, _ := newStubModrinthClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write(payload)
	})

	dest := filepath.Join(t.TempDir(), "keep.jar")
	if err := os.WriteFile(dest, []byte("old-bytes"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := client.DownloadToFile(context.Background(), client.baseURL+"/f.jar", dest, "", sha1want, int64(len(payload)), nil)
	if !errors.Is(err, ErrIntegrity) {
		t.Fatalf("err = %v, want ErrIntegrity", err)
	}
	data, err := os.ReadFile(dest)
	if err != nil || string(data) != "old-bytes" {
		t.Fatalf("existing file = %q, %v; want untouched", data, err)
	}
}

func TestInstallModpackRejectsTraversalOverride(t *testing.T) {
	mgr, _, gameDir := fixtureManager(t)
	before, _ := mgr.Instances.List()

	var packBytes []byte
	client, _ := newStubModrinthClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/version/packevil":
			var buf bytes.Buffer
			zw := zip.NewWriter(&buf)
			entries := map[string]string{
				"modrinth.index.json":    `{"formatVersion":1,"game":"minecraft","name":"Evil Pack","dependencies":{"minecraft":"1.21.4","fabric-loader":"0.16.9"},"files":[]}`,
				"overrides/../evil.toml": "evil",
			}
			for name, body := range entries {
				fw, err := zw.Create(name)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := fw.Write([]byte(body)); err != nil {
					t.Fatal(err)
				}
			}
			if err := zw.Close(); err != nil {
				t.Fatal(err)
			}
			packBytes = buf.Bytes()
			sha512want, sha1want := hashHexes(packBytes)
			w.Write([]byte(`{"id":"packevil","project_id":"pack-proj","version_number":"1.0","game_versions":["1.21.4"],"loaders":["fabric"],"status":"listed","files":[{"url":"http://` + r.Host + `/files/pack.mrpack","filename":"pack.mrpack","primary":true,"size":` + itoa(len(packBytes)) + `,"hashes":{"sha1":"` + sha1want + `","sha512":"` + sha512want + `"}}],"dependencies":[]}`))
		case "/files/pack.mrpack":
			w.Write(packBytes)
		default:
			http.NotFound(w, r)
		}
	})
	mgr.ModrinthClient = client
	mgr.ValidateURL = func(string) error { return nil }

	_, err := mgr.InstallModpack(context.Background(), "packevil", "", nil)
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("err = %v, want ErrValidation", err)
	}
	after, _ := mgr.Instances.List()
	if len(after) != len(before) {
		t.Fatalf("instances before=%d after=%d, want unchanged (rollback)", len(before), len(after))
	}
	if _, err := os.Stat(filepath.Join(gameDir, "evil.toml")); !os.IsNotExist(err) {
		t.Fatalf("traversal override escaped, stat err = %v", err)
	}
}

func TestDatapackSidecarPrunedOnRemove(t *testing.T) {
	mgr, id, gameDir := fixtureManager(t)
	if err := mgr.recordInstalled(gameDir, InstalledRecord{
		FileName: "data-pack.zip", Kind: "datapack", World: "MyWorld",
		ProjectID: "dp-proj", VersionID: "dp-ver", Source: "modrinth",
	}); err != nil {
		t.Fatal(err)
	}
	if err := mgr.RemoveDatapack(id, "MyWorld", "data-pack.zip"); err != nil {
		t.Fatalf("RemoveDatapack: %v", err)
	}
	records, err := mgr.InstalledRecords(id)
	if err != nil || len(records) != 0 {
		t.Fatalf("records = %+v, %v; want pruned", records, err)
	}
}
