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
	topBar    = s.Of(s.Width(s.Fill), s.Height(60), s.Padding(8, 20), s.Align(s.Center), s.Justify(s.SpaceBetween), s.BorderWidth(0, 0, 1, 0), s.BorderColor(theme.SidebarBorder), s.Background(theme.Sidebar))
	brandRow  = s.Of(s.Gap(12), s.Align(s.Center))
	brandText = s.Of(s.FontSize(16), s.FontWeight(s.Bold))
	actionRow = s.Of(s.Gap(8), s.Align(s.Center))
	ghostBtn  = s.Of(s.Width(40), s.Height(40), s.Radius(10), s.Align(s.Center), s.Justify(s.Center), primitives.LuxeAnimate,
		s.Hover(s.Background(s.Palette.SurfaceHover), s.Scale(1.05)),
		s.Pressed(s.Scale(0.94)))
	accBtn = s.Of(s.Height(44), s.Padding(4, 12), s.Radius(10), s.Gap(10), s.Align(s.Center), s.Background(s.Palette.SurfaceHover), s.BorderWidth(1), s.BorderColor(s.Palette.Border), primitives.LuxeAnimate,
		s.Hover(s.Background(s.Palette.SurfacePressed), s.BorderColor(s.Palette.BorderStrong), s.Y(-1)),
		s.Pressed(s.Scale(0.97)))
	signInAv = s.Of(s.Width(38), s.Height(38), s.Radius(19), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.SurfacePressed))
)

// TopBar recreates the Wails top bar: brand mark + name on the left,
// Sign in, activity, and settings actions on the right. Phase 4 keeps
// the actions inert (dialogs arrive in later phases).
func TopBar(a *appmodel.App) {
	ui.Row().Style(topBar).Children(func() {
		ui.Row().Style(brandRow).Children(func() {
			ui.Image(assets.PlumeMark()).Style(s.Width(30), s.Height(30), s.Radius(8))
			ui.Text("Plume Launcher").Style(brandText)
		})
		ui.Row().Style(actionRow).Children(func() {
			accButton(a)
			ui.ButtonBase().Label("Toggle activity panel").Style(ghostBtn).OnClick(func() {
				a.SetActivity(func(v *appmodel.Activity) { v.PanelOpen = !v.PanelOpen })
			}).Children(func() {
				ui.Icon(assets.Icon("layout-sidebar-right")).Style(s.Width(18), s.Height(18))
				ui.Show(func() bool { return activityCount(a) > 0 }, func() {
					ui.Textf("%d", ui.NewMemoFunc(func() int { return activityCount(a) }, func(x, y int) bool { return x == y })).Style(s.FontSize(10), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent))
				})
			})
			ui.ButtonBase().Label("Open settings").Style(ghostBtn).OnClick(func() { a.OpenSettings() }).Children(func() {
				ui.Icon(assets.Icon("settings")).Style(s.Width(18), s.Height(18))
			})
		})
	})
}

// activityCount is 1 while a download or launch is active, as the Wails
// TopBar badge counts.
func activityCount(a *appmodel.App) int {
	act := a.Activity.Get()
	n := 0
	if d := act.Download; d != nil && (d.Status == "downloading" || d.Status == "repairing") {
		n++
	}
	if l := act.Launch; l != nil && (l.State == "preparing" || l.State == "running" || l.State == "stopping") {
		n++
	}
	return n
}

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
			ui.ButtonBase().Label("Sign in").Style(accBtn).OnClick(func() { a.OpenAccounts() }).Children(func() {
				ui.Box().Style(signInAv).Children(func() {
					ui.Icon(assets.Icon("user")).Style(s.Width(20), s.Height(20))
				})
				ui.Column().Style(s.Gap(0)).Children(func() {
					ui.Text("Sign in").Style(s.FontSize(13), s.FontWeight(s.Bold))
					ui.Text("Add account").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
				})
				ui.Icon(assets.Icon("chevron-down")).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
			})
			return
		}
		var acc services.Account
		for _, x := range a.Store.Peek().Accounts {
			if x.UUID == uuid {
				acc = x
				break
			}
		}
		ui.ButtonBase().Label("Accounts, signed in as " + displayName(acc)).Style(accBtn).OnClick(func() { a.OpenAccounts() }).Children(func() {
			accounts.Avatar(a, acc, 30)
			ui.Column().Style(s.Gap(0), s.MinWidth(0)).Children(func() {
				ui.Text(displayName(acc)).Style(s.FontSize(13), s.FontWeight(s.Bold))
				ui.Text(typeLabel(acc.Type)).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			})
			ui.Icon(assets.Icon("chevron-down")).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
		})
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
