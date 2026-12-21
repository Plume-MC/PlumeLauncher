package appmodel

import (
	"testing"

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
