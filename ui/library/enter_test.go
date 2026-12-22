package library

import (
	"testing"
	"time"

	"plumelauncher/internal/instances"
	"plumelauncher/internal/services"
	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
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
	a.Post = func(fn func()) { fn() }
	a.InstancesSvc = &services.InstanceService{DataRoot: root, Manager: mgr}
	a.SetInstances([]instances.Instance{*inst})
	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	if err := tt.Click("Open details for Alpha"); err != nil {
		t.Fatal(err)
	}
	a.UpdateDetailDraft(func(d *appmodel.SettingsDraft) { d.MinRamMB = "1024" })
	tt.Frame()
	if err := tt.Click("Min RAM (MB)"); err != nil {
		t.Fatalf("focus field: %v texts=%q", err, tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	waitFor(t, "detail save via Enter", func() bool { return !appmodel.DetailDirty(a.Detail.Peek()) })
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
	mgr := instances.NewManager(root, instances.DefaultLauncherDefaults())
	a := appmodel.NewApp()
	a.Post = func(fn func()) { fn() }
	a.Home = &services.HomeService{
		DataRoot:  root,
		Instances: mgr,
		Registry:  instances.NewRegistry(),
		Defaults:  instances.DefaultLauncherDefaults(),
	}
	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	if err := tt.Click("Create instance"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Name"); err != nil {
		t.Fatalf("focus name field: %v texts=%q", err, tt.Texts())
	}
	tt.Type("Baru")
	a.SetCreateVersion("1.21")
	waitFor(t, "create form submittable", func() bool {
		st := a.Create.Peek()
		return appmodel.CreateCanSubmit(st)
	})
	tt.Key(0, ui.KeyEnter)
	waitFor(t, "instance created via Enter", func() bool {
		list, err := mgr.List()
		return err == nil && len(list) == 1 && list[0].Name == "Baru"
	})
}
