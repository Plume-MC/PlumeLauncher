package services_test

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"plumelauncher/internal/content"
)

func TestDatapackInstalledStatusIsWorldScoped(t *testing.T) {
	svc, id, gameDir := stubModrinthService(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/search":
			w.Write([]byte(`{"hits":[{"project_id":"proj-x","slug":"terra","title":"Terralith","project_type":"mod","downloads":10}],"total_hits":1}`))
		default:
			http.NotFound(w, r)
		}
	})
	sidecar := map[string]any{
		"schemaVersion": 1,
		"items": []map[string]any{
			{"fileName": "terra.zip", "kind": "datapack", "world": "New World", "projectId": "proj-x", "versionId": "v1", "source": "modrinth"},
		},
	}
	raw, _ := json.Marshal(sidecar)
	if err := os.WriteFile(filepath.Join(gameDir, ".plume-content.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}

	hits, _, err := svc.SearchModrinthWithTotal(context.Background(), id, content.SearchOptions{Kind: "datapack", World: "New World"})
	if err != nil {
		t.Fatalf("search New World: %v", err)
	}
	if len(hits) != 1 || !hits[0].Installed || hits[0].InstalledVersionID != "v1" {
		t.Fatalf("New World hits = %+v, want installed v1", hits)
	}

	hits, _, err = svc.SearchModrinthWithTotal(context.Background(), id, content.SearchOptions{Kind: "datapack", World: "hamba_penat"})
	if err != nil {
		t.Fatalf("search other world: %v", err)
	}
	if len(hits) != 1 || hits[0].Installed || hits[0].InstalledVersionID != "" {
		t.Fatalf("other world hits = %+v, want not installed", hits)
	}

	// Re-enriching the same hits for another world switches the badge.
	updated := svc.EnrichModrinthInstalled(id, "datapack", "New World", hits)
	if !updated[0].Installed || updated[0].InstalledVersionID != "v1" {
		t.Fatalf("enriched hits = %+v, want installed in New World", updated)
	}
}
