package services

import (
	"testing"
	"time"

	"plumelauncher/internal/instances"
)

type recordingSink struct{ events []Event }

func (s *recordingSink) Emit(e Event) { s.events = append(s.events, e) }

func TestTransitionInstanceStateEmitsTypedEventToSink(t *testing.T) {
	mgr := instances.NewManager(t.TempDir(), instances.DefaultLauncherDefaults())
	inst, err := mgr.Create("Seam", "1.21.4", instances.LoaderVanilla)
	if err != nil {
		t.Fatal(err)
	}
	sink := &recordingSink{}
	if err := transitionInstanceState(sink, mgr, inst.ID, instances.StatePlanning, "dl-1"); err != nil {
		t.Fatal(err)
	}
	if len(sink.events) != 1 {
		t.Fatalf("events = %d, want 1", len(sink.events))
	}
	ev := sink.events[0]
	if ev.Name != EventInstanceState {
		t.Fatalf("name = %q, want %q", ev.Name, EventInstanceState)
	}
	payload, ok := ev.Data.(InstanceStateEvent)
	if !ok {
		t.Fatalf("payload type %T, want InstanceStateEvent", ev.Data)
	}
	if payload.InstanceID != inst.ID || payload.NewState != string(instances.StatePlanning) || payload.OperationID != "dl-1" {
		t.Fatalf("payload = %+v", payload)
	}

	if err := transitionInstanceState(nil, mgr, inst.ID, instances.StateVerifying, "dl-1"); err != nil {
		t.Fatal(err)
	}
	if len(sink.events) != 1 {
		t.Fatalf("nil sink must drop events, got %d", len(sink.events))
	}
}

func TestEventFuncSinkReceivesJavaAndLogShapes(t *testing.T) {
	var got []Event
	sink := eventFunc(func(e Event) { got = append(got, e) })
	emit(sink, EventLogLine, LogLineEvent{Level: "info", Message: "hello", InstanceID: "i1"})
	emit(sink, EventJavaDownloadProgress, JavaDownloadProgressEvent{Major: 21, Status: "downloading"})
	if len(got) != 2 {
		t.Fatalf("events = %d, want 2", len(got))
	}
	if got[0].Name != EventLogLine || got[1].Name != EventJavaDownloadProgress {
		t.Fatalf("names = %q, %q", got[0].Name, got[1].Name)
	}
	if _, ok := got[1].Data.(JavaDownloadProgressEvent); !ok {
		t.Fatalf("java payload type %T", got[1].Data)
	}
	_ = time.Second
}
