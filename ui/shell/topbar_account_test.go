package shell

import (
	"errors"
	"testing"
	"time"

	"plumelauncher/internal/services"
	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

type topbarMemKeyring map[string]string

func (m topbarMemKeyring) Set(k, v string) error { m[k] = v; return nil }
func (m topbarMemKeyring) Get(k string) (string, error) {
	v, ok := m[k]
	if !ok {
		return "", errors.New("not found")
	}
	return v, nil
}
func (m topbarMemKeyring) Delete(k string) error { delete(m, k); return nil }

func TestTopBarShowsActiveAccountAndFollowsSwitch(t *testing.T) {
	root := t.TempDir()
	svc := &services.AccountService{DataRoot: root, Keyring: topbarMemKeyring{}}
	if _, err := svc.CreateOffline("mantap"); err != nil {
		t.Fatal(err)
	}
	woks, err := svc.CreateOffline("woks")
	if err != nil {
		t.Fatal(err)
	}
	list, err := svc.ListAccounts()
	if err != nil {
		t.Fatal(err)
	}
	// First account is selected by CreateOffline on empty list; ensure.
	for _, acc := range list {
		if acc.Selected && acc.Username != "mantap" {
			_ = svc.SelectAccount(list[0].UUID)
		}
	}
	list, _ = svc.ListAccounts()

	a := appmodel.NewApp()
	a.Accounts = svc
	a.After = func(d time.Duration, fn func()) func() {
		timer := time.AfterFunc(d, fn)
		return func() { timer.Stop() }
	}
	a.SetAccountsCache(list)

	var ctx *ui.Context
	tt := ui.NewTester(func() { ctx = ui.Current(); View(a) }, 1600, 900)
	a.Post = func(fn func()) { ctx.Post(fn) }
	tt.Frame()
	if !tt.HasText("mantap") || !tt.HasText("Offline") {
		t.Fatalf("top bar must show active account at boot, texts %q", tt.Texts())
	}

	a.SelectAccountByUUID(woks.UUID)
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		tt.Frame()
		if tt.HasText("woks") && tt.HasText("Offline") {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !tt.HasText("woks") || !tt.HasText("Offline") {
		t.Fatalf("top bar did not follow account switch, texts %q", tt.Texts())
	}
	if tt.HasText("Sign in") {
		t.Fatalf("top bar must not show Sign in while an account is active, texts %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
