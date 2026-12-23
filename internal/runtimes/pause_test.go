package runtimes

import (
	"context"
	"io"
	"strings"
	"testing"
	"time"
)

func TestJavaDownloadPauseResumeGate(t *testing.T) {
	d := NewJavaDownloader(t.TempDir())
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	op := &downloadOp{ctx: ctx, cancel: cancel, major: 21}
	d.mu.Lock()
	d.active[21] = op
	d.mu.Unlock()
	defer func() {
		d.mu.Lock()
		delete(d.active, 21)
		d.mu.Unlock()
	}()

	type progress struct {
		status string
	}
	var events []progress
	op.emitFn = func(name string, data any) {
		if ev, ok := data.(JavaDownloadProgressEvent); ok {
			events = append(events, progress{status: ev.Status})
		}
	}
	op.totalBytes = 100

	if err := d.Pause(21); err != nil {
		t.Fatal(err)
	}
	if !d.IsPaused(21) {
		t.Fatal("download must report paused")
	}
	if len(events) == 0 || events[len(events)-1].status != "paused" {
		t.Fatalf("pause must emit paused progress, got %+v", events)
	}

	gate := &pauseGateReader{ReadCloser: io.NopCloser(strings.NewReader("hello")), op: op}
	done := make(chan error, 1)
	go func() {
		buf := make([]byte, 5)
		_, err := io.ReadFull(gate, buf)
		done <- err
	}()
	select {
	case <-done:
		t.Fatal("read must block while paused")
	case <-time.After(120 * time.Millisecond):
	}
	if err := d.Resume(21); err != nil {
		t.Fatal(err)
	}
	if d.IsPaused(21) {
		t.Fatal("download must report resumed")
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("read after resume: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("read must complete after resume")
	}
	if err := d.Pause(99); err == nil {
		t.Fatal("pausing an unknown download must error")
	}
}
