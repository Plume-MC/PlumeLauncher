package library

import (
	"testing"

	"plumelauncher/internal/content"
	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func TestImportDialogShowsPreviewAndCloses(t *testing.T) {
	a := appmodel.NewApp()
	a.Import.Set(appmodel.ImportState{
		Open:          true,
		SourcePath:    "/tmp/demo.mrpack",
		HasPreview:    true,
		Preview:       content.ImportPreview{Format: content.ExportFormatMRPack, Name: "Demo Pack", MCVersion: "1.20.4", Loader: "fabric", LoaderVersion: "0.20.1", FileCount: 3, TotalBytes: 2048},
		Name:          "Demo Pack",
		IncludeWorlds: false,
	})
	a.ImportOpen.Set(true)
	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	tt.Frame()
	for _, want := range []string{"Import instance", "Demo Pack", "Minecraft 1.20.4", "Fabric", "Loader version 0.20.1", "3 files", "2.0 KB", "Include worlds", "/tmp/demo.mrpack"} {
		if !tt.HasText(want) {
			t.Fatalf("missing %q, texts=%q", want, tt.Texts())
		}
	}
	if err := tt.Click("Close import dialog"); err != nil {
		t.Fatalf("close import: %v", err)
	}
	tt.Frame()
	if a.ImportOpen.Peek() {
		t.Fatal("import dialog should close")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestImportDialogShowsValidationError(t *testing.T) {
	a := appmodel.NewApp()
	a.Import.Set(appmodel.ImportState{Open: true, SourcePath: "/tmp/bad.zip", PreviewErr: "This archive is invalid."})
	a.ImportOpen.Set(true)
	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	tt.Frame()
	for _, want := range []string{"This source cannot be imported", "This archive is invalid."} {
		if !tt.HasText(want) {
			t.Fatalf("missing %q, texts=%q", want, tt.Texts())
		}
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestLibraryHeaderHasImportButton(t *testing.T) {
	a := appmodel.NewApp()
	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	tt.Frame()
	if !tt.HasText("Import") {
		t.Fatalf("import button missing, texts=%q", tt.Texts())
	}
	if err := tt.Click("Import"); err != nil {
		t.Fatalf("click Import: %v", err)
	}
	tt.Frame()
	if !a.ImportOpen.Peek() {
		t.Fatal("Import button must open the dialog")
	}
}

func TestImportDialogActiveJobUsesBackgroundProgress(t *testing.T) {
	a := appmodel.NewApp()
	a.Import.Set(appmodel.ImportState{
		Open:       true,
		SourcePath: "/tmp/big.mrpack",
		HasPreview: true,
		Preview:    content.ImportPreview{Format: content.ExportFormatMRPack, Name: "Big", MCVersion: "1.20.1", Loader: "fabric"},
		Name:       "Big",
		Busy:       true,
	})
	a.ImportJob.Set(appmodel.ImportJobState{
		Active: true, SourcePath: "/tmp/big.mrpack", SourceName: "big.mrpack",
		Format: content.ExportFormatMRPack, InstanceName: "Big", Done: 25 << 20, Total: 100 << 20,
	})
	a.ImportOpen.Set(true)
	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	tt.Frame()
	for _, want := range []string{"Importing .mrpack", "big.mrpack", "25.0 MB / 100.0 MB", "You can close this dialog; the import keeps running in Activity → Downloads.", "Closing this dialog keeps the import running in Activity → Downloads.", "Cancel import"} {
		if !tt.HasText(want) {
			t.Fatalf("missing %q, texts=%q", want, tt.Texts())
		}
	}
	if tt.HasText("Pick file") {
		t.Fatal("source picker should be hidden while a background import is active")
	}
	if err := tt.Click("Close import dialog"); err != nil {
		t.Fatalf("close import dialog: %v", err)
	}
	tt.Frame()
	if a.ImportOpen.Peek() {
		t.Fatal("import dialog should close while import keeps running")
	}
	if !a.ImportJob.Peek().Active || !a.Import.Peek().Busy {
		t.Fatal("closing dialog must keep import job active")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestImportDialogShowsFailureFromBackgroundJob(t *testing.T) {
	a := appmodel.NewApp()
	a.OpenImport()
	a.ImportJob.Set(appmodel.ImportJobState{Active: false, SourceName: "bad.zip", Error: "broken archive"})
	a.ImportOpen.Set(true)
	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	tt.Frame()
	if !tt.HasText("broken archive") {
		t.Fatalf("job error missing, texts=%q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
