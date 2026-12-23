// Package theme holds the Solar Ember design tokens (ADR-M15). Hex values
// live only here; screens read role colors from this package or s.Palette.
package theme

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Font families registered by the app (assets.RegisterFonts).
const (
	FontSans = "Geist"
	FontMono = "Geist Mono"
)

// App tokens MyGo's Theme has no field for. LightDark follows the window theme.
var (
	Card          = s.LightDark(s.Hex("#FFFFFF"), s.Hex("#22171D"))
	Popover       = s.LightDark(s.Hex("#FFFFFF"), s.Hex("#2B1E24"))
	Info          = s.LightDark(s.Hex("#0369A1"), s.Hex("#7DD3FC"))
	Link          = s.LightDark(s.Hex("#C7331B"), s.Hex("#FF4D2E"))
	Sidebar       = s.LightDark(s.Hex("#FAF1E8"), s.Hex("#1D1419"))
	SidebarAccent = s.LightDark(s.Hex("#F3E7DC"), s.Hex("#2E2128"))
	SidebarText   = s.LightDark(s.Hex("#171016"), s.Hex("#FFF6EC"))
	SidebarBorder = s.LightDark(s.Hex("#E5D5C8"), s.Hex("#3E2C34"))
	SwitchKnob    = s.LightDark(s.Hex("#FFFFFF"), s.Hex("#FFF6EC"))
	// CardHover and Strip are the home surface steps above Card:
	// strip = secondary control fill, hover = one step up.
	// MetaStrip sits below Card so the meta row reads as an inset.
	CardHover = s.LightDark(s.Hex("#F3E7DC"), s.Hex("#2E2128"))
	Strip     = s.LightDark(s.Hex("#F3E7DC"), s.Hex("#2A1D24"))
	MetaStrip = s.LightDark(s.Hex("#F7EDE2"), s.Hex("#1D1419"))
	// AccentForeground is the accent used for text, icons and selection
	// indicators: Ember Deep in light (coral is forbidden as light text),
	// Ember Coral in dark.
	AccentForeground = s.LightDark(s.Hex("#B92B14"), s.Hex("#FF4D2E"))
	// Semantic chip/badge tints keep the pinned foregrounds readable in
	// both modes (light tints stay light so 12px labels clear 4.5:1).
	AccentTint  = s.Hex("#FF4D2E").Alpha(0.10)
	SuccessTint = s.LightDark(s.Hex("#15803D").Alpha(0.06), s.Hex("#4ADE80").Alpha(0.15))
	WarningTint = s.LightDark(s.Hex("#B45309").Alpha(0.06), s.Hex("#FFB627").Alpha(0.15))
	DangerTint  = s.LightDark(s.Hex("#C81E3A").Alpha(0.06), s.Hex("#FB4D6D").Alpha(0.08))
	InfoTint    = s.LightDark(s.Hex("#0369A1").Alpha(0.06), s.Hex("#7DD3FC").Alpha(0.15))
	// BannerScrim darkens the text corner of a scene banner so bone
	// text stays readable on bright art; it never covers the scene.
	BannerScrim = s.RGBA(23, 16, 22, 0.72)
	BannerMatte = s.RGBA(23, 16, 22, 0.82)
	// OnBanner is text and deep chip fills that sit on scene art.
	OnBanner        = s.Hex("#FFF6EC")
	BannerFabric    = s.Hex("#8A5A00")
	BannerQuilt     = s.Hex("#5B21B6")
	BannerVanilla   = s.Hex("#166534")
	BannerInfo      = s.Hex("#075985")
	BannerDanger    = s.Hex("#9F1239")
	BannerNeutralBg = s.RGBA(23, 16, 22, 0.62)
	// Quilt is the loader brand violet for the Quilt chip only.
	Quilt = s.LightDark(s.Hex("#6D28D9"), s.Hex("#A78BFA"))
)

// ForSetting maps LauncherDefaults.Theme to a theme: light only when
// explicitly "light", dark otherwise (ADR-M11).
func ForSetting(setting string) *ui.Theme {
	if setting == "light" {
		return Light()
	}
	return Dark()
}

// Light returns the Solar Ember light theme (tokens from theme.rs LIGHT).
func Light() *ui.Theme {
	return &ui.Theme{
		Background:      s.Hex("#FFF6EC"),
		Surface:         s.Hex("#FFFFFF"),
		SurfaceHover:    s.Hex("#EADBC9"),
		SurfacePressed:  s.Hex("#E5D5C8"),
		Border:          s.Hex("#E5D5C8"),
		Text:            s.Hex("#171016"),
		TextMuted:       s.Hex("#6F5A60"),
		Accent:          s.Hex("#FF4D2E"),
		AccentHover:     s.Hex("#E8431F"),
		AccentPressed:   s.Hex("#C7331B"),
		AccentText:      s.Hex("#171016"),
		InactiveAccent:  s.Hex("#6F5A60"),
		Danger:          s.Hex("#C81E3A"),
		Warning:         s.Hex("#B45309"),
		Success:         s.Hex("#15803D"),
		Selection:       s.RGBA(255, 77, 46, 0.22),
		Focus:           s.Hex("#C7331B"),
		FocusRingWidth:  2,
		FocusRingOffset: 2,
		Scrollbar:       s.RGBA(111, 90, 96, 0.42),
		ScrollbarWidth:  8,
		BorderStrong:    s.Hex("#E5D5C8").Mix(s.Hex("#171016"), 0.25),
		Inverse:         s.Hex("#171016"),
		InverseText:     s.Hex("#FFF6EC"),
		Radius:          8,
		FontSize:        14,
		Font:            FontSans,
		Spacing:         4,
	}
}

// Dark returns the Solar Ember dark theme (tokens from theme.rs DARK; default).
func Dark() *ui.Theme {
	return &ui.Theme{
		Dark:            true,
		Background:      s.Hex("#171016"),
		Surface:         s.Hex("#22171D"),
		SurfaceHover:    s.Hex("#2E2128"),
		SurfacePressed:  s.Hex("#3E2C34"),
		Border:          s.Hex("#3E2C34"),
		Text:            s.Hex("#FFF6EC"),
		TextMuted:       s.Hex("#C4A9B0"),
		Accent:          s.Hex("#FF4D2E"),
		AccentHover:     s.Hex("#FF6246"),
		AccentPressed:   s.Hex("#E8431F"),
		AccentText:      s.Hex("#171016"),
		InactiveAccent:  s.Hex("#C4A9B0"),
		Danger:          s.Hex("#FB4D6D"),
		Warning:         s.Hex("#FFB627"),
		Success:         s.Hex("#4ADE80"),
		Selection:       s.RGBA(255, 77, 46, 0.35),
		Focus:           s.Hex("#FF8A70"),
		FocusRingWidth:  2,
		FocusRingOffset: 2,
		Scrollbar:       s.RGBA(196, 169, 176, 0.42),
		ScrollbarWidth:  8,
		BorderStrong:    s.Hex("#3E2C34").Mix(s.Hex("#FFF6EC"), 0.30),
		Inverse:         s.Hex("#FFF6EC"),
		InverseText:     s.Hex("#171016"),
		Radius:          8,
		FontSize:        14,
		Font:            FontSans,
		Spacing:         4,
	}
}
