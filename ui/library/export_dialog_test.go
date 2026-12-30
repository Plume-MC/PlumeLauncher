package library

import (
	"testing"

	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func TestExportDialogShowsOptionsAndSwitchesFormat(t *testing.T) {
	a := appmodel.NewApp()
	a.Export.Set(appmodel.ExportState{
		Open:         true,
		InstanceID:   "inst-1",
		InstanceName: "Demo Instance",
		Format:       "plume",
		Destination:  "/tmp/demo.plume.zip",
	})
	a.ExportOpen.Set(true)
	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	tt.Frame()
	for _, want := range []string{"Export instance", "Demo Instance", "Plume archive", "Modrinth .mrpack", "Prism / MultiMC", "Include worlds", "/tmp/demo.plume.zip", "No account tokens, logs, or screenshots are exported."} {
		if !tt.HasText(want) {
			t.Fatalf("missing %q, texts=%q", want, tt.Texts())
		}
	}
	if err := tt.Click("Modrinth .mrpack"); err != nil {
		t.Fatalf("click mrpack: %v", err)
	}
	tt.Frame()
	if a.Export.Peek().Format != "mrpack" {
		t.Fatalf("format = %q, want mrpack", a.Export.Peek().Format)
	}
	if !tt.HasText("Worlds, screenshots, and logs are never included in .mrpack exports.") {
		t.Fatalf("mrpack note missing, texts=%q", tt.Texts())
	}
	if tt.HasText("Include worlds") {
		t.Fatalf("include worlds should be hidden for mrpack, texts=%q", tt.Texts())
	}
	if err := tt.Click("Close export dialog"); err != nil {
		t.Fatalf("close export: %v", err)
	}
	tt.Frame()
	if a.ExportOpen.Peek() {
		t.Fatal("export dialog should close")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestExportDialogShowsErrorAndProgress(t *testing.T) {
	a := appmodel.NewApp()
	a.Export.Set(appmodel.ExportState{
		Open:         true,
		InstanceID:   "inst-1",
		InstanceName: "Demo",
		Format:       "plume",
		Destination:  "/tmp/demo.zip",
		Busy:         true,
		Done:         512,
		Total:        2048,
	})
	a.ExportOpen.Set(true)
	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	tt.Frame()
	for _, want := range []string{"Exporting... 512 B / 2.0 KB"} {
		if !tt.HasText(want) {
			t.Fatalf("missing %q, texts=%q", want, tt.Texts())
		}
	}
}
