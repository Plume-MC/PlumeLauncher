package settings

import (
	"testing"

	"plumelauncher/internal/java"
	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func TestJavaTabListUpdatesAfterRescan(t *testing.T) {
	a := appmodel.NewApp()
	a.OpenSettings()
	a.SetSettingsTab(appmodel.SettingsTabJava)
	a.Settings.Update(func(s appmodel.SettingsState) appmodel.SettingsState {
		s.JavaList = []java.JavaInfo{{Path: "/usr/lib/jvm/java-25/bin/java", Version: "25.0.1", Major: 25, Source: "Detected"}}
		return s
	})
	tt := ui.NewTester(func() { Sheet(a) }, 1024, 1400)
	tt.Frame()
	if !tt.HasText("/usr/lib/jvm/java-25/bin/java") {
		t.Fatalf("initial java list missing, texts %q", tt.Texts())
	}
	// Simulate a rescan that finds a newly installed JDK while the Java
	// tab stays open: the list must gain the row without a tab switch.
	a.Settings.Update(func(s appmodel.SettingsState) appmodel.SettingsState {
		s.JavaList = append(s.JavaList, java.JavaInfo{Path: "/data/runtimes/java/8/bin/java", Version: "1.8.0_452", Major: 8, Source: "Managed"})
		return s
	})
	tt.Frame()
	if !tt.HasText("/data/runtimes/java/8/bin/java") {
		t.Fatalf("rescan result must render without switching tabs, texts %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
