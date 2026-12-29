package appmodel

import (
	"crypto/sha1"
	"crypto/sha512"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"plumelauncher/internal/content"
	"plumelauncher/internal/instances"
	"plumelauncher/internal/services"
)

func TestModrinthBrowserSearchSelectInstall(t *testing.T) {
	dataRoot := t.TempDir()
	mgr := instances.NewManager(dataRoot, instances.LauncherDefaults{})
	inst, err := mgr.Create("Browser Test", "1.21.4", instances.LoaderFabric)
	if err != nil {
		t.Fatal(err)
	}
	instDir, err := mgr.Dir(inst.ID)
	if err != nil {
		t.Fatal(err)
	}
	gameDir := filepath.Join(instDir, ".minecraft")

	payload := []byte("x-bytes")
	s1 := sha1.Sum(payload)
	s5 := sha512.Sum512(payload)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/search":
			w.Write([]byte(`{"hits":[{"project_id":"proj-x","slug":"x","title":"X Mod","project_type":"mod","downloads":10}],"total_hits":1}`))
		case "/version_files":
			w.Write([]byte(`{}`))
		case "/project/proj-x/version":
			w.Write([]byte(`[{"id":"v1","project_id":"proj-x","version_number":"1.0","game_versions":["1.21.4"],"loaders":["fabric"],"status":"listed","files":[]}]`))
		case "/version/v1":
			w.Write([]byte(`{"id":"v1","project_id":"proj-x","version_number":"1.0","game_versions":["1.21.4"],"loaders":["fabric"],"status":"listed","files":[{"url":"http://` + r.Host + `/files/x.jar","filename":"x.jar","primary":true,"size":7,"hashes":{"sha1":"` + hex.EncodeToString(s1[:]) + `","sha512":"` + hex.EncodeToString(s5[:]) + `"}}],"dependencies":[]}`))
		case "/files/x.jar":
			w.Write(payload)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	svc := services.NewContentService(dataRoot, mgr)
	svc.Content.ModrinthClient = content.NewModrinthClientWithBaseURL(srv.URL)
	svc.Content.ValidateURL = func(string) error { return nil }

	a := NewApp()
	a.ContentSvc = svc
	a.OpenDetail(*inst)
	a.OpenModrinthBrowser("mod")

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		st := a.Modrinth.Peek()
		if len(st.Results) == 1 && st.SelectedVersionID == "v1" {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	st := a.Modrinth.Peek()
	if len(st.Results) != 1 || st.SelectedVersionID != "v1" {
		t.Fatalf("browser state = %+v", st)
	}

	a.InstallSelectedModrinth()
	for time.Now().Before(deadline) {
		if _, err := os.Stat(filepath.Join(gameDir, "mods", "x.jar")); err == nil && !a.Modrinth.Peek().Installing {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("install did not complete: state=%+v", a.Modrinth.Peek())
}
