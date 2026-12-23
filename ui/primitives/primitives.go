package primitives

import (
	"plumelauncher/ui/theme"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ButtonVariant names a Solar Ember button look. Sizes and layout are the
// caller's, applied over the look with Style.
type ButtonVariant int

const (
	ButtonDefault ButtonVariant = iota
	ButtonSoft
	ButtonPrimary
	ButtonGhost
	ButtonOutline
	ButtonDanger
	ButtonDangerGhost
)

// Named look bundles, interned once at package level (ADR-M18).
var (
	buttonBase = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		s.Padding(8, 14), s.Radius(10), s.Gap(8),
		LuxeAnimate, s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text),
	)
	buttonDefault = s.Of(
		s.Background(theme.Strip),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.Y(-1)),
		s.Pressed(s.Y(0), s.Scale(0.97)),
	)
	buttonSoft = s.Of(
		s.Background(theme.MetaStrip),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.Y(-1)),
		s.Pressed(s.Y(0), s.Scale(0.97)),
	)
	buttonPrimary = s.Of(
		s.FontWeight(s.Bold),
		s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText),
		s.Hover(s.Background(s.Palette.AccentHover), s.Y(-1), s.Scale(1.02),
			s.Shadow(s.BoxShadow{Y: 6, Blur: 16, Color: s.Palette.Accent.Alpha(0.30)})),
		s.Pressed(s.Y(0), s.Scale(0.97)),
	)
	buttonGhost = s.Of(
		s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text), s.Y(-1)),
		s.Pressed(s.Y(0), s.Scale(0.97)),
	)
	buttonOutline = s.Of(
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.Y(-1)),
		s.Pressed(s.Y(0), s.Scale(0.97)),
	)
	buttonDanger = s.Of(
		s.Background(s.Palette.Danger.Alpha(0.14)), s.TextColor(s.Palette.Danger),
		s.Hover(s.Background(s.Palette.Danger.Alpha(0.24)), s.Y(-1)),
		s.Pressed(s.Y(0), s.Scale(0.97)),
	)
	buttonDangerGhost = s.Of(
		s.TextColor(s.Palette.Danger),
		s.Hover(s.Background(s.Palette.Danger.Alpha(0.12)), s.Y(-1)),
		s.Pressed(s.Y(0), s.Scale(0.97)),
	)

	iconButtonBase = s.Of(
		s.Direction(s.Horizontal), s.Width(36), s.Height(36), s.Padding(0), s.Radius(10),
		s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		LuxeAnimate,
		s.Hover(s.Background(s.Palette.SurfaceHover), s.Scale(1.04)),
		s.Pressed(s.Scale(0.94)),
	)

	segmentBase = s.Of(
		s.Direction(s.Horizontal), s.Height(38), s.Padding(8, 16), s.Radius(9), s.Gap(6),
		s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		s.FontSize(14), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted),
		LuxeAnimate,
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
		s.Pressed(s.Scale(0.97)),
	)
	segmentActive = s.Of(
		s.Background(theme.Strip), s.TextColor(s.Palette.Text), s.FontWeight(s.Semibold),
	)
	chipBase = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		s.Height(36), s.Padding(8, 14), s.Radius(18), s.Gap(6),
		s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text),
		s.Background(theme.MetaStrip), LuxeAnimate,
		s.Hover(s.Background(s.Palette.SurfaceHover), s.Y(-1)),
		s.Pressed(s.Y(0), s.Scale(0.96)),
	)
	chipActive = s.Of(s.Background(theme.Strip), s.TextColor(s.Palette.Text))
)

// ButtonLook returns the variant overlay for a button, for call sites that
// swap variants with s.Dynamic; sizes stay untouched.
func ButtonLook(v ButtonVariant) s.Attr {
	switch v {
	case ButtonSoft:
		return buttonSoft
	case ButtonPrimary:
		return buttonPrimary
	case ButtonGhost:
		return buttonGhost
	case ButtonOutline:
		return buttonOutline
	case ButtonDanger:
		return buttonDanger
	case ButtonDangerGhost:
		return buttonDangerGhost
	default:
		return buttonDefault
	}
}

// Button is a text button in the given look.
func Button[V ui.StringValue](label V, variant ButtonVariant) ui.Element {
	return ButtonContent(label, variant, nil)
}

// ButtonContent is a button named by label whose children are made by content;
// nil content shows label as text.
func ButtonContent[V ui.StringValue](label V, variant ButtonVariant, content func()) ui.Element {
	el := ui.ButtonBase().Label(label).BaseStyle(buttonBase, ButtonLook(variant))
	el.Children(func() {
		if content != nil {
			content()
			return
		}
		if str, ok := any(label).(string); !ok || str != "" {
			ui.Text(label).Style(s.NoWrap(true), s.MaxLines(1))
		}
	})
	return el
}

// IconButton is an icon-only button; label names it for assistive technology.
// Size, shape and fill are overridden by the caller with Style.
func IconButton[V ui.StringValue](label V, icon func()) ui.Element {
	el := ui.ButtonBase().Label(label).BaseStyle(iconButtonBase)
	el.Children(icon)
	return el
}

// SegmentButton is a selectable segment or tab. active is read reactively so
// the selected look follows its signal; callers put it in a segment group.
func SegmentButton[V ui.StringValue](label V, active func() bool, onSelect func()) ui.Element {
	return SegmentContent(label, active, onSelect, nil)
}

// SegmentContent is SegmentButton with custom children; nil content shows
// label as text.
func SegmentContent[V ui.StringValue](label V, active func() bool, onSelect func(), content func()) ui.Element {
	el := ui.ButtonBase().Label(label).BaseStyle(segmentBase)
	el.Style(s.Dynamic(func() s.Attr {
		if active() {
			return segmentActive
		}
		return s.Attr{}
	}))
	el.OnClick(onSelect)
	el.Children(func() {
		if content != nil {
			content()
			return
		}
		if str, ok := any(label).(string); !ok || str != "" {
			ui.Text(label)
		}
	})
	return el
}

// ToggleChip is a pill-shaped on/off chip for presets; active is read
// reactively, so the selected fill follows its signal.
func ToggleChip[V ui.StringValue](label V, active func() bool, onSelect func()) ui.Element {
	el := ui.ButtonBase().Label(label).BaseStyle(chipBase)
	el.Style(s.Dynamic(func() s.Attr {
		if active() {
			return chipActive
		}
		return s.Attr{}
	}))
	el.OnClick(onSelect)
	el.Children(func() {
		if str, ok := any(label).(string); !ok || str != "" {
			ui.Text(label)
		}
	})
	return el
}
