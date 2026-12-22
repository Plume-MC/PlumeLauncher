package shell

import (
	"plumelauncher/assets"
	"plumelauncher/internal/services"
	"plumelauncher/ui/accounts"
	"plumelauncher/ui/appmodel"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	topBar    = s.Of(s.Width(s.Fill), s.Height(56), s.Padding(16, 20), s.Align(s.Center), s.Justify(s.SpaceBetween), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Background))
	brandRow  = s.Of(s.Gap(12), s.Align(s.Center))
	brandText = s.Of(s.FontSize(14), s.FontWeight(s.Bold))
	brandSub  = s.Of(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
	actionRow = s.Of(s.Gap(6), s.Align(s.Center))
	ghostBtn  = s.Of(s.Width(36), s.Height(36), s.Radius(8), s.Align(s.Center), s.Justify(s.Center), s.Hover(s.Background(s.Palette.SurfaceHover)))
	signInBtn = s.Of(s.Height(36), s.Padding(6, 10), s.Radius(8), s.Gap(6), s.Align(s.Center), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Hover(s.Background(s.Palette.SurfaceHover)))
)

// TopBar recreates the Wails top bar: brand mark + name on the left,
// Sign in, activity, and settings actions on the right. Phase 4 keeps
// the actions inert (dialogs arrive in later phases).
func TopBar(a *appmodel.App) {
	ui.Row().Style(topBar).Children(func() {
		ui.Row().Style(brandRow).Children(func() {
			ui.Image(assets.PlumeMark()).Style(s.Width(32), s.Height(32), s.Radius(8))
			ui.Column().Style(s.Gap(0)).Children(func() {
				ui.Text("Plume").Style(brandText)
				ui.Text("Launcher").Style(brandSub)
			})
		})
		ui.Row().Style(actionRow).Children(func() {
			accButton(a)
			ui.ButtonBase().Label("Toggle activity panel").Style(ghostBtn).OnClick(func() {
				a.SetActivity(func(v *appmodel.Activity) { v.PanelOpen = !v.PanelOpen })
			}).Children(func() {
				ui.Icon(assets.Icon("layout-sidebar-right")).Style(s.Width(16), s.Height(16))
				ui.Show(func() bool { return activityCount(a) > 0 }, func() {
					ui.Textf("%d", ui.NewMemoFunc(func() int { return activityCount(a) }, func(x, y int) bool { return x == y })).Style(s.FontSize(9), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent))
				})
			})
			ui.ButtonBase().Label("Open settings").Style(ghostBtn).OnClick(func() { a.OpenSettings() }).Children(func() {
				ui.Icon(assets.Icon("settings")).Style(s.Width(16), s.Height(16))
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
			ui.ButtonBase().Label("Sign in").Style(signInBtn).OnClick(func() { a.OpenAccounts() }).Children(func() {
				ui.Icon(assets.Icon("user")).Style(s.Width(14), s.Height(14))
				ui.Text("Sign in").Style(s.FontSize(12), s.FontWeight(s.Medium))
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
		ui.ButtonBase().Label("Accounts, signed in as " + displayName(acc)).Style(signInBtn).OnClick(func() { a.OpenAccounts() }).Children(func() {
			accounts.Avatar(a, acc, 28)
			ui.Text(displayName(acc)+" · "+typeLabel(acc.Type)).Style(s.FontSize(12), s.FontWeight(s.Medium))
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
