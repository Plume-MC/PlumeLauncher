package primitives

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Named variant and size bundles, interned once at package level (ADR-M18).
var (
	btnBase = s.Of(
		s.Padding(8, 14), s.Radius(8), s.Gap(6),
		s.Background(s.Palette.Surface),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Pressed(s.Background(s.Palette.SurfacePressed), s.Scale(0.98)),
		FadeAnimate,
	)
	btnPrimary = s.Of(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
	btnSm      = s.Of(s.Padding(4, 10))
	btnXs      = s.Of(s.Padding(2, 8), s.FontSize(12))
	btnLg      = s.Of(s.Padding(12, 20), s.FontSize(16))
	btnIcon    = s.Of(s.Width(36), s.Height(36), s.Padding(0))

	inputBase = s.Of(
		s.Padding(8, 10), s.Radius(8),
		s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	)
	selectTrigger = s.Of(
		s.Padding(8, 12), s.Radius(8), s.Gap(6),
		s.Background(s.Palette.Surface),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
	selectPopup = s.Of(s.Padding(6), s.Gap(2), s.Radius(8), s.MaxHeight(280), s.Overflow(s.Scroll), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	selectItem  = s.Of(s.Padding(6, 10), s.Radius(6), s.Hover(s.Background(s.Palette.SurfaceHover)))

	badgeBase = s.Of(s.Padding(2, 8), s.Radius(9999), s.FontSize(12))
)

// Button is Plume's button over ButtonBase: look here, behavior from the kit.
func Button(label string) ui.Element {
	return ui.ButtonBase().Label(label).BaseStyle(btnBase).Children(func() {
		ui.Text(label)
	})
}

// PrimaryButton is the accent variant.
func PrimaryButton(label string) ui.Element {
	return ui.ButtonBase().Label(label).BaseStyle(btnBase, btnPrimary).Children(func() {
		ui.Text(label)
	})
}

// Small returns a smaller button element (size variant over the same base).
func Small(el ui.Element) ui.Element { return el.Style(btnSm) }

// ExtraSmall returns an extra-small button element.
func ExtraSmall(el ui.Element) ui.Element { return el.Style(btnXs) }

// Large returns a large button element.
func Large(el ui.Element) ui.Element { return el.Style(btnLg) }

// IconOnly returns a square icon-only button element. Label stays the
// accessible name; the caller adds the icon as a child element instead by
// composing with IconButton below.
func IconOnly(el ui.Element) ui.Element { return el.Style(btnIcon) }

// IconButton is a button holding a single child element (an icon).
func IconButton(label string, icon func()) ui.Element {
	return ui.ButtonBase().Label(label).BaseStyle(btnBase, btnIcon).Children(icon)
}

// Input wraps TextInputBase with Plume's field look.
func Input(value *ui.Signal[string]) *ui.TextInputElement {
	el := ui.TextInputBase(value)
	el.Element.Style(inputBase)
	return el
}

// PasswordInput is Input with masking on (Ely.by password field).
func PasswordInput(value *ui.Signal[string]) *ui.TextInputElement {
	el := ui.TextInputBase(value)
	el.Element.Style(inputBase)
	el.Password(true)
	return el
}

// Select wraps SelectBase with Plume's trigger/popup/item look.
func Select[T comparable](selected *ui.Signal[T], options []T, labelOf func(T) string) *ui.SelectParts[T] {
	sel := ui.SelectBase(selected)
	sel.Trigger.Label(labelOf(selected.Peek())).Style(selectTrigger).Children(func() {
		ui.Text(func() string { return labelOf(selected.Get()) })
	})
	sel.Popup(func(panel ui.Element) {
		panel.Style(selectPopup)
		for _, v := range options {
			sel.Item(v).Label(labelOf(v)).Style(selectItem).Children(func() {
				ui.Text(labelOf(v))
			})
		}
	})
	return sel
}

// Switch wraps SwitchBase: Plume draws track and knob.
func Switch(on *ui.Signal[bool], label string) ui.Element {
	return ui.SwitchBase(on).Label(label).Style(s.Gap(8)).Children(func() {
		ui.Box().Style(s.Width(36), s.Height(20), s.Radius(9999), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		ui.Text(label)
	})
}

// Badge is a semantic count/status label. Text always shown; color never alone.
func Badge(text string, color s.Color) ui.Element {
	return ui.Badge(text).Style(badgeBase, s.Background(color), s.TextColor(s.Palette.AccentText))
}
