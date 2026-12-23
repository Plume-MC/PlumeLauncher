package primitives

import (
	"plumelauncher/assets"
	"plumelauncher/ui/theme"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ToastViewport installs the app's toast look: Solar Ember cards stacked
// at the bottom-right, with a kind icon, title, description, and optional
// action. Call it once in the window view before any toast shows.
func ToastViewport() {
	ui.ToastViewportBase(func(v ui.Element) {
		v.Style(s.Position(s.Absolute), s.Right(20), s.Bottom(20), s.Width(380), s.Gap(10), s.Align(s.End))
	}, func(t ui.ToastParts) {
		t.Root.Style(
			s.Width(s.Fill), s.Padding(12, 14), s.Gap(12), s.Direction(s.Horizontal), s.Align(s.Center),
			s.Radius(14), s.Background(theme.Card),
			s.Shadow(s.BoxShadow{Y: 10, Blur: 28, Color: s.RGBA(0, 0, 0, 0.38)}),
			LuxeAnimate, s.Enter(s.Opacity(0), s.Y(12)), s.Exit(s.Opacity(0), s.Y(8)),
		)
		iconName, iconColor := toastIcon(t.Type)
		ui.Box().Style(s.Width(32), s.Height(32), s.Radius(9), s.Align(s.Center), s.Justify(s.Center), s.Background(iconColor.Alpha(0.14))).Children(func() {
			ui.Icon(assets.Icon(iconName)).Style(s.Width(18), s.Height(18), s.TextColor(iconColor))
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2), s.Justify(s.Center)).Children(func() {
			ui.Text(t.Title).Style(s.FontSize(14), s.FontWeight(s.Semibold))
			if t.Description != "" {
				ui.Text(t.Description).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
			}
		})
		if t.Action != "" {
			t.ActionButton().Style(s.Height(32), s.Padding(4, 10), s.Radius(8), s.FontSize(13), s.FontWeight(s.Semibold), s.Background(theme.Strip), s.TextColor(s.Palette.Text), LuxeAnimate, s.Hover(s.Background(s.Palette.SurfaceHover))).Children(func() {
				ui.Text(t.Action)
			})
		}
		t.CloseButton().Label("Close toast").Style(s.Width(28), s.Height(28), s.Radius(8), s.Align(s.Center), s.Justify(s.Center), LuxeAnimate, s.Hover(s.Background(s.Palette.SurfaceHover))).Children(func() {
			ui.Icon(assets.Icon("x")).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted))
		})
	})
}

func toastIcon(kind string) (string, s.Color) {
	switch kind {
	case "success":
		return "circle-check", s.Palette.Success
	case "error":
		return "circle-x", s.Palette.Danger
	case "warning":
		return "alert-triangle", s.Palette.Warning
	case "info":
		return "info-circle", theme.Info
	}
	return "info-circle", s.Palette.TextMuted
}
