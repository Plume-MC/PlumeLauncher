package library

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"plumelauncher/internal/instances"
	"plumelauncher/internal/services"
	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

// testPoster wires a.Post to the Tester's own post queue so goroutine
// work runs on the next Frame instead of racing the test on the global
// UI context stack. Capture the context while a view is being built.
func testPoster(a *appmodel.App, tt *ui.Tester, ctx **ui.Context) {
	a.Post = func(fn func()) { (*ctx).Post(fn) }
}

func waitFor(t *testing.T, tt *ui.Tester, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		tt.Frame()
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timeout waiting for %s", what)
}

func TestDetailEnterSavesDraft(t *testing.T) {
	root := t.TempDir()
	mgr := instances.NewManager(root, instances.DefaultLauncherDefaults())
	inst, err := mgr.Create("Alpha", "1.21", instances.LoaderVanilla)
	if err != nil {
		t.Fatal(err)
	}
	a := appmodel.NewApp()
	a.InstancesSvc = &services.InstanceService{DataRoot: root, Manager: mgr}
	a.SetInstances([]instances.Instance{*inst})
	var ctx *ui.Context
	tt := ui.NewTester(func() { ctx = ui.Current(); View(a) }, 1600, 900)
	testPoster(a, tt, &ctx)
	if err := tt.Click("Instance settings"); err != nil {
		t.Fatal(err)
	}
	a.UpdateDetailDraft(func(d *appmodel.SettingsDraft) { d.MinRamMB = "1024" })
	tt.Frame()
	if err := tt.Click("Min RAM (MB)"); err != nil {
		t.Fatalf("focus field: %v texts=%q", err, tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	waitFor(t, tt, "detail save via Enter", func() bool { return !appmodel.DetailDirty(a.Detail.Peek()) })
	got, err := mgr.Get(inst.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Settings.MinRamMB == nil || *got.Settings.MinRamMB != 1024 {
		t.Fatalf("saved MinRamMB = %v, want 1024", got.Settings.MinRamMB)
	}
}

func TestCreateEnterSubmits(t *testing.T) {
	root := t.TempDir()
	// Seed the manifest cache: the create dialog loads the version list
	// through the metadata client, and a test must not depend on the
	// network (the sandbox proxy is slow/flaky).
	if err := os.MkdirAll(filepath.Join(root, "versions"), 0o755); err != nil {
		t.Fatal(err)
	}
	manifest := `{"latest":{"release":"1.21","snapshot":"1.21"},"versions":[{"id":"1.21","type":"release","url":""}]}`
	if err := os.WriteFile(filepath.Join(root, "versions", "manifest.json"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	mgr := instances.NewManager(root, instances.DefaultLauncherDefaults())
	a := appmodel.NewApp()
	a.Home = &services.HomeService{
		DataRoot:  root,
		Instances: mgr,
		Registry:  instances.NewRegistry(),
		Defaults:  instances.DefaultLauncherDefaults(),
	}
	var ctx *ui.Context
	tt := ui.NewTester(func() { ctx = ui.Current(); View(a) }, 1600, 900)
	testPoster(a, tt, &ctx)
	if err := tt.Click("New Instance"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Name"); err != nil {
		t.Fatalf("focus name field: %v texts=%q", err, tt.Texts())
	}
	tt.Type("Baru")
	a.SetCreateVersion("1.21")
	waitFor(t, tt, "create form submittable", func() bool {
		st := a.Create.Peek()
		return appmodel.CreateCanSubmit(st)
	})
	tt.Key(0, ui.KeyEnter)
	waitFor(t, tt, "instance created via Enter", func() bool {
		list, err := mgr.List()
		return err == nil && len(list) == 1 && list[0].Name == "Baru"
	})
	waitFor(t, tt, "create refresh applied", func() bool {
		return a.Count().Get() == 1
	})
}
