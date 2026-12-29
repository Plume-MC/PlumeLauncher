package content

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

func TestImportLocalMRPackCreatesInstance(t *testing.T) {
	mgr, _, _ := fixtureManager(t)
	var packBytes []byte
	client, _ := newStubModrinthClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/packfiles/a.jar":
			w.Write([]byte("a-bytes"))
		default:
			http.NotFound(w, r)
		}
	})
	u, _ := url.Parse(client.baseURL)
	packBytes = buildPackZip(t, u.Host, "fabric-loader")
	packPath := filepath.Join(t.TempDir(), "local.mrpack")
	if err := os.WriteFile(packPath, packBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	mgr.ModrinthClient = client
	mgr.ValidateURL = func(string) error { return nil }

	before, _ := mgr.Instances.List()
	res, err := mgr.ImportMRPack(context.Background(), packPath, "Local Pack", nil)
	if err != nil {
		t.Fatalf("ImportMRPack: %v", err)
	}
	after, _ := mgr.Instances.List()
	if len(after) != len(before)+1 || res.InstanceName != "Local Pack" {
		t.Fatalf("before=%d after=%d result=%+v", len(before), len(after), res)
	}
	inst, err := mgr.Instances.Get(res.InstanceID)
	if err != nil {
		t.Fatal(err)
	}
	if inst.MCVersion != "1.21.4" || inst.Loader != "fabric" {
		t.Fatalf("instance = %+v", inst)
	}
	gameDir, _ := mgr.GameDir(res.InstanceID)
	if data, err := os.ReadFile(filepath.Join(gameDir, "mods", "a.jar")); err != nil || string(data) != "a-bytes" {
		t.Fatalf("mods/a.jar = %q, %v", data, err)
	}
	if cfg, err := os.ReadFile(filepath.Join(gameDir, "config", "x.toml")); err != nil || string(cfg) != "override-config" {
		t.Fatalf("override = %q, %v", cfg, err)
	}
}

func TestImportLocalMRPackRejectsUnsupportedLoaderAndTraversal(t *testing.T) {
	mgr, _, _ := fixtureManager(t)
	before, _ := mgr.Instances.List()
	forge := filepath.Join(t.TempDir(), "forge.mrpack")
	writeZipFixture(t, forge, map[string]string{"modrinth.index.json": `{"formatVersion":1,"game":"minecraft","name":"Forge Pack","dependencies":{"minecraft":"1.21.4","forge":"52.0.1"},"files":[]}`})
	if _, err := mgr.ImportMRPack(context.Background(), forge, "", nil); !errors.Is(err, ErrUnsupportedLoader) || !errors.Is(err, ErrValidation) {
		t.Fatalf("forge err = %v, want unsupported loader validation", err)
	}

	traversal := filepath.Join(t.TempDir(), "traversal.mrpack")
	writeRawZip(t, traversal, []zipEntrySpec{
		{name: "modrinth.index.json", body: `{"formatVersion":1,"game":"minecraft","name":"Bad Pack","dependencies":{"minecraft":"1.21.4","fabric-loader":"0.15.11"},"files":[]}`},
		{name: "overrides/../evil.txt", body: "bad"},
	})
	if _, err := mgr.ImportMRPack(context.Background(), traversal, "", nil); !errors.Is(err, ErrValidation) {
		t.Fatalf("traversal err = %v", err)
	}

	untrusted := filepath.Join(t.TempDir(), "untrusted.mrpack")
	writeZipFixture(t, untrusted, map[string]string{
		"modrinth.index.json": `{"formatVersion":1,"game":"minecraft","name":"Bad URL","dependencies":{"minecraft":"1.21.4","fabric-loader":"0.15.11"},"files":[{"path":"mods/a.jar","hashes":{"sha1":"x"},"downloads":["http://example.invalid/a.jar"],"fileSize":1}]}`,
	})
	if _, err := mgr.ImportMRPack(context.Background(), untrusted, "", nil); !errors.Is(err, ErrValidation) {
		t.Fatalf("untrusted url err = %v", err)
	}

	after, _ := mgr.Instances.List()
	if len(after) != len(before) {
		t.Fatalf("instances changed after rejected imports: %d -> %d", len(before), len(after))
	}
}

func TestImportLocalMRPackRejectsCancelledDownload(t *testing.T) {
	mgr, _, _ := fixtureManager(t)
	client, _ := newStubModrinthClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("a-bytes"))
	})
	u, _ := url.Parse(client.baseURL)
	packPath := filepath.Join(t.TempDir(), "cancel.mrpack")
	payload := buildPackZip(t, u.Host, "fabric-loader")
	if err := os.WriteFile(packPath, payload, 0o644); err != nil {
		t.Fatal(err)
	}
	mgr.ModrinthClient = client
	mgr.ValidateURL = func(string) error { return nil }
	before, _ := mgr.Instances.List()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := mgr.ImportMRPack(ctx, packPath, "", nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel err = %v", err)
	}
	after, _ := mgr.Instances.List()
	if len(after) != len(before) {
		t.Fatalf("instances changed after cancel")
	}
}

func TestImportLocalMRPackRejectsMissingAndDirectory(t *testing.T) {
	mgr, _, _ := fixtureManager(t)
	if _, err := mgr.ImportMRPack(context.Background(), filepath.Join(t.TempDir(), "nope.mrpack"), "", nil); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing err = %v, want ErrNotFound", err)
	}
	if _, err := mgr.ImportMRPack(context.Background(), t.TempDir(), "", nil); !errors.Is(err, ErrValidation) {
		t.Fatalf("dir err = %v, want ErrValidation", err)
	}
}
