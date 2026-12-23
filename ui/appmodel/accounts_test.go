package appmodel

import (
	"testing"
)

func TestAccountSubmitRules(t *testing.T) {
	cases := []struct {
		state AccountState
		want  bool
	}{
		{AccountState{Type: "offline"}, true},
		{AccountState{Type: "offline", Username: "Ada"}, false},
		{AccountState{Type: "ely.by", ElyMethod: "browser"}, false},
		{AccountState{Type: "ely.by", ElyMethod: "password", Username: "a"}, true},
		{AccountState{Type: "ely.by", ElyMethod: "password", Username: "a", Password: "p"}, false},
		{AccountState{Type: "microsoft", MsMethod: "browser"}, false},
		{AccountState{Type: "offline", Username: "a", Busy: true}, true},
	}
	for _, c := range cases {
		if got := c.state.SubmitDisabled(); got != c.want {
			t.Errorf("%+v disabled=%v want %v", c.state, got, c.want)
		}
	}
}

func TestAccountLabels(t *testing.T) {
	if got := (AccountState{Type: "offline"}).SubmitLabel(); got != "Add offline profile" {
		t.Fatalf("offline label %q", got)
	}
	if got := (AccountState{Type: "microsoft", MsMethod: "device"}).SubmitLabel(); got != "Continue with device code" {
		t.Fatalf("ms device label %q", got)
	}
	if got := (AccountState{Type: "ely.by", ElyMethod: "browser"}).SubmitLabel(); got != "Continue with Ely.by" {
		t.Fatalf("ely label %q", got)
	}
	_ = t
}

func TestAccountsOpenCloseState(t *testing.T) {
	a := NewApp()
	a.OpenAccounts()
	if !a.AccountsOpen.Peek() || !a.AccountsState.Peek().Open {
		t.Fatal("accounts must open")
	}
	a.CloseAccounts()
	if a.AccountsOpen.Peek() {
		t.Fatal("accounts must close")
	}
}
