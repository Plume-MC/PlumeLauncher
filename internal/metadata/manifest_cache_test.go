package metadata

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

const staleManifestJSON = `{"latest":{"release":"0.0-stale","snapshot":"0.0-stale"},"versions":[{"id":"0.0-stale","type":"release","url":"http://test","time":"2026-01-01","releaseTime":"2026-01-01","sha1":"abc"}]}`

const freshManifestJSON = `{"latest":{"release":"9.9-fresh","snapshot":"9.9-fresh"},"versions":[{"id":"9.9-fresh","type":"release","url":"http://test","time":"2026-01-01","releaseTime":"2026-01-01","sha1":"def"}]}`

func seedManifestCache(t *testing.T, dir, payload string, age time.Duration) string {
	t.Helper()
	path := filepath.Join(dir, "versions", "manifest.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(payload), 0o644); err != nil {
		t.Fatal(err)
	}
	if age != 0 {
		past := time.Now().Add(-age)
		if err := os.Chtimes(path, past, past); err != nil {
			t.Fatal(err)
		}
	}
	return path
}

func stubManifestServer(t *testing.T, payload string, calls *int) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*calls++
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(payload))
	}))
	t.Cleanup(srv.Close)
	prev := manifestURL
	manifestURL = srv.URL
	t.Cleanup(func() { manifestURL = prev })
	return srv
}

func TestFetchManifestRefreshesStaleCache(t *testing.T) {
	dir := t.TempDir()
	path := seedManifestCache(t, dir, staleManifestJSON, 2*time.Hour)

	calls := 0
	stubManifestServer(t, freshManifestJSON, &calls)

	manifest, err := NewClient(dir).FetchManifest(context.Background())
	if err != nil {
		t.Fatalf("FetchManifest: %v", err)
	}
	if manifest.Latest.Release != "9.9-fresh" {
		t.Errorf("Latest.Release = %q, want 9.9-fresh (stale cache must be refreshed)", manifest.Latest.Release)
	}
	if calls != 1 {
		t.Errorf("server calls = %d, want 1", calls)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile cache: %v", err)
	}
	if string(data) != freshManifestJSON {
		t.Errorf("cache was not rewritten with the fresh manifest")
	}
}

func TestFetchManifestUsesFreshCacheWithoutFetch(t *testing.T) {
	dir := t.TempDir()
	seedManifestCache(t, dir, staleManifestJSON, 0)

	calls := 0
	stubManifestServer(t, freshManifestJSON, &calls)

	manifest, err := NewClient(dir).FetchManifest(context.Background())
	if err != nil {
		t.Fatalf("FetchManifest: %v", err)
	}
	if manifest.Latest.Release != "0.0-stale" {
		t.Errorf("Latest.Release = %q, want 0.0-stale (fresh cache must be trusted)", manifest.Latest.Release)
	}
	if calls != 0 {
		t.Errorf("server calls = %d, want 0", calls)
	}
}

func TestFetchManifestFallsBackToStaleCacheOnFetchError(t *testing.T) {
	dir := t.TempDir()
	seedManifestCache(t, dir, staleManifestJSON, 2*time.Hour)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer srv.Close()
	prev := manifestURL
	manifestURL = srv.URL
	t.Cleanup(func() { manifestURL = prev })

	manifest, err := NewClient(dir).FetchManifest(context.Background())
	if err != nil {
		t.Fatalf("FetchManifest: %v", err)
	}
	if manifest.Latest.Release != "0.0-stale" {
		t.Errorf("Latest.Release = %q, want 0.0-stale fallback", manifest.Latest.Release)
	}
}
