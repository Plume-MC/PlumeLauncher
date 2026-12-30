package content

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func newStubModrinthClient(t *testing.T, handler http.HandlerFunc) (*ModrinthClient, *atomic.Int32) {
	t.Helper()
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		handler(w, r)
	}))
	t.Cleanup(srv.Close)
	return &ModrinthClient{
		baseURL:    srv.URL,
		httpClient: srv.Client(),
		userAgent:  "test-agent",
		retryDelay: time.Millisecond,
		cacheTTL:   time.Minute,
		cache:      map[string]modrinthCacheEntry{},
	}, &calls
}

func TestModrinthGetJSONRetriesTransientFailures(t *testing.T) {
	var attempts atomic.Int32
	client, _ := newStubModrinthClient(t, func(w http.ResponseWriter, r *http.Request) {
		if attempts.Add(1) < 3 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"release":"ok"}`))
	})

	var out struct {
		Release string `json:"release"`
	}
	if err := client.getJSON(context.Background(), client.baseURL+"/x", &out); err != nil {
		t.Fatalf("getJSON: %v", err)
	}
	if out.Release != "ok" {
		t.Errorf("out = %+v", out)
	}
	if n := attempts.Load(); n != 3 {
		t.Errorf("attempts = %d, want 3", n)
	}
}

func TestModrinthGetJSONCachesResponses(t *testing.T) {
	client, calls := newStubModrinthClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != "test-agent" {
			t.Errorf("User-Agent = %q, want test-agent", r.Header.Get("User-Agent"))
		}
		w.Write([]byte(`{"release":"cached"}`))
	})

	for i := 0; i < 2; i++ {
		var out struct {
			Release string `json:"release"`
		}
		if err := client.getJSON(context.Background(), client.baseURL+"/y", &out); err != nil {
			t.Fatalf("getJSON %d: %v", i, err)
		}
		if out.Release != "cached" {
			t.Errorf("out = %+v", out)
		}
	}
	if n := calls.Load(); n != 1 {
		t.Errorf("server calls = %d, want 1 (second from cache)", n)
	}
}

func TestModrinthGetJSONExhaustsRetriesAsUpstream(t *testing.T) {
	client, _ := newStubModrinthClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	})

	var out map[string]any
	err := client.getJSON(context.Background(), client.baseURL+"/z", &out)
	if !errors.Is(err, ErrUpstream) {
		t.Fatalf("err = %v, want ErrUpstream", err)
	}
}

func TestModrinthGetJSONRateLimitMessage(t *testing.T) {
	client, calls := newStubModrinthClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Ratelimit-Reset", "12")
		w.WriteHeader(http.StatusTooManyRequests)
	})

	var out map[string]any
	err := client.getJSON(context.Background(), client.baseURL+"/x", &out)
	if err == nil || !strings.Contains(err.Error(), "rate limit") || !strings.Contains(err.Error(), "12s") {
		t.Fatalf("err = %v, want rate limit message with reset", err)
	}
	if n := calls.Load(); n != 3 {
		t.Errorf("attempts = %d, want 3 (transient 429 retried)", n)
	}
}
