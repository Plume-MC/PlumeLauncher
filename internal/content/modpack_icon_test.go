package content

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

func pngIconBytes(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 8, 8))); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestPackIconFromZipPrefersIconPng(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pack.mrpack")
	writeRawZip(t, path, []zipEntrySpec{
		{name: "pack.png", body: "not-an-image"},
		{name: "icon.png", body: string(pngIconBytes(t))},
		{name: "overrides/config/x.toml", body: "x"},
	})
	data := (&Manager{}).ModpackIconBytes(path)
	if len(data) == 0 {
		t.Fatal("pack icon missing")
	}
	if _, _, err := image.DecodeConfig(bytes.NewReader(data)); err != nil {
		t.Fatalf("pack icon undecodable: %v", err)
	}
}

func TestInstallModpackStoresProjectIcon(t *testing.T) {
	mgr, _, _ := fixtureManager(t)
	icon := pngIconBytes(t)
	var packBytes []byte
	client, _ := newStubModrinthClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/version/packicon":
			packBytes = buildPackZip(t, r.Host, "fabric-loader")
			_, sha1pack := hashHexes(packBytes)
			fmt.Fprintf(w, "{\"id\":\"packicon\",\"project_id\":\"icon-proj\",\"version_number\":\"1.0\",\"game_versions\":[\"1.21.4\"],\"loaders\":[\"fabric\"],\"status\":\"listed\",\"files\":[{\"url\":\"http://%s/files/pack.mrpack\",\"filename\":\"pack.mrpack\",\"primary\":true,\"size\":%d,\"hashes\":{\"sha1\":\"%s\"}}],\"dependencies\":[]}", r.Host, len(packBytes), sha1pack)
		case "/project/icon-proj":
			fmt.Fprintf(w, "{\"id\":\"icon-proj\",\"title\":\"Icon Pack\",\"icon_url\":\"http://%s/icon.png\"}", r.Host)
		case "/icon.png":
			w.Write(icon)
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
	result, err := mgr.InstallModpack(context.Background(), "packicon", "", nil)
	if err != nil {
		t.Fatalf("InstallModpack: %v", err)
	}
	inst, err := mgr.Instances.Get(result.InstanceID)
	if err != nil {
		t.Fatal(err)
	}
	if inst.IconPath != "icon.png" || inst.IconSource != "modrinth:icon-proj" {
		t.Fatalf("instance icon = %+v", inst)
	}
	dir, err := mgr.Instances.Dir(result.InstanceID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "icon.png")); err != nil {
		t.Fatalf("icon file missing: %v", err)
	}
	if err := mgr.RefreshModrinthIcon(context.Background(), result.InstanceID); err != nil {
		t.Fatalf("RefreshModrinthIcon: %v", err)
	}
}
