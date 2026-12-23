package library

import (
	"plumelauncher/assets"
	"plumelauncher/internal/instances"
	"plumelauncher/ui/appmodel"
	"plumelauncher/ui/primitives"
	"plumelauncher/ui/theme"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	actSize  = s.Of(s.Width(s.Fill), s.Height(36), s.Radius(10), s.FontSize(13))
	actGhost = s.Of(s.Height(36), s.Padding(8, 10), s.FontSize(13))
	actGear  = s.Of(s.Width(36), s.Height(36), s.Background(theme.MetaStrip))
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
	a.RunAction(id, act, post, appmodel.ToastSinkFor(c))
}

func cardActionText(st instances.InstanceState) string {
	switch st {
	case instances.StateNotInstalled:
		return "Install"
	case instances.StateRunning:
		return "Stop"
	case instances.StateFailed:
		return "Retry"
	case instances.StatePlanning, instances.StateDownloading, instances.StateVerifying:
		return "Cancel"
	case instances.StateCrashed:
		return "Play again"
	}
	return "Play"
}

func cardActionLabel(st instances.InstanceState, name string) string {
	if st == instances.StateCrashed {
		return "Play " + name + " again"
	}
	return cardActionText(st) + " " + name
}

func cardActionIcon(st instances.InstanceState) string {
	switch st {
	case instances.StateNotInstalled:
		return "download"
	case instances.StateRunning:
		return "player-stop"
	case instances.StateFailed:
		return "refresh"
	case instances.StatePlanning, instances.StateDownloading, instances.StateVerifying:
		return "x"
	}
	return "player-play"
}

func cardActionPrimary(st instances.InstanceState) bool {
	return st == instances.StateReady || st == instances.StateStopped
}

// cardActions is the bottom row of an instance card: the state action
// (one static reactive button that grows), the Repair/Logs extras, and
// the settings gear pinned to the right edge of every card.
func cardActions(a *appmodel.App, i instances.Instance) {
	state := a.Store.SelectFunc(func(m *appmodel.Model) string { return m.States[i.ID] }, func(x, y string) bool { return x == y })
	busy := func() bool { return a.Activity.Get().BusyID == i.ID }
	stOf := func() instances.InstanceState { return instances.InstanceState(state.Get()) }
	ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
		primitives.ButtonContent(func() string { return cardActionLabel(stOf(), i.Name) }, primitives.ButtonDefault, func() {
			ui.Image(func() ui.ImageSource { return assets.Icon(cardActionIcon(stOf())) }).Style(s.Width(16), s.Height(16), s.Dynamic(func() s.Attr {
				if cardActionPrimary(stOf()) {
					return s.TextColor(s.Palette.AccentText)
				}
				return s.TextColor(s.Palette.Text)
			}))
			ui.Text(func() string { return cardActionText(stOf()) })
		}).Style(actSize, s.Dynamic(func() s.Attr {
			if cardActionPrimary(stOf()) {
				return primitives.ButtonLook(primitives.ButtonPrimary)
			}
			return primitives.ButtonLook(primitives.ButtonDefault)
		}), s.Grow(1), s.Width(s.Auto)).Disabled(busy).OnClick(func() {
			switch stOf() {
			case instances.StateReady, instances.StateStopped, instances.StateCrashed:
				runAction(a, i.ID, appmodel.ActionPlay)
			case instances.StateNotInstalled:
				runAction(a, i.ID, appmodel.ActionInstall)
			case instances.StateRunning:
				runAction(a, i.ID, appmodel.ActionStop)
			case instances.StateFailed:
				runAction(a, i.ID, appmodel.ActionRetry)
			case instances.StatePlanning, instances.StateDownloading, instances.StateVerifying:
				runAction(a, i.ID, appmodel.ActionCancel)
			}
		})
		ui.Show(func() bool {
			st := stOf()
			return st == instances.StateFailed || st == instances.StateCrashed
		}, func() {
			primitives.ButtonContent("Repair "+i.Name, primitives.ButtonGhost, func() {
				ui.Icon(assets.Icon("download")).Style(s.Width(15), s.Height(15))
				ui.Text("Repair")
			}).Style(actGhost).Disabled(busy).OnClick(func() {
				runAction(a, i.ID, appmodel.ActionRepair)
			})
		})
		ui.Show(func() bool { return stOf() == instances.StateCrashed }, func() {
			primitives.ButtonContent("Logs "+i.Name, primitives.ButtonGhost, nil).Style(actGhost).OnClick(func() {
				a.SetActivity(func(v *appmodel.Activity) { v.PanelOpen = true })
			})
		})
		primitives.IconButton("Open details for "+i.Name, func() {
			ui.Icon(assets.Icon("settings")).Style(s.Width(17), s.Height(17))
		}).Style(actGear).OnClick(func() { a.OpenDetail(i) })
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
