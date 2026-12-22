package appmodel

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"plumelauncher/internal/services"
)

type pollMemKeyring map[string]string

func (m pollMemKeyring) Set(k, v string) error { m[k] = v; return nil }
func (m pollMemKeyring) Get(k string) (string, error) {
	v, ok := m[k]
	if !ok {
		return "", fmt.Errorf("not found")
	}
	return v, nil
}
func (m pollMemKeyring) Delete(k string) error { delete(m, k); return nil }

func TestScheduleDevicePollCompletesAfterApproval(t *testing.T) {
	var approved atomic.Bool
	mux := http.NewServeMux()
	mux.HandleFunc("/api/oauth2/v1/token", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		w.Header().Set("Content-Type", "application/json")
		if !approved.Load() {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, `{"error":"authorization_pending"}`)
			return
		}
		fmt.Fprint(w, `{"access_token":"tok-123","token_type":"Bearer"}`)
	})
	mux.HandleFunc("/api/account/v1/info", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok-123" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"id":7,"uuid":"11111111-2222-3333-4444-555555555555","username":"realDrenzzz"}`)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	root := t.TempDir()
	svc := &services.AccountService{
		DataRoot:         root,
		Keyring:          pollMemKeyring{},
		ElyOAuthBaseURL:  srv.URL,
		ElyOAuthClientID: "test-client",
	}
	a := NewApp()
	a.Accounts = svc
	a.Post = func(fn func()) { fn() }
	a.After = func(d time.Duration, fn func()) func() {
		timer := time.AfterFunc(d, fn)
		return func() { timer.Stop() }
	}
	gen := a.bumpDeviceGen()
	a.AccountsState.Update(func(s AccountState) AccountState {
		s.Busy = true
		s.DeviceSource = "ely.by"
		s.DeviceCode = "dc1"
		s.Adding = true
		return s
	})
	a.scheduleDevicePoll(gen, "ely.by", "dc1", 1)

	time.Sleep(1200 * time.Millisecond)
	approved.Store(true)

	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if len(a.Store.Peek().Accounts) == 1 && a.AccountsState.Peek().DeviceSource == "" {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if len(a.Store.Peek().Accounts) != 1 {
		t.Fatalf("device poll never completed: accounts=%d device=%q busy=%v err=%q",
			len(a.Store.Peek().Accounts), a.AccountsState.Peek().DeviceSource, a.AccountsState.Peek().Busy, a.AccountsState.Peek().Error)
	}
	acc := a.Store.Peek().Accounts[0]
	if acc.Username != "realDrenzzz" || !acc.OAuth || !acc.Selected {
		t.Fatalf("created account = %+v", acc)
	}
	if a.AccountsState.Peek().Busy {
		t.Fatal("busy must clear after device approval")
	}
}
