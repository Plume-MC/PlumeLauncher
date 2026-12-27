// Package shell holds the persistent window shell: TopBar plus the
// screen slot and the floating activity overlay. One window, one root
// (RULES B-10).
package shell

import (
	"plumelauncher/ui/accounts"
	"plumelauncher/ui/activity"
	"plumelauncher/ui/appmodel"
	"plumelauncher/ui/library"
	"plumelauncher/ui/primitives"
	"plumelauncher/ui/settings"
	"plumelauncher/ui/setup"
	"plumelauncher/ui/skins"
	"plumelauncher/ui/theme"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	shellRoot    = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Direction(s.Horizontal))
	mainCol      = s.Of(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Direction(s.Vertical))
	screenBox    = s.Of(s.Width(s.Fill), s.Grow(1), s.Height(0), primitives.FadeAnimate, primitives.FadeEnter, primitives.FadeExit)
	panelBox     = s.Of(s.Position(s.Absolute), s.Right(20), s.Bottom(20), s.Width(500), s.Height(520), s.Radius(16), s.Overflow(s.Clip), s.Background(theme.Card), s.Shadow(s.BoxShadow{Y: 16, Blur: 40, Color: s.RGBA(0, 0, 0, 0.45)}), primitives.PanelAnimate, s.Enter(s.Opacity(0), s.Y(16)), s.Exit(s.Opacity(0), s.Y(12)))
	fill         = s.Of(s.Width(s.Fill), s.Height(s.Fill))
	setupCaption = s.Of(s.Position(s.Absolute), s.Top(0), s.Right(0), s.Height(60), s.Direction(s.Horizontal))
)

// View is the persistent shell: TopBar on top, the Home library below,
// and the activity panel floating over the content when open. Screens
// swap inside the slot; the shell never remounts.
func View(a *appmodel.App) {
	primitives.ToastViewport()
	ui.Box().Style(fill).Children(func() {
		ui.DynamicOn(func() bool { return a.Setup.Get().Active }, func(setupActive bool) {
			if setupActive {
				ui.Box().Style(fill).DragWindow().Children(func() { setup.Wizard(a) })
				return
			}
			shellContent(a)
		})
		ui.Show(func() bool { return a.Setup.Get().Active }, func() {
			ui.Overlay(func() {
				ui.Row().Style(setupCaption).Children(func() { WindowControls(a) })
			})
		})
	})
}

func shellContent(a *appmodel.App) {
	ui.Row().Style(shellRoot).Children(func() {
		railView(a)
		ui.Column().Style(mainCol).Children(func() {
			TopBar(a)
			ui.Box().Style(screenBox).Children(func() {
				library.View(a)
			})
			ui.Show(func() bool { return a.Activity.Get().PanelOpen }, func() {
				ui.Overlay(func() {
					ui.Box().Style(panelBox).Children(func() {
						activity.View(a)
					})
				})
			})
		})
		settings.Sheet(a)
		accounts.Dialog(a)
		skins.Dialog(a)
	})
}
