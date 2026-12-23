package appmodel

import (
	"testing"

	"plumelauncher/internal/instances"
	"plumelauncher/internal/motion"
)

func TestDraftRoundTripDefaults(t *testing.T) {
	base := instances.DefaultLauncherDefaults()
	base.Theme = "light"
	base.DefaultMaxRamMB = 6144
	d := draftFromDefaults(base)
	back := d.toDefaults(instances.DefaultLauncherDefaults())
	if back.Theme != "light" || back.DefaultMaxRamMB != 6144 {
		t.Fatalf("roundtrip = %+v", back)
	}
	if got := atoiOr("4096", 1); got != 4096 {
		t.Fatalf("atoiOr = %d", got)
	}
	if got := atoiOr("x", 7); got != 7 {
		t.Fatalf("atoiOr invalid = %d, want fallback", got)
	}
}

func TestSettingsDirtyAndMotion(t *testing.T) {
	a := NewApp()
	a.Settings.Set(SettingsState{Draft: LauncherDraft{Theme: "dark"}, Saved: LauncherDraft{Theme: "dark"}, MotionMode: "follow-system", SavedMotion: "follow-system"})
	if SettingsDirty(a.Settings.Peek()) {
		t.Fatal("fresh settings must be clean")
	}
	a.SetMotionMode("reduced")
	if a.Settings.Peek().MotionMode != string(motion.Reduced) {
		t.Fatalf("motion = %q", a.Settings.Peek().MotionMode)
	}
	if !SettingsDirty(a.Settings.Peek()) {
		t.Fatal("motion change must mark dirty")
	}
	if motion.Parse("bogus") != motion.FollowSystem {
		t.Fatal("bogus mode must fall back to follow-system")
	}
}

func TestSetupStepGating(t *testing.T) {
	a := NewApp()
	a.StartSetup()
	if !a.Setup.Peek().Active || a.Setup.Peek().Step != 1 {
		t.Fatalf("setup = %+v", a.Setup.Peek())
	}
	a.SetupNext()
	if a.Setup.Peek().Step != 2 {
		t.Fatalf("step = %d, want 2", a.Setup.Peek().Step)
	}
	a.SetupSetAccountType("ely.by")
	a.SetupSetUsername("Ada")
	if a.Setup.Peek().AccountType != "ely.by" || a.Setup.Peek().Username != "Ada" {
		t.Fatalf("form = %+v", a.Setup.Peek())
	}
	a.SetupNext()
	a.SetupBack()
	if a.Setup.Peek().Step != 2 {
		t.Fatalf("back step = %d", a.Setup.Peek().Step)
	}
}
