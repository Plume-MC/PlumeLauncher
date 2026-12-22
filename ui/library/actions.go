package library

import (
	"plumelauncher/assets"
	"plumelauncher/internal/instances"
	"plumelauncher/ui/appmodel"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	actBtn     = s.Of(s.Width(s.Fill), s.Height(32), s.Radius(8), s.Gap(6), s.Align(s.Center), s.Justify(s.Center), s.FontSize(12), s.FontWeight(s.Medium), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Hover(s.Background(s.Palette.SurfaceHover)))
	actBtnWide = s.Of(actBtn, s.Width(s.Auto))
	actPrimary = s.Of(s.Width(s.Fill), s.Height(32), s.Radius(8), s.Gap(6), s.Align(s.Center), s.Justify(s.Center), s.FontSize(12), s.FontWeight(s.Bold), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), s.Hover(s.Background(s.Palette.AccentHover)))
	actGhost   = s.Of(s.Height(32), s.Padding(6, 8), s.Radius(8), s.Gap(6), s.Align(s.Center), s.Justify(s.Center), s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted), s.Hover(s.Background(s.Palette.SurfaceHover)))
)

// runAction runs a card action off the UI thread and posts its outcome.
func runAction(a *appmodel.App, id string, act appmodel.Action) {
	c := ui.Current()
	post := func(fn func()) {
		if c != nil {
			c.Post(fn)
			return
		}
		fn()
	}
	var sink appmodel.ToastSink
	if c != nil {
		sink = func(msg string, isErr bool) {
			if isErr {
				c.AddToast(ui.Toast{Title: msg, Type: "error", Timeout: 6e9})
			} else {
				c.Toast(msg)
			}
		}
	}
	a.RunAction(id, act, post, sink)
}

// cardActions renders the primary action for an instance state, matching
// the Wails card's buttons.
func cardActions(a *appmodel.App, i instances.Instance) {
	state := a.Store.SelectFunc(func(m *appmodel.Model) string { return m.States[i.ID] }, func(x, y string) bool { return x == y })
	busy := func() bool { return a.Activity.Get().BusyID == i.ID }
	ui.DynamicOn(func() string { return state.Get() }, func(st string) {
		switch instances.InstanceState(st) {
		case instances.StateReady, instances.StateStopped:
			ui.ButtonBase().Label("Play " + i.Name).Style(actPrimary).Disabled(busy).OnClick(func() {
				runAction(a, i.ID, appmodel.ActionPlay)
			}).Children(func() {
				ui.Icon(assets.Icon("player-play")).Style(s.Width(14), s.Height(14))
				ui.Text("Play")
			})
		case instances.StateNotInstalled:
			ui.ButtonBase().Label("Install " + i.Name).Style(actBtn).Disabled(busy).OnClick(func() {
				runAction(a, i.ID, appmodel.ActionInstall)
			}).Children(func() {
				ui.Icon(assets.Icon("download")).Style(s.Width(14), s.Height(14))
				ui.Text("Install")
			})
		case instances.StateDownloading, instances.StatePlanning, instances.StateVerifying:
			ui.ButtonBase().Label("Cancel " + i.Name).Style(actBtn).Disabled(busy).OnClick(func() {
				runAction(a, i.ID, appmodel.ActionCancel)
			}).Children(func() {
				ui.Text("Cancel")
			})
		case instances.StateRunning:
			ui.ButtonBase().Label("Stop " + i.Name).Style(actBtn).Disabled(busy).OnClick(func() {
				runAction(a, i.ID, appmodel.ActionStop)
			}).Children(func() {
				ui.Icon(assets.Icon("player-stop")).Style(s.Width(14), s.Height(14))
				ui.Text("Stop")
			})
		case instances.StateFailed:
			ui.Row().Style(s.Gap(6)).Children(func() {
				ui.ButtonBase().Label("Retry " + i.Name).Style(s.Of(actBtn, s.Grow(1), s.Width(s.Auto))).Disabled(busy).OnClick(func() {
					runAction(a, i.ID, appmodel.ActionRetry)
				}).Children(func() {
					ui.Icon(assets.Icon("refresh")).Style(s.Width(14), s.Height(14))
					ui.Text("Retry")
				})
				ui.ButtonBase().Label("Repair " + i.Name).Style(actGhost).Disabled(busy).OnClick(func() {
					runAction(a, i.ID, appmodel.ActionRepair)
				}).Children(func() {
					ui.Icon(assets.Icon("download")).Style(s.Width(14), s.Height(14))
					ui.Text("Repair")
				})
			})
		case instances.StateCrashed:
			ui.Row().Style(s.Gap(6)).Children(func() {
				ui.ButtonBase().Label("Play " + i.Name + " again").Style(s.Of(actBtn, s.Grow(1), s.Width(s.Auto))).Disabled(busy).OnClick(func() {
					runAction(a, i.ID, appmodel.ActionPlay)
				}).Children(func() {
					ui.Icon(assets.Icon("player-play")).Style(s.Width(14), s.Height(14))
					ui.Text("Play again")
				})
				ui.ButtonBase().Label("Repair " + i.Name).Style(actGhost).Disabled(busy).OnClick(func() {
					runAction(a, i.ID, appmodel.ActionRepair)
				}).Children(func() {
					ui.Icon(assets.Icon("download")).Style(s.Width(14), s.Height(14))
					ui.Text("Repair")
				})
				ui.ButtonBase().Label("Logs " + i.Name).Style(actGhost).OnClick(func() {
					a.SetActivity(func(v *appmodel.Activity) { v.PanelOpen = true })
				}).Children(func() {
					ui.Text("Logs")
				})
			})
		}
	})
}

// cardProgress shows the per-instance download bar (Wails InstanceCard).
func cardProgress(a *appmodel.App, i instances.Instance) {
	ui.Show(func() bool {
		state := a.Store.SelectFunc(func(m *appmodel.Model) string { return m.States[i.ID] }, func(x, y string) bool { return x == y }).Get()
		if state != string(instances.StateDownloading) {
			return false
		}
		d, ok := a.Store.Get().Downloads[i.ID]
		return ok && d.TotalFiles > 0
	}, func() {
		ui.Column().Style(s.Gap(4)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
				ui.Text("Downloading").Style(mono)
				ui.Text(func() string {
					d := a.Store.Get().Downloads[i.ID]
					return itoa(d.FileProgress) + "/" + itoa(d.TotalFiles)
				}).Style(mono)
			})
			ui.ProgressBar(func() float64 {
				d, ok := a.Store.Get().Downloads[i.ID]
				if !ok || d.TotalFiles == 0 {
					return 0
				}
				return float64(d.FileProgress) / float64(d.TotalFiles)
			}).Label("Download progress")
		})
	})
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
