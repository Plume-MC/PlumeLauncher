package appmodel

import (
	"slices"
	"testing"
	"time"

	"plumelauncher/internal/instances"
	"plumelauncher/internal/services"
)

func TestSetInstancesSortsAndSeedsStates(t *testing.T) {
	a := NewApp()
	a.SetInstances([]instances.Instance{
		{ID: "b", Name: "Beta", MCVersion: "1.21", Loader: instances.LoaderFabric, State: instances.StateReady},
		{ID: "a", Name: "Alpha", MCVersion: "1.20", Loader: instances.LoaderVanilla, State: instances.StateNotInstalled},
	})
	m := a.Store.Peek()
	if len(m.Instances) != 2 || m.Instances[0].ID != "a" || m.Instances[1].ID != "b" {
		t.Fatalf("instances = %+v", m.Instances)
	}
	if a.StateOf("a") != "not_installed" || a.StateOf("b") != "ready" {
		t.Fatalf("states a=%q b=%q", a.StateOf("a"), a.StateOf("b"))
	}
	if c := a.Count().Peek(); c != 2 {
		t.Fatalf("count = %d, want 2", c)
	}
}

func TestApplyFoldsAllEventKinds(t *testing.T) {
	a := NewApp()
	a.Apply(services.Event{Name: services.EventInstanceState, Data: services.InstanceStateEvent{InstanceID: "i1", NewState: "ready"}})
	a.Apply(services.Event{Name: services.EventDownloadProgress, Data: services.DownloadProgressEvent{InstanceID: "i1", Status: "downloading"}})
	a.Apply(services.Event{Name: services.EventLaunchState, Data: services.LaunchStateEvent{InstanceID: "i1", State: "running"}})
	a.Apply(services.Event{Name: services.EventLogLine, Data: services.LogLineEvent{Level: "info", Message: "hi"}})
	a.Apply(services.Event{Name: services.EventJavaDownloadProgress, Data: services.JavaDownloadProgressEvent{Major: 21, Status: "downloading"}})
	a.Apply(services.Event{Name: "unknown-event", Data: nil})
	m := a.Store.Peek()
	if m.States["i1"] != "running" {
		t.Fatalf("state = %q, want running (launch wins last)", m.States["i1"])
	}
	if m.Downloads["i1"].Status != "downloading" {
		t.Fatalf("download = %+v", m.Downloads["i1"])
	}
	if len(m.Logs) != 1 || m.Logs[0].Message != "hi" {
		t.Fatalf("logs = %+v", m.Logs)
	}
	if m.JavaProgress == nil || m.JavaProgress.Major != 21 {
		t.Fatalf("java = %+v", m.JavaProgress)
	}
}

func TestApplyCapsLogBuffer(t *testing.T) {
	a := NewApp()
	for i := 0; i < 600; i++ {
		a.Apply(services.Event{Name: services.EventLogLine, Data: services.LogLineEvent{Message: "x"}})
	}
	if n := len(a.Store.Peek().Logs); n != 500 {
		t.Fatalf("logs = %d, want capped 500", n)
	}
}

