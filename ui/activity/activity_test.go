package activity

import (
	"testing"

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
	for _, want := range []string{"Activity", "Installing files", "2/5 files", "10 MB / 40 MB", "Minecraft is running", "Console", "Java", "hello log"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q, texts %q", want, tt.Texts())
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
	if err := tt.Click("Java"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Java 21") || !tt.HasText("Extracting") {
		t.Errorf("java tab missing, texts %q", tt.Texts())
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
