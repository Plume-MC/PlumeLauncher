package shell

import (
	"testing"

	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

// Opening and closing the settings sheet and accounts dialog must not
// leave untracked reads, view-body writes, or disposed-memo uses
// behind (Fase 11 exit criteria).
func TestShellDialogOpenCloseClean(t *testing.T) {
	a := appmodel.NewApp()
	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	tt.Frame()

	if err := tt.Click("Open settings"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Settings") {
		t.Fatalf("settings did not open, texts %q", tt.Texts())
	}
	if err := tt.Click("Close settings"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.SettingsOpen.Peek() {
		t.Fatal("settings must close")
	}

	if err := tt.Click("Sign in"); err != nil {
		t.Fatal(err)
	}
	if !a.AccountsOpen.Peek() || !tt.HasText("No identities yet. Add one below to start playing.") {
		t.Fatalf("accounts did not open, texts %q", tt.Texts())
	}
	if err := tt.Click("Close accounts"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.AccountsOpen.Peek() {
		t.Fatal("accounts must close")
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
	if w := tt.OwnedWrites(); len(w) > 0 {
		t.Errorf("view-body writes: %v", w)
	}
	if d := tt.DisposedMemos(); len(d) > 0 {
		t.Errorf("disposed memos used: %v", d)
	}
}
