package library

import (
	"testing"
	"time"

	"plumelauncher/internal/instances"
	"plumelauncher/internal/services"
	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func TestCardActionsByState(t *testing.T) {
	a := appmodel.NewApp()
	a.SetInstances([]instances.Instance{
		{ID: "ready", Name: "Ready One", MCVersion: "1.21", Loader: instances.LoaderVanilla, State: instances.StateReady, CreatedAt: time.Now()},
		{ID: "off", Name: "Off One", MCVersion: "1.21", Loader: instances.LoaderFabric, State: instances.StateNotInstalled, CreatedAt: time.Now()},
		{ID: "run", Name: "Run One", MCVersion: "1.21", Loader: instances.LoaderQuilt, State: instances.StateRunning, CreatedAt: time.Now()},
		{ID: "fail", Name: "Fail One", MCVersion: "1.21", Loader: instances.LoaderVanilla, State: instances.StateFailed, CreatedAt: time.Now()},
	})
	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	for _, want := range []string{"Play Ready One", "Install Off One", "Stop Run One", "Retry Fail One"} {
		if _, ok := tt.Find(want); !ok {
			t.Errorf("action %q missing, texts %q", want, tt.Texts())
		}
	}
	if tt.HasText("Repair Fail One") {
		t.Fatal("separate Repair button must be merged into Play/Retry")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestCancelVisibleWhileDownloadingAndProgressShown(t *testing.T) {
	a := appmodel.NewApp()
	a.SetInstances([]instances.Instance{
		{ID: "dl", Name: "Downloading One", MCVersion: "1.21", Loader: instances.LoaderVanilla, State: instances.StateReady, CreatedAt: time.Now()},
	})
	a.Store.Update(func(m *appmodel.Model) { m.States["dl"] = string(instances.StateDownloading) })
	a.Store.Update(func(m *appmodel.Model) {
		m.Downloads["dl"] = services.DownloadProgressEvent{InstanceID: "dl", Status: "downloading", FileProgress: 3, TotalFiles: 10}
	})
	tt := ui.NewTester(func() { View(a) }, 1600, 900)
	if _, ok := tt.Find("Cancel Downloading One"); !ok {
		t.Errorf("cancel missing, texts %q", tt.Texts())
	}
	if !tt.HasText("3/10") {
		t.Errorf("progress missing, texts %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
