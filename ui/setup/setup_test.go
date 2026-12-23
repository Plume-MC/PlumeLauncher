package setup

import (
	"testing"

	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func TestWizardStepsAndGating(t *testing.T) {
	a := appmodel.NewApp()
	a.StartSetup()
	tt := ui.NewTester(func() { Wizard(a) }, 1024, 640)
	if !tt.HasText("Set up once. Launch clean.") {
		t.Fatalf("welcome step missing, texts %q", tt.Texts())
	}
	if err := tt.Click("Continue"); err != nil {
		t.Fatal(err)
	}
	if a.Setup.Peek().Step != 2 || !tt.HasText("Java runtime") {
		t.Errorf("java step missing, step=%d texts=%q", a.Setup.Peek().Step, tt.Texts())
	}
	if err := tt.Click("Continue"); err != nil {
		t.Fatal(err)
	}
	if a.Setup.Peek().Step != 3 || !tt.HasText("Add account") {
		t.Errorf("account step missing, step=%d texts=%q", a.Setup.Peek().Step, tt.Texts())
	}
	if a.Setup.Peek().Step != 3 {
		t.Fatalf("step = %d, want 3", a.Setup.Peek().Step)
	}
	if err := tt.Click("Ely.by"); err != nil {
		t.Fatal(err)
	}
	if a.Setup.Peek().AccountType != "ely.by" {
		t.Errorf("account type = %q", a.Setup.Peek().AccountType)
	}
	if err := tt.Click("Back"); err != nil {
		t.Fatal(err)
	}
	if a.Setup.Peek().Step != 2 {
		t.Errorf("back step = %d, want 2", a.Setup.Peek().Step)
	}
	a.Setup.Update(func(s appmodel.SetupState) appmodel.SetupState { s.Step = 4; return s })
	tt.Frame()
	if !tt.HasText("Ready") {
		t.Errorf("ready step missing, texts %q", tt.Texts())
	}
	if err := tt.Click("Continue"); err != nil {
		t.Fatal(err)
	}
	if a.Setup.Peek().Active {
		t.Error("wizard must finish")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
