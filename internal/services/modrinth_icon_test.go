package services

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"plumelauncher/internal/content"
	"plumelauncher/internal/instances"
)

func iconPNG(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 8, 8))); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestRefreshInstanceIconRedownloadsModrinthIcon(t *testing.T) {
	dataRoot := t.TempDir()
	mgr := instances.NewManager(dataRoot, instances.DefaultLauncherDefaults())
	inst, err := mgr.Create("Icon Pack", "1.21.4", instances.LoaderFabric)
	if err != nil {
		t.Fatal(err)
	}
	if err := mgr.SetIcon(inst.ID, iconPNG(t)); err != nil {
		t.Fatal(err)
	}
	if err := mgr.SetIconSource(inst.ID, content.ModrinthIconSource("icon-proj")); err != nil {
		t.Fatal(err)
	}
	newIcon := iconPNG(t)
	mux := http.NewServeMux()
	mux.HandleFunc("/project/icon-proj", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{
			"id": "icon-proj", "title": "Icon Pack", "icon_url": "http://" + r.Host + "/icon.png",
		})
	})
	mux.HandleFunc("/icon.png", func(w http.ResponseWriter, r *http.Request) { w.Write(newIcon) })
	server := httptest.NewServer(mux)
	defer server.Close()
	svc := NewContentService(dataRoot, mgr)
	svc.manager().ModrinthClient = content.NewModrinthClientWithBaseURL(server.URL)
	svc.manager().ValidateURL = func(string) error { return nil }
	if err := svc.RefreshInstanceIcon(context.Background(), inst.ID); err != nil {
		t.Fatalf("RefreshInstanceIcon: %v", err)
	}
	got, err := mgr.Get(inst.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.IconPath == "" {
		t.Fatal("icon path cleared")
	}
	dir, err := mgr.Dir(inst.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "icon.png")); err != nil {
		t.Fatalf("icon file missing: %v", err)
	}
}
