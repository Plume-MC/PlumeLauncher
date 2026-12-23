package appmodel

import "testing"

func TestCancelWaitingCancelsBrowserLogin(t *testing.T) {
	a := NewApp()
	canceled := false
	a.browserLoginGen = 3
	a.browserLoginCancel = func() { canceled = true }
	a.AccountsState.Update(func(s AccountState) AccountState {
		s.Busy = true
		s.DeviceSource = "microsoft-device"
		s.DeviceCode = "dev"
		s.UserCode = "ABCD-1234"
		s.URI = "https://www.microsoft.com/link"
		return s
	})
	a.CancelWaiting()
	st := a.AccountsState.Peek()
	if !canceled {
		t.Fatal("browser login context cancel must be called")
	}
	if a.browserLoginCancel != nil {
		t.Fatal("browser login cancel handle must be cleared")
	}
	if a.browserLoginGen == 3 {
		t.Fatal("browser login generation must advance so stale results are ignored")
	}
	if st.Busy || st.Error != "" || st.DeviceSource != "" || st.DeviceCode != "" || st.UserCode != "" || st.URI != "" {
		t.Fatalf("cancel must clear waiting state: %+v", st)
	}
}

func TestCloseAccountsCancelsBrowserLogin(t *testing.T) {
	a := NewApp()
	canceled := false
	a.browserLoginCancel = func() { canceled = true }
	a.AccountsOpen.Set(true)
	a.AccountsState.Update(func(s AccountState) AccountState {
		s.Open = true
		s.Adding = true
		s.Busy = true
		return s
	})
	a.CloseAccounts()
	if !canceled {
		t.Fatal("closing accounts must cancel an in-flight browser login")
	}
	st := a.AccountsState.Peek()
	if st.Open || st.Adding || st.Busy {
		t.Fatalf("close must reset sign-in state: %+v", st)
	}
}
