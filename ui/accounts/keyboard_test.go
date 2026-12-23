package accounts

import (
	"testing"

	"plumelauncher/internal/services"
	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func TestAccountsEscapeKeyCloses(t *testing.T) {
	a := appmodel.NewApp()
	a.SetAccountsCache([]services.Account{{UUID: "u1", Username: "mantap", Type: "offline", Selected: true}})
	a.OpenAccounts()
	tt := ui.NewTester(func() { Dialog(a) }, 1024, 900)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Close accounts"); !ok {
		t.Fatal("close button must have an accessible name")
	}
	tt.Key(0, ui.KeyEscape)
	if a.AccountsOpen.Peek() {
		t.Fatal("Escape must close accounts")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
