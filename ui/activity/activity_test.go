package activity

import (
	"testing"
	"time"

	"plumelauncher/internal/instances"
	"plumelauncher/internal/services"
	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func TestPanelShowsDownloadLaunchAndLogs(t *testing.T) {
	a := appmodel.NewApp()
	a.SetActivity(func(v *appmodel.Activity) { v.PanelOpen = true })
	a.Apply(services.Event{Name: services.EventDownloadProgress, Data: services.DownloadProgressEvent{InstanceID: "i1", Status: "downloading", FileProgress: 2, TotalFiles: 5, ByteProgress: 10 << 20, TotalBytes: 40 << 20, Speed: 2048}})
	a.Apply(services.Event{Name: services.EventLaunchState, Data: services.LaunchStateEvent{InstanceID: "i1", State: "running"}})
	a.Apply(services.Event{Name: services.EventLogLine, Data: services.LogLineEvent{Level: "info", Message: "hello log"}})
	tt := ui.NewTester(func() { View(a) }, 500, 440)
	for _, want := range []string{"Activity", "Console", "Downloads", "hello log"} {
		if !tt.HasText(want) {
			t.Errorf("console tab missing %q, texts %q", want, tt.Texts())
		}
	}
	if err := tt.Click("Downloads"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	for _, want := range []string{"Installing files", "2/5 files", "10 MB / 40 MB", "Minecraft is running", "Cancel download", "Stop Minecraft"} {
		if !tt.HasText(want) {
			t.Errorf("downloads tab missing %q, texts %q", want, tt.Texts())
		}
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestPanelTabsClearCopyAndClose(t *testing.T) {
	a := appmodel.NewApp()
	a.SetActivity(func(v *appmodel.Activity) { v.PanelOpen = true })
	a.Apply(services.Event{Name: services.EventLogLine, Data: services.LogLineEvent{Level: "info", Message: "line one"}})
	a.Apply(services.Event{Name: services.EventJavaDownloadProgress, Data: services.JavaDownloadProgressEvent{Major: 21, Status: "extracting", BytesRead: 1, TotalBytes: 2}})
	tt := ui.NewTester(func() { View(a) }, 500, 440)
	if err := tt.Click("Copy console"); err != nil {
		t.Fatal(err)
	}
	if got := tt.Clipboard(); got != "line one\n" {
		t.Errorf("clipboard = %q", got)
	}
	if err := tt.Click("Clear console"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("No console output.") {
		t.Errorf("clear failed, texts %q", tt.Texts())
	}
	// New logs after clearing must render with fresh keys.
	a.Apply(services.Event{Name: services.EventLogLine, Data: services.LogLineEvent{Level: "info", Message: "line two"}})
	tt.Frame()
	if !tt.HasText("line two") || tt.HasText("line one") {
		t.Errorf("append after clear failed, texts %q", tt.Texts())
	}
	if err := tt.Click("Downloads"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	for _, want := range []string{"Java 21", "Extracting files", "50%"} {
		if !tt.HasText(want) {
			t.Errorf("downloads tab missing %q, texts %q", want, tt.Texts())
		}
	}
	if err := tt.Click("Close activity panel"); err != nil {
		t.Fatal(err)
	}
	if a.Activity.Peek().PanelOpen {
		t.Error("panel must close")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestDownloadsShowsEveryJavaDownload(t *testing.T) {
	a := appmodel.NewApp()
	a.SetActivity(func(v *appmodel.Activity) { v.PanelOpen = true; v.Tab = 1 })
	a.Apply(services.Event{Name: services.EventJavaDownloadProgress, Data: services.JavaDownloadProgressEvent{Major: 25, Status: "downloading", BytesRead: 25 << 20, TotalBytes: 100 << 20}})
	a.Apply(services.Event{Name: services.EventJavaDownloadProgress, Data: services.JavaDownloadProgressEvent{Major: 21, Status: "paused", BytesRead: 10 << 20, TotalBytes: 50 << 20}})
	tt := ui.NewTester(func() { View(a) }, 500, 440)
	tt.Frame()
	for _, want := range []string{"Java 25", "25%", "Pause Java 25", "Java 21", "20%", "Resume Java 21"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q, texts %q", want, tt.Texts())
		}
	}
	a.Store.Update(func(m *appmodel.Model) {
		ev := m.JavaDownloads[25]
		ev.Status = "completed"
		m.JavaDownloads[25] = ev
	})
	tt.Frame()
	if !tt.HasText("Installed") || !tt.HasText("Ready to use in Settings.") {
		t.Errorf("completed state missing, texts %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestDownloadsEmptyState(t *testing.T) {
	a := appmodel.NewApp()
	a.SetActivity(func(v *appmodel.Activity) { v.PanelOpen = true; v.Tab = 1 })
	tt := ui.NewTester(func() { View(a) }, 500, 440)
	tt.Frame()
	if !tt.HasText("Nothing downloading right now.") {
		t.Errorf("empty state missing, texts %q", tt.Texts())
	}
}

func TestDownloadAndLaunchCardsNameTheirInstance(t *testing.T) {
	a := appmodel.NewApp()
	a.SetInstances([]instances.Instance{
		{ID: "i1", Name: "twuir", MCVersion: "1.10.2", Loader: instances.LoaderVanilla, State: instances.StateReady},
	})
	a.SetActivity(func(v *appmodel.Activity) { v.PanelOpen = true; v.Tab = 1 })
	a.Apply(services.Event{Name: services.EventDownloadProgress, Data: services.DownloadProgressEvent{InstanceID: "i1", Status: "downloading", FileProgress: 1, TotalFiles: 2}})
	a.Apply(services.Event{Name: services.EventLaunchState, Data: services.LaunchStateEvent{InstanceID: "i1", State: "preparing"}})
	tt := ui.NewTester(func() { View(a) }, 500, 440)
	tt.Frame()
	for _, want := range []string{"Installing files", "twuir · 1.10.2", "Preparing Minecraft"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q, texts %q", want, tt.Texts())
		}
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestCancelDownloadDoesNotPanicAndClearsStaleCard(t *testing.T) {
	a := appmodel.NewApp()
	a.Home = &services.HomeService{Registry: instances.NewRegistry(), Instances: instances.NewManager(t.TempDir(), instances.DefaultLauncherDefaults())}
	a.SetActivity(func(v *appmodel.Activity) { v.PanelOpen = true; v.Tab = 1 })
	a.Apply(services.Event{Name: services.EventDownloadProgress, Data: services.DownloadProgressEvent{InstanceID: "i1", Status: "downloading", FileProgress: 1, TotalFiles: 10}})
	tt := ui.NewTester(func() { View(a) }, 500, 440)
	tt.Frame()
	if err := tt.Click("Cancel download"); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		tt.Frame()
		if a.Activity.Peek().Download == nil {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	tt.Frame()
	if a.Activity.Peek().Download != nil {
		t.Fatal("stale download card must clear after cancel on a finished task")
	}
	if tt.HasText("Installing files") || tt.HasText("Cancel download") {
		t.Errorf("download card must disappear, texts %q", tt.Texts())
	}
}

func TestPackInstallCardShowsProgressAndCancel(t *testing.T) {
	a := appmodel.NewApp()
	a.SetActivity(func(v *appmodel.Activity) { v.PanelOpen = true; v.Tab = 1 })
	a.PackInstall.Set(appmodel.PackInstallState{Active: true, PackTitle: "Demo Pack", Version: "1.0", InstanceName: "My Pack", Done: 25 << 20, Total: 100 << 20})
	tt := ui.NewTester(func() { View(a) }, 500, 440)
	tt.Frame()
	for _, want := range []string{"Installing modpack", "Demo Pack · 1.0 → My Pack", "25.0 MB / 100.0 MB"} {
		if !tt.HasText(want) {
			t.Errorf("activity missing %q, texts %q", want, tt.Texts())
		}
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestImportCardShowsBackgroundProgressAndCancel(t *testing.T) {
	a := appmodel.NewApp()
	a.SetActivity(func(v *appmodel.Activity) { v.PanelOpen = true; v.Tab = 1 })
	a.ImportJob.Set(appmodel.ImportJobState{Active: true, SourceName: "big.mrpack", InstanceName: "Big Pack", Done: 25 << 20, Total: 100 << 20})
	a.ImportOpen.Set(true)
	tt := ui.NewTester(func() { View(a) }, 500, 440)
	tt.Frame()
	for _, want := range []string{"Importing instance", "big.mrpack → Big Pack", "25.0 MB / 100.0 MB", "Cancel import"} {
		if !tt.HasText(want) {
			t.Fatalf("activity missing %q, texts=%q", want, tt.Texts())
		}
	}
	// Closing the modal leaves the Activity card intact.
	a.CloseImport()
	tt.Frame()
	if !tt.HasText("Importing instance") {
		t.Fatalf("background import card vanished after modal close, texts=%q", tt.Texts())
	}
	if err := tt.Click("Cancel import"); err != nil {
		t.Fatalf("click cancel import: %v", err)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestImportCardShowsErrorWithDismiss(t *testing.T) {
	a := appmodel.NewApp()
	a.SetActivity(func(v *appmodel.Activity) { v.PanelOpen = true; v.Tab = 1 })
	a.ImportJob.Set(appmodel.ImportJobState{Active: false, SourceName: "bad.mrpack", InstanceName: "Bad", Error: "This source cannot be imported"})
	tt := ui.NewTester(func() { View(a) }, 500, 440)
	tt.Frame()
	for _, want := range []string{"Import failed", "bad.mrpack → Bad", "This source cannot be imported", "Dismiss import error"} {
		if !tt.HasText(want) {
			t.Fatalf("activity missing %q, texts=%q", want, tt.Texts())
		}
	}
	if err := tt.Click("Dismiss import error"); err != nil {
		t.Fatalf("dismiss: %v", err)
	}
	tt.Frame()
	if a.ImportJob.Peek().Error != "" {
		t.Fatal("dismiss did not clear error")
	}
}

func TestDownloadCardShowsFinalizingPhase(t *testing.T) {
	a := appmodel.NewApp()
	a.SetActivity(func(v *appmodel.Activity) { v.PanelOpen = true })
	a.Apply(services.Event{Name: services.EventDownloadProgress, Data: services.DownloadProgressEvent{
		InstanceID: "i1", Status: "verifying", FileProgress: 425, TotalFiles: 425,
		ByteProgress: 265 << 20, TotalBytes: 265 << 20,
	}})
	tt := ui.NewTester(func() { View(a) }, 500, 440)
	if err := tt.Click("Downloads"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Finalizing install") || tt.HasText("Installing files") || tt.HasText("Cancel download") {
		t.Fatalf("verifying card wrong, texts %q", tt.Texts())
	}
	if !tt.HasText("425/425 files") {
		t.Fatalf("progress missing, texts %q", tt.Texts())
	}
}
