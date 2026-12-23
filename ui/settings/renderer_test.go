package settings

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"plumelauncher/internal/instances"
	"plumelauncher/internal/services"
	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func TestSettingsRendererChoiceSaves(t *testing.T) {
	root := t.TempDir()
	sys := &services.SystemService{DataRoot: root, Defaults: instances.DefaultLauncherDefaults()}
	a := appmodel.NewApp()
	a.System = sys
	var ctx *ui.Context
	tt := ui.NewTester(func() { ctx = ui.Current(); Sheet(a) }, 1024, 900)
	a.Post = func(fn func()) { ctx.Post(fn) }
	a.OpenSettings()
	tt.Frame()
	if !tt.HasText("Renderer") {
		t.Fatalf("renderer field missing, texts %q", tt.Texts())
	}
	if !tt.HasText("Active: auto") {
		t.Errorf("active renderer line missing, texts %q", tt.Texts())
	}
	if err := tt.Click("Renderer"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("GPU"); err != nil {
		t.Fatal(err)
	}
	if got := a.Settings.Peek().RendererMode; got != "gpu" {
		t.Fatalf("draft renderer = %q, want gpu", got)
	}
	if !appmodel.SettingsDirty(a.Settings.Peek()) {
		t.Fatal("renderer change must mark settings dirty")
	}
	if err := tt.Click("Save settings"); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		tt.Frame()
		st := a.Settings.Peek()
		if st.SavedRendererMode == "gpu" && !st.JavaScanning && st.Busy == "" {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if got := a.Settings.Peek().SavedRendererMode; got != "gpu" {
		t.Fatalf("saved renderer = %q, want gpu (busy=%q err=%q)", got, a.Settings.Peek().Busy, a.Settings.Peek().Error)
	}
	data, err := os.ReadFile(filepath.Join(root, "renderer.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"gpu"`) {
		t.Fatalf("renderer.json = %s, want gpu mode", data)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
