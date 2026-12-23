package accounts

import (
	"testing"
	"time"

	"plumelauncher/internal/services"
	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func TestAccountUsernameEnterSubmits(t *testing.T) {
	root := t.TempDir()
	svc := &services.AccountService{DataRoot: root, Keyring: memKeyring{}}
	a := appmodel.NewApp()
	a.Accounts = svc
	var ctx *ui.Context
	tt := ui.NewTester(func() { ctx = ui.Current(); Dialog(a) }, 1024, 900)
	a.Post = func(fn func()) { ctx.Post(fn) }
	a.OpenAccounts()
	a.OpenAddBand()
	tt.Frame()
	if err := tt.Click("Username"); err != nil {
		t.Fatalf("focus username: %v texts=%q", err, tt.Texts())
	}
	tt.Type("baru123")
	tt.Key(0, ui.KeyEnter)
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		tt.Frame()
		if list, err := svc.ListAccounts(); err == nil && len(list) == 1 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("Enter in username field must submit the offline add form")
}
