package appmodel

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"plumelauncher/internal/instances"
	"plumelauncher/internal/services"
)

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("condition not reached before timeout")
}

func TestImportDialogPreviewAndCommit(t *testing.T) {
	dataRoot := t.TempDir()
	mgr := instances.NewManager(dataRoot, instances.LauncherDefaults{})
	inst, err := mgr.CreateWithLoaderVersion("Source", "1.21.4", instances.LoaderFabric, "0.20.1")
	if err != nil {
		t.Fatal(err)
	}
	gameDir, _ := mgr.Dir(inst.ID)
	if err := os.MkdirAll(filepath.Join(gameDir, ".minecraft", "mods"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(gameDir, ".minecraft", "mods", "a.jar"), []byte("jar-bytes"), 0o644); err != nil {
		t.Fatal(err)
	}
	svc := services.NewContentService(dataRoot, mgr)
	src := filepath.Join(t.TempDir(), "source.plume.zip")
	if _, err := svc.ExportInstance(context.Background(), inst.ID, "plume", src, false, nil); err != nil {
		t.Fatal(err)
	}
	app := NewApp()
	app.ContentSvc = svc
	app.Home = &services.HomeService{Instances: mgr}
	app.OpenImport()
	if !app.ImportOpen.Peek() {
		t.Fatal("import dialog did not open")
	}
	app.PreviewImportSource(src)
	waitFor(t, func() bool { return app.Import.Peek().HasPreview || app.Import.Peek().PreviewErr != "" })
	st := app.Import.Peek()
	if !st.HasPreview || st.Preview.Format != "plume" || st.Preview.MCVersion != "1.21.4" || st.Preview.FileCount == 0 {
		t.Fatalf("preview state = %+v", st)
	}
	if st.Name != "Source" {
		t.Fatalf("name prefill = %q, want Source", st.Name)
	}
	app.SetImportName("Imported App")
	app.SubmitImport()
	waitFor(t, func() bool { return !app.Import.Peek().Busy && !app.ImportOpen.Peek() })
	after, _ := mgr.List()
	if len(after) != 2 {
		t.Fatalf("instances after import = %d, want 2", len(after))
	}
	found := false
	for _, it := range after {
		if it.Name == "Imported App" {
			found = true
		}
	}
	if !found {
		t.Fatalf("imported instance missing: %+v", after)
	}
	app.CloseImport()
	if app.Import.Peek().Open {
		t.Fatal("import dialog did not close")
	}
}

func TestImportDialogPreviewError(t *testing.T) {
	dataRoot := t.TempDir()
	mgr := instances.NewManager(dataRoot, instances.LauncherDefaults{})
	svc := services.NewContentService(dataRoot, mgr)
	app := NewApp()
	app.ContentSvc = svc
	app.OpenImport()
	app.PreviewImportSource(filepath.Join(t.TempDir(), "missing.zip"))
	waitFor(t, func() bool { return app.Import.Peek().PreviewErr != "" })
	if app.Import.Peek().HasPreview || app.Import.Peek().PreviewErr == "" {
		t.Fatalf("state = %+v", app.Import.Peek())
	}
	app.CloseImport()
	if app.ImportOpen.Peek() {
		t.Fatal("close should work while not busy")
	}
}

func TestExportDialogFormatAndSubmit(t *testing.T) {
	dataRoot := t.TempDir()
	mgr := instances.NewManager(dataRoot, instances.LauncherDefaults{})
	inst, err := mgr.CreateWithLoaderVersion("Export Me", "1.21.4", instances.LoaderFabric, "0.20.1")
	if err != nil {
		t.Fatal(err)
	}
	svc := services.NewContentService(dataRoot, mgr)
	app := NewApp()
	app.ContentSvc = svc
	app.Detail.Set(DetailState{Open: true, ID: inst.ID, Name: "Export Me"})
	app.OpenExport()
	st := app.Export.Peek()
	if !st.Open || st.Format != "plume" || !strings.HasSuffix(st.Destination, ".plume.zip") {
		t.Fatalf("open export state = %+v", st)
	}
	app.SetExportFormat("mrpack")
	if !strings.HasSuffix(app.Export.Peek().Destination, ".mrpack") {
		t.Fatalf("mrpack ext missing: %q", app.Export.Peek().Destination)
	}
	app.SetExportFormat("prism")
	if !strings.HasSuffix(app.Export.Peek().Destination, ".zip") {
		t.Fatalf("prism ext missing: %q", app.Export.Peek().Destination)
	}
	dest := filepath.Join(t.TempDir(), "manual.plume.zip")
	app.SetExportFormat("plume")
	app.SetExportDestination(dest)
	app.SetExportIncludeWorlds(true)
	app.SubmitExport()
	waitFor(t, func() bool {
		return !app.Export.Peek().Busy && (app.Export.Peek().Result != "" || app.Export.Peek().Error != "")
	})
	st = app.Export.Peek()
	if st.Error != "" || st.Result != dest {
		t.Fatalf("export state = %+v", st)
	}
	if _, err := os.Stat(dest); err != nil {
		t.Fatalf("export file missing: %v", err)
	}
	app.CloseExport()
	if app.ExportOpen.Peek() {
		t.Fatal("export dialog should close")
	}
}

func TestExportDialogFailureShowsError(t *testing.T) {
	dataRoot := t.TempDir()
	mgr := instances.NewManager(dataRoot, instances.LauncherDefaults{})
	svc := services.NewContentService(dataRoot, mgr)
	app := NewApp()
	app.ContentSvc = svc
	app.Export.Set(ExportState{Open: true, InstanceID: "missing", Format: "plume", Destination: filepath.Join(t.TempDir(), "x.zip")})
	app.SubmitExport()
	waitFor(t, func() bool { return !app.Export.Peek().Busy && app.Export.Peek().Error != "" })
	if app.Export.Peek().Result != "" {
		t.Fatalf("unexpected result: %+v", app.Export.Peek())
	}
	app.CloseExport()
	if app.ExportOpen.Peek() {
		t.Fatal("export dialog should close after failure")
	}
}

func TestImportJobSurvivesDialogCloseAndCountsActivity(t *testing.T) {
	app := NewApp()
	app.OpenImport()
	app.ImportJob.Set(ImportJobState{Active: true, SourcePath: "/tmp/big.mrpack", SourceName: "big.mrpack", Format: "mrpack", InstanceName: "Big", Done: 25 << 20, Total: 100 << 20})
	app.CloseImport()
	if app.ImportOpen.Peek() {
		t.Fatal("dialog should close")
	}
	if !app.ImportJob.Peek().Active {
		t.Fatal("closing the dialog must not cancel the background import")
	}
	if !app.HasBusyWork() {
		t.Fatal("background import must count as busy work")
	}
	if app.ActivityCount() == 0 {
		t.Fatal("background import must count toward activity badge")
	}
	cancelled := false
	app.transferCancel = func() { cancelled = true }
	app.CancelImport()
	if !cancelled {
		t.Fatal("CancelImport must invoke the operation cancel")
	}
}

func TestImportFailureStaysInJobErrorUntilCleared(t *testing.T) {
	app := NewApp()
	app.ImportJob.Set(ImportJobState{Active: false, SourceName: "bad.zip", Error: "broken archive"})
	if app.HasBusyWork() {
		t.Fatal("failed import must not count as busy")
	}
	app.ClearImportError()
	if app.ImportJob.Peek().Error != "" {
		t.Fatal("ClearImportError must clear job error")
	}
}
