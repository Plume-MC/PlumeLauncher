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

func TestPasswordStartsHiddenWithRevealToggle(t *testing.T) {
	a := appmodel.NewApp()
	a.OpenAccounts()
	a.OpenAddBand()
	a.SetAccountType("ely.by")
	a.SetElyMethod("password")
	tt := ui.NewTester(func() { Dialog(a) }, 1024, 900)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Show password"); !ok {
		t.Fatalf("password reveal toggle missing, texts %q", tt.Texts())
	}
	if err := tt.Click("Show password"); err != nil {
		t.Fatalf("click reveal: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Hide password"); !ok {
		t.Fatalf("toggle must switch to Hide password, texts %q", tt.Texts())
	}
	if err := tt.Click("Hide password"); err != nil {
		t.Fatalf("click hide: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Show password"); !ok {
		t.Fatalf("toggle must return to Show password, texts %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestBrowserWaitingCanCancel(t *testing.T) {
	a := appmodel.NewApp()
	a.OpenAccounts()
	a.OpenAddBand()
	a.SetAccountType("microsoft")
	a.SetMsMethod("browser")
	a.AccountsState.Update(func(s appmodel.AccountState) appmodel.AccountState {
		s.Busy = true
		return s
	})
	tt := ui.NewTester(func() { Dialog(a) }, 1024, 900)
	tt.Frame()
	if !tt.HasText("Browser opened. Waiting for approval on Microsoft.") {
		t.Fatalf("browser waiting panel missing, texts %q", tt.Texts())
	}
	if err := tt.Click("Cancel"); err != nil {
		t.Fatalf("cancel browser sign-in: %v", err)
	}
	tt.Frame()
	if a.AccountsState.Peek().Busy {
		t.Fatal("cancel must clear busy state")
	}
	if !tt.HasText("Continue with Microsoft") {
		t.Fatalf("cancel must return to the sign-in form, texts %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestDeviceCodeCancelClearsWaiting(t *testing.T) {
	a := appmodel.NewApp()
	a.OpenAccounts()
	a.AccountsState.Update(func(s appmodel.AccountState) appmodel.AccountState {
		s.Adding = true
		s.Busy = true
		s.DeviceSource = "microsoft"
		s.DeviceCode = "dev"
		s.UserCode = "ABCD-1234"
		s.URI = "https://www.microsoft.com/link"
		s.TotalSeconds = 900
		s.Remaining = 899
		return s
	})
	tt := ui.NewTester(func() { Dialog(a) }, 1024, 900)
	tt.Frame()
	if err := tt.Click("Cancel"); err != nil {
		t.Fatalf("cancel device code: %v", err)
	}
	tt.Frame()
	st := a.AccountsState.Peek()
	if st.Busy || st.DeviceSource != "" || st.UserCode != "" || st.URI != "" {
		t.Fatalf("device waiting state not cleared: %+v", st)
	}
	if !tt.HasText("Add offline profile") {
		t.Fatalf("cancel must return to the add form, texts %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
