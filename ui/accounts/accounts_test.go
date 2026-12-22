package accounts

import (
	"testing"
	"time"

	"plumelauncher/internal/services"
	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func TestAccountsDialogFlows(t *testing.T) {
	a := appmodel.NewApp()
	a.Store.Update(func(m *appmodel.Model) {
		m.Accounts = []services.Account{
			{UUID: "u1", Username: "mantap", Type: "offline", Selected: true},
			{UUID: "u2", Username: "kedua", Type: "offline"},
		}
	})
	a.AccountsState.Update(func(s appmodel.AccountState) appmodel.AccountState { s.List = a.Store.Peek().Accounts; return s })
	tt := ui.NewTester(func() { Dialog(a) }, 1024, 900)
	a.OpenAccounts()
	tt.Frame()
	if !tt.HasText("Accounts") || !tt.HasText("mantap") || !tt.HasText("Active") {
		t.Fatalf("dialog missing active identity, texts %q", tt.Texts())
	}
	if err := tt.Click("Add account"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Add offline profile") {
		t.Errorf("offline submit missing, texts %q", tt.Texts())
	}
	if err := tt.Click("Ely.by"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Continue with Ely.by") {
		t.Errorf("ely browser submit missing, texts %q", tt.Texts())
	}
	if err := tt.Click("Password"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Sign in") || !tt.HasText("Email or username") || !tt.HasText("Password") {
		t.Errorf("password form missing, texts %q", tt.Texts())
	}
	if err := tt.Click("Microsoft"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Continue with Microsoft") || !tt.HasText("Device code") {
		t.Errorf("microsoft form missing, texts %q", tt.Texts())
	}
	if err := tt.Click("Hide add account"); err != nil {
		t.Fatal(err)
	}
	if a.AccountsState.Peek().Adding {
		t.Error("add band must hide")
	}
	if err := tt.Click("Remove mantap"); err != nil {
		t.Fatalf("remove button: %v", err)
	}
	if !tt.HasText("Remove account?") {
		t.Errorf("remove alert missing, texts %q", tt.Texts())
	}
	if err := tt.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	if a.RemoveOpen.Peek() {
		t.Error("remove alert must close on Cancel")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestDevicePanelCountdown(t *testing.T) {
	a := appmodel.NewApp()
	a.OpenAccounts()
	a.AccountsState.Update(func(s appmodel.AccountState) appmodel.AccountState {
		s.Adding = true
		s.DeviceSource = "ely.by"
		s.UserCode = "ABCD-1234"
		s.URI = "https://ely.by/link"
		s.TotalSeconds = 600
		s.Remaining = 599
		s.BrowserOK = true
		s.ExpiresAt = time.Now().Add(599 * time.Second)
		return s
	})
	tt := ui.NewTester(func() { Dialog(a) }, 1024, 900)
	tt.Frame()
	if !tt.HasText("ABCD-1234") || !tt.HasText("Code expires in 9:59") || !tt.HasText("Browser opened. Waiting for approval on Ely.by.") {
		t.Errorf("device panel missing, texts %q", tt.Texts())
	}
	if !tt.HasText("Use password instead") || !tt.HasText("Open page again") || !tt.HasText("Copy code") {
		t.Errorf("device actions missing, texts %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
