package settings

import (
	"testing"

	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func TestJavaDeleteAsksConfirmation(t *testing.T) {
	a := appmodel.NewApp()
	a.OpenSettings()
	a.SetSettingsTab(appmodel.SettingsTabJava)
	a.Settings.Update(func(s appmodel.SettingsState) appmodel.SettingsState {
		s.ManagedInstalled = map[int]bool{21: true}
		return s
	})
	tt := ui.NewTester(func() { Sheet(a) }, 1024, 1400)
	tt.Frame()
	if err := tt.Click("Remove Java 21"); err != nil {
		t.Fatalf("remove button: %v texts=%q", err, tt.Texts())
	}
	if !a.JavaDeleteOpen.Peek() || a.Settings.Peek().JavaDeleteMajor != 21 {
		t.Fatalf("confirmation must open for Java 21: open=%v pending=%d", a.JavaDeleteOpen.Peek(), a.Settings.Peek().JavaDeleteMajor)
	}
	if !tt.HasText("Delete Java runtime?") {
		t.Fatalf("confirmation dialog missing, texts %q", tt.Texts())
	}
	if err := tt.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	if a.JavaDeleteOpen.Peek() || a.Settings.Peek().JavaDeleteMajor != 0 {
		t.Fatal("cancel must close confirmation and clear pending")
	}
	if err := tt.Click("Remove Java 21"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Delete"); err != nil {
		t.Fatal(err)
	}
	if a.JavaDeleteOpen.Peek() || a.Settings.Peek().JavaDeleteMajor != 0 {
		t.Fatal("confirm must close confirmation and clear pending")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
