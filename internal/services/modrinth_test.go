package services_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"plumelauncher/internal/content"
	"plumelauncher/internal/services"
)

func stubModrinthService(t *testing.T, handler http.HandlerFunc) (*services.ContentService, string, string) {
	t.Helper()
	svc, id, gameDir := newContentServiceFixture(t)
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	svc.Content = &content.Manager{
		DataRoot:       svc.DataRoot,
		Instances:      svc.Instances,
		ModrinthClient: content.NewModrinthClientWithBaseURL(srv.URL),
	}
	return svc, id, gameDir
}

func TestSearchModrinthEnrichesInstalledSidecar(t *testing.T) {
	svc, id, gameDir := stubModrinthService(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/search":
			w.Write([]byte(`{"hits":[
				{"project_id":"proj-x","slug":"x","title":"X Mod","project_type":"mod","downloads":10},
				{"project_id":"proj-y","slug":"y","title":"Y Mod","project_type":"mod","downloads":5}
			],"total_hits":2}`))
		case "/version_files":
			w.Write([]byte(`{}`))
		default:
			http.NotFound(w, r)
		}
	})

	// Seed a sidecar record for proj-x as if installed earlier.
	sidecar := map[string]any{
		"schemaVersion": 1,
		"items": []map[string]any{
			{"fileName": "x.jar", "kind": "mod", "projectId": "proj-x", "versionId": "v-old", "source": "modrinth"},
		},
	}
	raw, _ := json.Marshal(sidecar)
	if err := os.WriteFile(filepath.Join(gameDir, ".plume-content.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}

	hits, err := svc.SearchModrinth(context.Background(), id, content.SearchOptions{Kind: "mod"})
	if err != nil {
		t.Fatalf("SearchModrinth: %v", err)
	}
	if len(hits) != 2 {
		t.Fatalf("hits = %+v", hits)
	}
	for _, hit := range hits {
		if hit.ProjectID == "proj-x" && (!hit.Installed || hit.InstalledVersionID != "v-old") {
			t.Errorf("proj-x hit not marked installed: %+v", hit)
		}
		if hit.ProjectID == "proj-y" && hit.Installed {
			t.Errorf("proj-y must not be installed: %+v", hit)
		}
	}
}

func TestModrinthVersionsUsesExplicitFilters(t *testing.T) {
	svc, _, _ := stubModrinthService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/project/proj-x/version" {
			http.NotFound(w, r)
			return
		}
		if got := r.URL.Query().Get("game_versions"); got != `["1.21.4"]` {
			t.Errorf("game_versions = %s", got)
		}
		if got := r.URL.Query().Get("loaders"); got != `["fabric"]` {
			t.Errorf("loaders = %s", got)
		}
		w.Write([]byte(`[{"id":"v1","project_id":"proj-x","version_number":"1.0","game_versions":["1.21.4"],"loaders":["fabric"],"status":"listed","files":[]}]`))
	})

	versions, err := svc.ModrinthVersions(context.Background(), "proj-x", "mod", "1.21.4", "fabric")
	if err != nil {
		t.Fatalf("ModrinthVersions: %v", err)
	}
	if len(versions) != 1 || versions[0].ID != "v1" {
		t.Fatalf("versions = %+v", versions)
	}
}

func TestModrinthVersionsWithoutInstanceNoLoaderFilter(t *testing.T) {
	svc, _, _ := stubModrinthService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/project/proj-x/version" {
			http.NotFound(w, r)
			return
		}
		if got := r.URL.Query().Get("game_versions"); got != "" {
			t.Errorf("game_versions = %q, want empty (any)", got)
		}
		if got := r.URL.Query().Get("loaders"); got != "" {
			t.Errorf("loaders = %q, want empty (any)", got)
		}
		w.Write([]byte(`[{"id":"v1","project_id":"proj-x","version_number":"1.0","game_versions":["1.20.1"],"loaders":["fabric"],"status":"listed","files":[]}]`))
	})

	versions, err := svc.ModrinthVersions(context.Background(), "proj-x", "modpack", "", "")
	if err != nil {
		t.Fatalf("ModrinthVersions: %v", err)
	}
	if len(versions) != 1 || versions[0].ID != "v1" {
		t.Fatalf("versions = %+v", versions)
	}
}

func TestInstallModpackCancelledMapsCode(t *testing.T) {
	svc, _, _ := newContentServiceFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := svc.InstallModpack(ctx, "packv1", "", nil)
	var serr *services.ServiceError
	if !errors.As(err, &serr) || serr.Code != services.ErrCodeCancelled {
		t.Fatalf("err = %v, want CANCELLED ServiceError", err)
	}
}

func TestSearchModrinthRateLimitedMapsUpstream(t *testing.T) {
	svc, id, _ := stubModrinthService(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	})

	_, err := svc.SearchModrinth(context.Background(), id, content.SearchOptions{Kind: "mod"})
	var serr *services.ServiceError
	if !errors.As(err, &serr) || serr.Code != services.ErrCodeUpstream {
		t.Fatalf("err = %v, want UPSTREAM ServiceError", err)
	}
}
