package settings

import (
	"testing"

	"plumelauncher/internal/instances"
	"plumelauncher/internal/services"
	"plumelauncher/ui/appmodel"

	"github.com/egoist/mygo/ui"
)

func TestSettingsSheetTabsAndMotion(t *testing.T) {
	a := appmodel.NewApp()
	a.OpenSettings()
	tt := ui.NewTester(func() { Sheet(a) }, 1024, 640)
	if !tt.HasText("Settings") || !tt.HasText("Appearance") {
		t.Fatalf("general tab missing, texts %q", tt.Texts())
	}
	for _, tab := range []string{"Java", "Data", "About"} {
		if err := tt.Click(tab); err != nil {
			t.Fatalf("click %s: %v", tab, err)
		}
	}
	if !tt.HasText("Plume Launcher") || !tt.HasText("v1.3.0") {
		t.Errorf("about tab missing, texts %q", tt.Texts())
	}
	if tt.HasText("Data root") {
		t.Errorf("about tab must not show Data root, texts %q", tt.Texts())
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
	a.SetSettingsTab(appmodel.SettingsTabData)
	tt := ui.NewTester(func() { Sheet(a) }, 1024, 640)
	if !tt.HasText("Data root") || !tt.HasText("Open") {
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
	if err := tt.Click("Presence"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	for _, want := range []string{"Show activity in Discord", "Instance name", "Minecraft version", "Mod loader", "Elapsed time", "Server address", "Server port", "Activity preview", "Presence is off, so nothing is shown on Discord."} {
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
	for _, want := range []string{"Java runtimes", "Rescan", "Download JDK (Temurin)", "Download Java 25", "Download Java 21", "Download Java 17", "Download Java 8", "JVM", "Default JVM arguments", "Wrapper command"} {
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
	a.SetSettingsTab(appmodel.SettingsTabPresence)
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

func TestPresencePreviewSyncsWithoutSave(t *testing.T) {
	a := appmodel.NewApp()
	a.OpenSettings()
	a.Store.Update(func(m *appmodel.Model) {
		m.Instances = []instances.Instance{{ID: "sky", Name: "Skyblock", MCVersion: "1.21.4", Loader: instances.LoaderFabric}}
	})
	a.SetSettingsTab(appmodel.SettingsTabPresence)
	tt := ui.NewTester(func() { Sheet(a) }, 1024, 1200)
	tt.Frame()
	if !tt.HasText("Presence is off, so nothing is shown on Discord.") || tt.HasText("Minecraft 1.21.4 · Fabric") {
		t.Fatalf("disabled preview wrong, texts %q", tt.Texts())
	}
	if err := tt.Click("Show activity in Discord"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Minecraft 1.21.4 · Fabric") || tt.HasText("Presence is off, so nothing is shown on Discord.") {
		t.Fatalf("preview must sync on master switch, texts %q", tt.Texts())
	}
	if err := tt.Click("Instance name"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Skyblock") {
		t.Fatalf("preview must show instance name immediately, texts %q", tt.Texts())
	}
	if err := tt.Click("Server address"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("play.example.com:25565") {
		t.Fatalf("preview must show server immediately, texts %q", tt.Texts())
	}
	if err := tt.Click("Show activity in Discord"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Presence is off, so nothing is shown on Discord.") || tt.HasText("Skyblock") {
		t.Fatalf("preview must clear on master switch, texts %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestJavaDownloadProgressSection(t *testing.T) {
	a := appmodel.NewApp()
	a.OpenSettings()
	a.SetSettingsTab(appmodel.SettingsTabJava)
	a.Store.Update(func(m *appmodel.Model) {
		m.JavaDownloads = map[int]services.JavaDownloadProgressEvent{
			21: {Major: 21, Status: "downloading", BytesRead: 25 * 1024 * 1024, TotalBytes: 100 * 1024 * 1024},
		}
	})
	tt := ui.NewTester(func() { Sheet(a) }, 1024, 1400)
	tt.Frame()
	for _, want := range []string{"Download progress", "25%", "25.0 MB of 100.0 MB downloaded", "Pause Java 21", "Cancel Java 21"} {
		if !tt.HasText(want) {
			t.Errorf("download progress missing %q, texts %q", want, tt.Texts())
		}
	}
	a.Store.Update(func(m *appmodel.Model) {
		ev := m.JavaDownloads[21]
		ev.Status = "paused"
		m.JavaDownloads[21] = ev
	})
	tt.Frame()
	if !tt.HasText("Resume Java 21") || !tt.HasText("Paused") {
		t.Errorf("paused progress wrong, texts %q", tt.Texts())
	}
	a.Store.Update(func(m *appmodel.Model) {
		ev := m.JavaDownloads[21]
		ev.Status = "completed"
		m.JavaDownloads[21] = ev
	})
	tt.Frame()
	if tt.HasText("Download progress") {
		t.Errorf("progress section must hide when no download is active, texts %q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
