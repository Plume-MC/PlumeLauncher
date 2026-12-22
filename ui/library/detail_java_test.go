package library

import (
	"testing"
	"time"

	"plumelauncher/internal/instances"
	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

// TestDetailJavaSelectCustomAndVerify covers: select shows Auto by
// default, Custom mode reveals the path field only then, Verify with
// no System service reports inline, and leaving custom clears draft.
func TestDetailJavaSelectCustomAndVerify(t *testing.T) {
	a := appmodel.NewApp()
	a.SetInstances([]instances.Instance{
		{ID: "a", Name: "Alpha", MCVersion: "1.21", Loader: instances.LoaderVanilla, State: instances.StateReady, CreatedAt: time.Now()},
	})
	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	if err := tt.Click("Instance settings"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	// Default state: no custom field, trigger shows Auto.
	if tt.HasText("Custom Java path") {
		t.Fatalf("custom path field must stay hidden by default, texts %q", tt.Texts())
	}
	if appmodel.DetailDirty(a.Detail.Peek()) {
		t.Fatal("opening detail must stay clean")
	}
	// Open the Java select and pick Custom path...
	if err := tt.Click("Java runtime"); err != nil {
		t.Fatalf("open java select: %v texts=%q", err, tt.Texts())
	}
	tt.Frame()
	if err := tt.Click("Custom path..."); err != nil {
		t.Fatalf("pick custom: %v texts=%q", err, tt.Texts())
	}
	tt.Frame()
	if !a.Detail.Peek().JavaCustom {
		t.Fatal("custom mode must be on after picking Custom path...")
	}
	if !tt.HasText("Custom Java path") {
		t.Fatalf("custom field must appear in custom mode, texts %q", tt.Texts())
	}
	// Verify with empty path: inline error, draft untouched.
	if err := tt.Click("Verify"); err != nil {
		t.Fatalf("click Verify: %v", err)
	}
	tt.Frame()
	if !tt.HasText("Enter a Java path first.") {
		t.Fatalf("verify empty must error inline, texts %q", tt.Texts())
	}
	if a.Detail.Peek().Draft.JavaPath != "" {
		t.Fatalf("failed verify must not write draft, got %q", a.Detail.Peek().Draft.JavaPath)
	}
	// Leaving custom via the select clears back to Auto.
	if err := tt.Click("Java runtime"); err != nil {
		t.Fatalf("reopen java select: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Default (auto)"); err != nil {
		t.Fatalf("pick auto: %v texts=%q", err, tt.Texts())
	}
	tt.Frame()
	if a.Detail.Peek().JavaCustom {
		t.Fatal("custom mode must turn off after picking Auto")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
