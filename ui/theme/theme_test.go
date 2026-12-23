package theme

import (
	"testing"
)

func TestForSettingDefaultsToDark(t *testing.T) {
	for _, setting := range []string{"", "dark", "light", "system"} {
		got := ForSetting(setting)
		if setting == "light" {
			if got.Dark {
				t.Errorf("setting %q must be light", setting)
			}
			continue
		}
		if !got.Dark {
			t.Errorf("setting %q must be dark", setting)
		}
	}
}

func TestSolarEmberPins(t *testing.T) {
	light, dark := Light(), Dark()
	if light.Accent != dark.Accent {
		t.Errorf("accent must be Ember Coral in both modes")
	}
	if light.AccentText.R != 0x17 || light.AccentText.G != 0x10 || light.AccentText.B != 0x16 {
		t.Errorf("light AccentText = %v, want Plum Ink", light.AccentText)
	}
	if dark.AccentText.R != 0x17 || dark.AccentText.G != 0x10 || dark.AccentText.B != 0x16 {
		t.Errorf("dark AccentText = %v, want Plum Ink", dark.AccentText)
	}
	if light.Background.R != 0xFF || light.Background.G != 0xF6 || light.Background.B != 0xEC {
		t.Errorf("light background = %v, want Warm Paper", light.Background)
	}
	if dark.Background.R != 0x17 || dark.Background.G != 0x10 || dark.Background.B != 0x16 {
		t.Errorf("dark background = %v, want Plum Ink", dark.Background)
	}
	if light.Radius != 8 || dark.Radius != 8 {
		t.Errorf("radius = %v/%v, want 8", light.Radius, dark.Radius)
	}
	if light.Font != FontSans || dark.Font != FontSans {
		t.Errorf("font = %q/%q, want %q", light.Font, dark.Font, FontSans)
	}
	if light.FocusRingWidth != 2 || light.FocusRingOffset != 2 {
		t.Errorf("focus ring = %v/%v, want 2/2", light.FocusRingWidth, light.FocusRingOffset)
	}
}
