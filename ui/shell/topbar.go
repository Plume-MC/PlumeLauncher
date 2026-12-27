package shell

import (
	"plumelauncher/assets"
	"plumelauncher/internal/services"
	"plumelauncher/ui/accounts"
	"plumelauncher/ui/appmodel"
	"plumelauncher/ui/primitives"
	"plumelauncher/ui/theme"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	topBar     = s.Of(s.Width(s.Fill), s.Height(60), s.Padding(0, 0, 0, 20), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Background(theme.Sidebar))
	brandRow   = s.Of(s.Gap(12), s.Align(s.Center), s.Padding(8, 0))
	brandText  = s.Of(s.FontSize(16), s.FontWeight(s.Bold))
	actionRow  = s.Of(s.Gap(8), s.Align(s.Center), s.Padding(8, 12, 8, 0))
	topIconBtn = s.Of(s.Width(40), s.Height(40))
	winBtn     = s.Of(s.Width(46), s.Height(60), s.Radius(0), s.Padding(0), s.Align(s.Center), s.Justify(s.Center), s.Hover(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Background(s.Palette.SurfacePressed)))
	winClose   = s.Of(s.Width(46), s.Height(60), s.Radius(0), s.Padding(0), s.Align(s.Center), s.Justify(s.Center), s.Hover(s.Background(s.Palette.Danger), s.TextColor(theme.OnBanner)), s.Pressed(s.Background(s.Palette.Danger)))
	accLayout  = s.Of(s.Height(44), s.Padding(4, 12), s.Radius(10), s.Gap(10))
	signInAv   = s.Of(s.Width(38), s.Height(38), s.Radius(19), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.SurfacePressed))
)

// TopBar recreates the Wails top bar: brand mark + name on the left,
// Sign in, activity, and settings actions on the right. Phase 4 keeps
// the actions inert (dialogs arrive in later phases).
func TopBar(a *appmodel.App) {
	ui.Row().Style(topBar).DragWindow().Children(func() {
		ui.Row().Style(brandRow).Children(func() {
			ui.Image(assets.PlumeMark()).Style(s.Width(30), s.Height(30), s.Radius(8))
			ui.Text("Plume Launcher").Style(brandText)
		})
		ui.Row().Style(s.Align(s.Center)).Children(func() {
			ui.Row().Style(actionRow).Children(func() {
				accButton(a)
				primitives.IconButton("Toggle activity panel", func() {
					ui.Icon(assets.Icon("layout-sidebar-right")).Style(s.Width(18), s.Height(18))
					ui.Show(func() bool { return activityCount(a) > 0 }, func() {
						ui.Textf("%d", ui.NewMemoFunc(func() int { return activityCount(a) }, func(x, y int) bool { return x == y })).Style(s.FontSize(10), s.FontWeight(s.Bold), s.TextColor(theme.AccentForeground))
					})
				}).Style(topIconBtn).OnClick(func() { a.ToggleActivityPanel() })
				primitives.IconButton("Open settings", func() {
					ui.Icon(assets.Icon("settings")).Style(s.Width(18), s.Height(18))
				}).Style(topIconBtn).OnClick(func() { a.OpenSettings() })
			})
			WindowControls(a)
		})
	})
}

// WindowControls are the caption buttons drawn in place of the hidden system ones.
func WindowControls(a *appmodel.App) {
	windowButton("Minimize window", "minus", false, a.MinimizeWindow)
	ui.DynamicOn(func() bool { return a.Maximized.Get() }, func(maximized bool) {
		if maximized {
			windowButton("Restore window", "minimize", false, a.ToggleMaximizeWindow)
			return
		}
		windowButton("Maximize window", "maximize", false, a.ToggleMaximizeWindow)
	})
	windowButton("Close window", "x", true, a.CloseWindow)
}

func windowButton(label, icon string, danger bool, fn func()) {
	st := winBtn
	if danger {
		st = winClose
	}
	ui.ButtonBase().Label(label).BaseStyle(st).OnClick(func() {
		if fn != nil {
			fn()
		}
	}).Children(func() {
		ui.Icon(assets.Icon(icon)).Style(s.Width(16), s.Height(16))
	})
}

// activityCount mirrors the active work shown by the top-bar badge.
func activityCount(a *appmodel.App) int { return a.ActivityCount() }

// accButton shows the active account (skin head + name + type) or a
// Sign in button when no account exists, both opening Accounts.
func accButton(a *appmodel.App) {
	ui.DynamicOn(func() string {
		// Store.Get (tracked), not ActiveAccount's Peek: the key must
		// re-evaluate when the selected account changes.
		for _, acc := range a.Store.Get().Accounts {
			if acc.Selected {
				return acc.UUID
			}
		}
		return ""
	}, func(uuid string) {
		if uuid == "" {
			primitives.ButtonContent("Sign in", primitives.ButtonDefault, func() {
				ui.Box().Style(signInAv).Children(func() {
					ui.Icon(assets.Icon("user")).Style(s.Width(20), s.Height(20))
				})
				ui.Column().Style(s.Gap(0)).Children(func() {
					ui.Text("Sign in").Style(s.FontSize(13), s.FontWeight(s.Bold))
					ui.Text("Add account").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
				})
				ui.Icon(assets.Icon("chevron-down")).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
			}).Style(accLayout).OnClick(func() { a.OpenAccounts() })
			return
		}
		var acc services.Account
		for _, x := range a.Store.Peek().Accounts {
			if x.UUID == uuid {
				acc = x
				break
			}
		}
		primitives.ButtonContent("Accounts, signed in as "+displayName(acc), primitives.ButtonDefault, func() {
			accounts.Avatar(a, acc, 30)
			ui.Column().Style(s.Gap(0), s.MinWidth(0)).Children(func() {
				ui.Text(displayName(acc)).Style(s.FontSize(13), s.FontWeight(s.Bold))
				ui.Text(typeLabel(acc.Type)).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			})
			ui.Icon(assets.Icon("chevron-down")).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
		}).Style(accLayout).OnClick(func() { a.OpenAccounts() })
	})
}

func displayName(acc services.Account) string {
	if acc.DisplayName != "" {
		return acc.DisplayName
	}
	return acc.Username
}
func typeLabel(t string) string {
	switch t {
	case "microsoft":
		return "Microsoft"
	case "ely.by":
		return "Ely.by"
	}
	return "Offline"
}
