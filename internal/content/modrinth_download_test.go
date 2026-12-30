package content

import (
	"context"
	"crypto/sha1"
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func hashHexes(data []byte) (string, string) {
	s1 := sha1.Sum(data)
	s5 := sha512.Sum512(data)
	return hex.EncodeToString(s5[:]), hex.EncodeToString(s1[:])
}

func TestDownloadToFileVerifiesAndCommits(t *testing.T) {
	payload := []byte("hello-modrinth-content")
	sha512want, sha1want := hashHexes(payload)
	client, _ := newStubModrinthClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != "test-agent" {
			t.Errorf("User-Agent = %q", r.Header.Get("User-Agent"))
		}
		w.Write(payload)
	})

	dest := filepath.Join(t.TempDir(), "mods", "example.jar")
	var progress []int64
	gotSHA1, err := client.DownloadToFile(context.Background(), client.baseURL+"/file.jar", dest, sha512want, sha1want, int64(len(payload)), func(done, total int64) {
		progress = append(progress, done)
	})
	if err != nil {
		t.Fatalf("DownloadToFile: %v", err)
	}
	if gotSHA1 != sha1want {
		t.Errorf("sha1 = %q, want %q", gotSHA1, sha1want)
	}
	data, err := os.ReadFile(dest)
	if err != nil || string(data) != string(payload) {
		t.Fatalf("dest = %q, %v", data, err)
	}
	if _, err := os.Stat(dest + ".part"); !os.IsNotExist(err) {
		t.Errorf(".part should not remain, stat err = %v", err)
	}
	if len(progress) == 0 || progress[len(progress)-1] != int64(len(payload)) {
		t.Errorf("progress = %v, want final %d", progress, len(payload))
	}
}

func TestDownloadToFileRejectsHashMismatch(t *testing.T) {
	payload := []byte("actual bytes")
	sha512want, sha1want := hashHexes([]byte("different bytes"))
	client, _ := newStubModrinthClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write(payload)
	})

	dest := filepath.Join(t.TempDir(), "a.jar")
	_, err := client.DownloadToFile(context.Background(), client.baseURL+"/file.jar", dest, sha512want, sha1want, int64(len(payload)), nil)
	if !errors.Is(err, ErrIntegrity) {
		t.Fatalf("err = %v, want ErrIntegrity", err)
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatalf("dest must not exist after mismatch, stat err = %v", err)
	}
	if _, err := os.Stat(dest + ".part"); !os.IsNotExist(err) {
		t.Fatalf(".part must be removed after mismatch, stat err = %v", err)
	}
}

func TestDownloadToFileRetriesTransientFailure(t *testing.T) {
	payload := []byte("retry me")
	sha512want, sha1want := hashHexes(payload)
	attempts := 0
	client, _ := newStubModrinthClient(t, func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts == 1 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		w.Write(payload)
	})

	dest := filepath.Join(t.TempDir(), "b.jar")
	if _, err := client.DownloadToFile(context.Background(), client.baseURL+"/file.jar", dest, sha512want, sha1want, int64(len(payload)), nil); err != nil {
		t.Fatalf("DownloadToFile: %v", err)
	}
	if attempts < 2 {
		t.Errorf("attempts = %d, want retry", attempts)
	}
	if !strings.HasSuffix(dest, "b.jar") {
		t.Errorf("dest = %q", dest)
	}
}

func TestDownloadToFileDoesNotRetryNotFound(t *testing.T) {
	client, calls := newStubModrinthClient(t, func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	})
	dest := filepath.Join(t.TempDir(), "missing.jar")
	_, err := client.DownloadToFile(context.Background(), client.baseURL+"/missing.jar", dest, "aa", "bb", 3, nil)
	if err == nil {
		t.Fatal("expected error for 404")
	}
	if n := calls.Load(); n != 1 {
		t.Errorf("server calls = %d, want 1 (404 must not retry)", n)
	}
}
