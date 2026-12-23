package settings

import (
	"testing"
	"time"

	"plumelauncher/internal/instances"
	"plumelauncher/internal/services"
	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func TestSettingsEnterSaves(t *testing.T) {
	root := t.TempDir()
	sys := &services.SystemService{DataRoot: root, Defaults: instances.DefaultLauncherDefaults()}
	a := appmodel.NewApp()
	a.System = sys
	var ctx *ui.Context
	tt := ui.NewTester(func() { ctx = ui.Current(); Sheet(a) }, 1024, 900)
	a.Post = func(fn func()) { ctx.Post(fn) }
	a.OpenSettings()
	a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.DefaultMinRamMB = "4096" })
	tt.Frame()
	tt.Scroll(ui.Point{X: 600, Y: 500}, 0, 400)
	tt.Frame()
	if err := tt.Click("Min RAM (MB)"); err != nil {
		t.Fatalf("focus field: %v texts=%q", err, tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		tt.Frame()
		st := a.Settings.Peek()
		if sys.GetSettings().DefaultMinRamMB == 4096 && !st.JavaScanning && st.Busy == "" {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if sys.GetSettings().DefaultMinRamMB != 4096 {
		t.Fatalf("Enter must save settings: DefaultMinRamMB=%d dirty=%v", sys.GetSettings().DefaultMinRamMB, appmodel.SettingsDirty(a.Settings.Peek()))
	}
}
