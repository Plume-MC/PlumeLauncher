package appmodel

import (
	"testing"

	"plumelauncher/internal/java"
)

func TestSettingsJavaListSameLengthUpdateApplies(t *testing.T) {
	a := NewApp()
	a.Settings.Set(SettingsState{
		Open:             true,
		JavaList:         []java.JavaInfo{{Path: "/old/java", Version: "21.0.1", Major: 21}},
		ManagedInstalled: map[int]bool{21: true},
	})
	// A rescan finding a different JDK at the same list length (and the
	// managed set flipping) must not be swallowed as "unchanged".
	a.Settings.Update(func(s SettingsState) SettingsState {
		s.JavaList = []java.JavaInfo{{Path: "/new/java", Version: "25.0.1", Major: 25}}
		s.ManagedInstalled = map[int]bool{21: false}
		return s
	})
	got := a.Settings.Peek()
	if len(got.JavaList) != 1 || got.JavaList[0].Path != "/new/java" {
		t.Fatalf("JavaList not updated: %+v", got.JavaList)
	}
	if got.ManagedInstalled[21] {
		t.Fatalf("ManagedInstalled not updated: %v", got.ManagedInstalled)
	}
}
