package content

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"path/filepath"
	"testing"
)

func TestSidecarRecordEnrichesScan(t *testing.T) {
	mgr, id, gameDir := fixtureManager(t)
	writeFileFixture(t, filepath.Join(gameDir, "mods", "recorded.jar"), "bytes")
	if err := mgr.recordInstalled(gameDir, InstalledRecord{
		FileName: "recorded.jar", Kind: "mod", ProjectID: "proj-1",
		VersionID: "ver-1", VersionNumber: "1.0", Source: "modrinth",
	}); err != nil {
		t.Fatalf("recordInstalled: %v", err)
	}

	entries, err := mgr.ListContent(id, KindMod)
	if err != nil {
		t.Fatalf("ListContent: %v", err)
	}
	for _, e := range entries {
		if e.Name == "recorded.jar" {
			if e.ProjectID != "proj-1" || e.VersionID != "ver-1" || e.Source != "modrinth" {
				t.Fatalf("enriched entry = %+v", e)
			}
			return
		}
	}
	t.Fatal("recorded.jar missing from scan")
}

func TestSidecarRenamedOnDisableAndPrunedOnRemove(t *testing.T) {
	mgr, id, gameDir := fixtureManager(t)
	if err := mgr.recordInstalled(gameDir, InstalledRecord{
		FileName: "example.jar", Kind: "mod", ProjectID: "proj-1", Source: "modrinth",
	}); err != nil {
		t.Fatal(err)
	}

	if err := mgr.SetContentEnabled(id, KindMod, "example.jar", false); err != nil {
		t.Fatalf("disable: %v", err)
	}
	records, err := mgr.InstalledRecords(id)
	if err != nil || len(records) != 1 || records[0].FileName != "example.jar.disabled" {
		t.Fatalf("records after disable = %+v, %v", records, err)
	}

	if err := mgr.RemoveContent(id, KindMod, "example.jar"); err != nil {
		t.Fatalf("remove: %v", err)
	}
	records, err = mgr.InstalledRecords(id)
	if err != nil || len(records) != 0 {
		t.Fatalf("records after remove = %+v, %v", records, err)
	}
}

func TestDetectInstalledByHash(t *testing.T) {
	mgr, id, gameDir := fixtureManager(t)
	content := []byte("manual-bytes")
	writeFileFixture(t, filepath.Join(gameDir, "mods", "manual.jar"), string(content))
	sum := sha1.Sum(content)
	hash := hex.EncodeToString(sum[:])

	client, _ := newStubModrinthClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		var payload struct {
			Hashes    []string `json:"hashes"`
			Algorithm string   `json:"algorithm"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("decode payload: %v", err)
		}
		if payload.Algorithm != "sha1" || len(payload.Hashes) == 0 {
			t.Fatalf("payload = %+v", payload)
		}
		resp := map[string]any{
			hash: map[string]any{
				"id": "ver-manual", "project_id": "proj-manual",
				"version_number": "3.2.1", "game_versions": []string{"1.21.4"},
				"loaders": []string{"fabric"}, "status": "listed", "files": []any{},
			},
		}
		_ = json.NewEncoder(w).Encode(resp)
	})
	mgr.ModrinthClient = client

	detected, err := mgr.DetectInstalledByHash(context.Background(), id, KindMod)
	if err != nil {
		t.Fatalf("DetectInstalledByHash: %v", err)
	}
	version, ok := detected["manual.jar"]
	if !ok || version.ID != "ver-manual" || version.ProjectID != "proj-manual" {
		t.Fatalf("detected = %+v", detected)
	}
}
