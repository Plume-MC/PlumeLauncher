package setup

import (
	"errors"
	"testing"
	"time"

	"plumelauncher/internal/services"
	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

type enterSetupKeyring map[string]string

func (m enterSetupKeyring) Set(k, v string) error { m[k] = v; return nil }
func (m enterSetupKeyring) Get(k string) (string, error) {
	v, ok := m[k]
	if !ok {
		return "", errors.New("not found")
	}
	return v, nil
}
func (m enterSetupKeyring) Delete(k string) error { delete(m, k); return nil }

func TestSetupUsernameEnterCreatesAccount(t *testing.T) {
	root := t.TempDir()
	svc := &services.AccountService{DataRoot: root, Keyring: enterSetupKeyring{}}
	a := appmodel.NewApp()
	a.Accounts = svc
	var ctx *ui.Context
	tt := ui.NewTester(func() { ctx = ui.Current(); Wizard(a) }, 1024, 640)
	a.Post = func(fn func()) { ctx.Post(fn) }
	a.Setup.Set(appmodel.SetupState{Active: true, Step: 3, AccountType: "offline"})
	tt.Frame()
	if err := tt.Click("Username"); err != nil {
		t.Fatalf("focus username: %v texts=%q", err, tt.Texts())
	}
	tt.Type("newbie")
	tt.Key(0, ui.KeyEnter)
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		tt.Frame()
		if list, err := svc.ListAccounts(); err == nil && len(list) == 1 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("Enter in setup username must create the account")
}