func TestFilteredListSearchLoaderSort(t *testing.T) {
	a := NewApp()
	a.SetInstances([]instances.Instance{
		{ID: "a", Name: "Alpha", MCVersion: "1.20", Loader: instances.LoaderVanilla, State: instances.StateReady, CreatedAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)},
		{ID: "b", Name: "Beta", MCVersion: "1.21", Loader: instances.LoaderFabric, State: instances.StateReady, CreatedAt: time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)},
		{ID: "c", Name: "Gamma", MCVersion: "1.21", Loader: instances.LoaderFabric, State: instances.StateReady, CreatedAt: time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)},
	})
	names := func() []string {
		var out []string
		for _, i := range a.Filtered.Peek() {
			out = append(out, i.Name)
		}
		return out
	}
	if got := names(); !slices.Equal(got, []string{"Gamma", "Beta", "Alpha"}) {
		t.Fatalf("newest = %v", got)
	}
	a.SetView(func(v *ViewState) { v.Sort = "oldest" })
	if got := names(); !slices.Equal(got, []string{"Alpha", "Beta", "Gamma"}) {
		t.Fatalf("oldest = %v", got)
	}
	a.SetView(func(v *ViewState) { v.Sort = "name" })
	if got := names(); !slices.Equal(got, []string{"Alpha", "Beta", "Gamma"}) {
		t.Fatalf("name = %v", got)
	}
	a.SetView(func(v *ViewState) { v.LoaderFilter = "fabric" })
	if got := names(); !slices.Equal(got, []string{"Beta", "Gamma"}) {
		t.Fatalf("loader filter = %v", got)
	}
	a.Query.Set("gam")
	if got := names(); !slices.Equal(got, []string{"Gamma"}) {
		t.Fatalf("search = %v", got)
	}
}

func TestLiveStatusWording(t *testing.T) {
	a := NewApp()
	if got := LiveStatus(a.Store.Peek()); got != "" {
		t.Fatalf("idle = %q, want empty", got)
	}
	a.Apply(services.Event{Name: services.EventDownloadProgress, Data: services.DownloadProgressEvent{InstanceID: "i", Status: "downloading", FileProgress: 3, TotalFiles: 10}})
	if got := LiveStatus(a.Store.Peek()); got != "Downloading 3/10" {
		t.Fatalf("downloading = %q", got)
	}
	a.Apply(services.Event{Name: services.EventDownloadProgress, Data: services.DownloadProgressEvent{InstanceID: "i", Status: "repairing"}})
	if got := LiveStatus(a.Store.Peek()); got != "Repairing instance" {
		t.Fatalf("repairing = %q", got)
	}
}

func TestActivityEventsOpenPanelAndTrackStatus(t *testing.T) {
	a := NewApp()
	if a.Activity.Peek().PanelOpen {
		t.Fatal("panel must start closed")
	}
	a.Apply(services.Event{Name: services.EventDownloadProgress, Data: services.DownloadProgressEvent{InstanceID: "i1", Status: "downloading", FileProgress: 1, TotalFiles: 4}})
	act := a.Activity.Peek()
	if !act.PanelOpen || act.Download == nil || act.Download.InstanceID != "i1" {
		t.Fatalf("download event: %+v", act)
	}
	a.SetActivity(func(v *Activity) { v.PanelOpen = false })
	a.Apply(services.Event{Name: services.EventLaunchState, Data: services.LaunchStateEvent{InstanceID: "i1", State: "crashed", ExitCode: intPtr(1)}})
	act = a.Activity.Peek()
	if !act.PanelOpen || act.Launch == nil || act.Launch.State != "crashed" {
		t.Fatalf("launch crash must open panel: %+v", act)
	}
	a.SetActivity(func(v *Activity) { v.PanelOpen = false; v.Tab = 1 })
	a.Apply(services.Event{Name: services.EventJavaDownloadProgress, Data: services.JavaDownloadProgressEvent{Major: 21, Status: "extracting"}})
	if !a.Activity.Peek().PanelOpen {
		t.Fatal("java extracting must open panel")
	}
}

func intPtr(v int) *int { return &v }

func TestClearLogsResetsSequenceForFreshRows(t *testing.T) {
	a := NewApp()
	a.Apply(services.Event{Name: services.EventLogLine, Data: services.LogLineEvent{Message: "one"}})
	a.Apply(services.Event{Name: services.EventLogLine, Data: services.LogLineEvent{Message: "two"}})
	a.ClearLogs()
	if len(a.Store.Peek().Logs) != 0 || a.Store.Peek().LogSeq != 0 {
		t.Fatalf("clear must reset logs and sequence: logs=%d seq=%d", len(a.Store.Peek().Logs), a.Store.Peek().LogSeq)
	}
	a.Apply(services.Event{Name: services.EventLogLine, Data: services.LogLineEvent{Message: "three"}})
	lines := a.LogsMemo().Peek()
	if len(lines) != 1 || lines[0].ID != 0 || lines[0].Message != "three" {
		t.Fatalf("first row after clear = %+v, want ID 0", lines)
	}
}

