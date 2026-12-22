package settings

import (
	"testing"

	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func TestSettingsSheetTabsAndMotion(t *testing.T) {
	a := appmodel.NewApp()
	a.OpenSettings()
	tt := ui.NewTester(func() { Sheet(a) }, 1024, 640)
	if !tt.HasText("Settings") || !tt.HasText("GLOBAL INSTANCES") {
		t.Fatalf("general tab missing, texts %q", tt.Texts())
	}
	for _, tab := range []string{"Java", "Data", "About"} {
		if err := tt.Click(tab); err != nil {
			t.Fatalf("click %s: %v", tab, err)
		}
	}
	if !tt.HasText("Plume Launcher") || !tt.HasText("v1.2.0") {
		t.Errorf("about tab missing, texts %q", tt.Texts())
	}
	if err := tt.Click("General"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Reduce motion"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Reduced"); err != nil {
		t.Fatal(err)
	}
	if a.Settings.Peek().MotionMode != "reduced" {
		t.Errorf("motion mode = %q, want reduced", a.Settings.Peek().MotionMode)
	}
	if !tt.HasText("Unsaved changes") {
		t.Errorf("dirty label missing, texts %q", tt.Texts())
	}
	if err := tt.Click("Close settings"); err != nil {
		t.Fatal(err)
	}
	if !a.SettingsDiscardOpen.Peek() || !tt.HasText("Discard unsaved settings?") {
		t.Errorf("discard alert missing, texts %q", tt.Texts())
	}
	if err := tt.Click("Discard"); err != nil {
		t.Fatal(err)
	}
	if a.SettingsOpen.Peek() {
		t.Error("settings must close after discard")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestSettingsDataTabShowsNotice(t *testing.T) {
	a := appmodel.NewApp()
	a.OpenSettings()
	a.SetSettingsTab(2)
	tt := ui.NewTester(func() { Sheet(a) }, 1024, 640)
	if !tt.HasText("DATA ROOT") || !tt.HasText("Open data folder") || !tt.HasText("Open logs") {
		t.Errorf("data tab missing, texts %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestSettingsNewControlsPresent(t *testing.T) {
	a := appmodel.NewApp()
	a.OpenSettings()
	tt := ui.NewTester(func() { Sheet(a) }, 1024, 1400)
	if !tt.HasText("Close action") {
		t.Errorf("close action missing, texts %q", tt.Texts())
	}
	for _, want := range []string{"Show activity in Discord", "Instance name", "Minecraft version", "Mod loader (Fabric/Quilt)", "Elapsed time", "Server address", "Server port", "PREVIEW", "Presence is off, so nothing is shown on Discord."} {
		if !tt.HasText(want) {
			t.Errorf("discord control %q missing", want)
		}
	}
	// the label toggles its switch; check state through the model
	a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.DiscordPresenceEnabled = true })
	tt.Frame()
	if !a.Settings.Peek().Draft.DiscordPresenceEnabled {
		t.Errorf("draft toggle failed")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
	if err := tt.Click("Java"); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"JAVA RUNTIMES", "Rescan", "DOWNLOAD JDK (TEMURIN)", "Download Java 25", "Download Java 21", "Download Java 17", "Download Java 8", "JVM", "Default JVM arguments", "Wrapper command"} {
		if !tt.HasText(want) {
			t.Errorf("java tab %q missing, texts %q", want, tt.Texts())
		}
	}
	if err := tt.Click("Data"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Path") || !tt.HasText("Save (applies after restart)") {
		t.Errorf("data tab labels missing")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestSettingsDiscordSwitchClickableAfterScroll(t *testing.T) {
	a := appmodel.NewApp()
	a.OpenSettings()
	tt := ui.NewTester(func() { Sheet(a) }, 1024, 900)
	tt.Scroll(ui.Point{X: 600, Y: 400}, 0, 600)
	tt.Frame()
	if err := tt.Click("Show activity in Discord"); err != nil {
		t.Fatalf("switch label not clickable after scroll: %v", err)
	}
	if !a.Settings.Peek().Draft.DiscordPresenceEnabled {
		t.Fatal("switch did not toggle")
	}
	tt.Scroll(ui.Point{X: 600, Y: 400}, 0, 600)
	tt.Frame()
	// Server port stays disabled until Server address is on.
	_ = tt.Click("Server port")
	if !a.Settings.Peek().Draft.DiscordShowServerPort {
		t.Fatal("server port must stay unchanged while server address is off")
	}
	if err := tt.Click("Server address"); err != nil {
		t.Fatalf("server address not clickable: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Server port"); err != nil {
		t.Fatalf("server port not clickable after enabling server: %v", err)
	}
	if a.Settings.Peek().Draft.DiscordShowServerPort {
		t.Fatal("server port should toggle off")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
