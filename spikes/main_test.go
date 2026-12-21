package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestViewShowsFixtureInstances(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "instances", "abc")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	js := []byte("{\"id\":\"abc\",\"name\":\"Fixture One\",\"mcVersion\":\"1.21.1\",\"loader\":\"fabric\",\"state\":\"ready\",\"settings\":{},\"createdAt\":\"2026-01-01T00:00:00Z\",\"updatedAt\":\"2026-01-01T00:00:00Z\"}")
	if err := os.WriteFile(filepath.Join(dir, "instance.json"), js, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PLUME_DATA_ROOT", root)

	a := newApp()
	tt := ui.NewTester(a.view, 1600, 900)
	if !tt.HasText("Fixture One") {
		t.Errorf("fixture instance not shown, texts %q", tt.Texts())
	}
	if !tt.HasText("1 instances") {
		t.Errorf("count missing, texts %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