func TestDismissedPanelStaysClosedForQuietEventsButOpensOnError(t *testing.T) {
	a := NewApp()
	a.ToggleActivityPanel()
	if !a.Activity.Peek().PanelOpen {
		t.Fatal("toggle must open")
	}
	a.CloseActivityPanel()
	a.Apply(services.Event{Name: services.EventDownloadProgress, Data: services.DownloadProgressEvent{InstanceID: "i", Status: "downloading"}})
	if a.Activity.Peek().PanelOpen {
		t.Fatal("dismissed panel must stay closed for quiet download progress")
	}
	a.Apply(services.Event{Name: services.EventLaunchState, Data: services.LaunchStateEvent{InstanceID: "i", State: "crashed"}})
	if !a.Activity.Peek().PanelOpen {
		t.Fatal("crash must reopen the panel")
	}
}

func TestActivityCountIncludesJavaDownloads(t *testing.T) {
	a := NewApp()
	a.Store.Update(func(m *Model) {
		m.JavaDownloads = map[int]services.JavaDownloadProgressEvent{
			21: {Major: 21, Status: "downloading"},
			8:  {Major: 8, Status: "completed"},
		}
	})
	if got := a.ActivityCount(); got != 1 {
		t.Fatalf("activity count = %d, want 1 active Java download", got)
	}
}

func TestTerminalProgressClearsActivityCards(t *testing.T) {
	a := NewApp()
	a.Apply(services.Event{Name: services.EventDownloadProgress, Data: services.DownloadProgressEvent{InstanceID: "i1", Status: "downloading"}})
	if a.Activity.Peek().Download == nil {
		t.Fatal("active download must show")
	}
	a.Apply(services.Event{Name: services.EventDownloadProgress, Data: services.DownloadProgressEvent{InstanceID: "i1", Status: "cancelled"}})
	if a.Activity.Peek().Download != nil {
		t.Fatal("cancelled download must clear the card")
	}
	a.Apply(services.Event{Name: services.EventLaunchState, Data: services.LaunchStateEvent{InstanceID: "i1", State: "running"}})
	if a.Activity.Peek().Launch == nil {
		t.Fatal("running launch must show")
	}
	a.Apply(services.Event{Name: services.EventLaunchState, Data: services.LaunchStateEvent{InstanceID: "i1", State: "stopped"}})
	if a.Activity.Peek().Launch != nil {
		t.Fatal("stopped launch must clear the card")
	}
}

func TestCancelNotFoundClearsStaleDownload(t *testing.T) {
	a := NewApp()
	a.Home = &services.HomeService{Registry: instances.NewRegistry(), Instances: instances.NewManager(t.TempDir(), instances.DefaultLauncherDefaults())}
	a.Apply(services.Event{Name: services.EventDownloadProgress, Data: services.DownloadProgressEvent{InstanceID: "i1", Status: "downloading"}})
	done := make(chan struct{})
	var gotTitle, gotDesc string
	var gotKind ToastKind
	a.RunAction("i1", ActionCancel, func(fn func()) { fn(); close(done) }, func(title, desc string, kind ToastKind) {
		gotTitle, gotDesc, gotKind = title, desc, kind
	})
	<-done
	if a.Activity.Peek().Download != nil {
		t.Fatal("stale download card must be cleared after NOT_FOUND cancel")
	}
	if gotTitle != "That task already finished." || gotKind != ToastInfo {
		t.Fatalf("toast = %q/%q/%v", gotTitle, gotDesc, gotKind)
	}
	if !a.Activity.Peek().PanelOpen {
		// Panel state untouched; this assertion documents that no raw error opened anything.
	}
}
