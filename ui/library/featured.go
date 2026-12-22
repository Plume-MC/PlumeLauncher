package library

import (
	"plumelauncher/assets"
	"plumelauncher/internal/instances"
	"plumelauncher/ui/appmodel"
	"plumelauncher/ui/theme"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	// The hero band mounts once with the page (like a grid cell) and
	// stays mounted across featured changes: fields update through
	// reactive text/image bindings, so the only subtrees recreated
	// on a change are the icon and the action button (the card
	// patterns). With no featured instance it collapses to height
	// 0 (clipped, borderless) and its controls disable.
	heroDeckSt = s.Of(s.Width(s.Fill), s.Background(theme.Card), s.Padding(16, 20), s.Gap(12))
	heroGearSt = s.Of(s.Width(40), s.Height(40), s.Radius(8), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Hover(s.Background(s.Palette.SurfaceHover)))
	heroActBox = s.Of(s.Grow(1), s.MinWidth(176), s.MaxWidth(256))
	heroMetaSt = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
)

func heroHeight(a *appmodel.App) s.Attr {
	if a.FeaturedID.Get() == "" {
		return s.Of(s.Height(0), s.BorderWidth(0))
	}
	return s.Of(s.Height(s.Auto), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
}

// featured renders the spotlight band (app-rust FeaturedInstance):
// stable scene art on top, one deck below with icon, name, state
// and loader pills, meta line, gear and the state action.
func featured(a *appmodel.App) {
	band := s.Of(s.Width(s.Fill), s.Radius(12), s.Overflow(s.Clip), s.Background(s.Palette.Background), s.Dynamic(func() s.Attr {
		return heroHeight(a)
	}))
	ui.Column().Style(band).Children(func() {
		ui.Image(func() ui.ImageSource {
			inst, _ := a.Featured()
			return assets.SceneForID(inst.ID)
		}).Fit(ui.Cover).ContentTransition(ui.ContentTransition{}).Style(s.Width(s.Fill), s.Height(400))
		ui.Column().Style(heroDeckSt).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(16)).Children(func() {
				ui.Image(func() ui.ImageSource {
					inst, _ := a.Featured()
					if bmp := a.Store.Get().Icons[inst.ID]; bmp != nil {
						return bmp
					}
					return assets.LoaderIcon(string(inst.Loader))
				}).Style(s.Width(56), s.Height(56), s.Radius(8))
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
					ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
						ui.Text(func() string {
							inst, _ := a.Featured()
							return inst.Name
						}).Style(s.Of(s.FontSize(16), s.FontWeight(s.Bold), s.MaxLines(1)))
						ui.Text(func() string {
							inst, _ := a.Featured()
							return heroStateLabel(effectiveState(a, inst))
						}).Style(s.Dynamic(func() s.Attr {
							inst, _ := a.Featured()
							return chipState(instances.InstanceState(effectiveState(a, inst)))
						}))
						ui.Text(func() string {
							inst, _ := a.Featured()
							return loaderLabel(string(inst.Loader))
						}).Style(s.Dynamic(func() s.Attr {
							inst, _ := a.Featured()
							return chipLoader(inst.Loader)
						}))
					})
					ui.Text(func() string {
						inst, _ := a.Featured()
						return metaLine(inst)
					}).Style(heroMetaSt)
				})
				ui.ButtonBase().Label("Instance settings").Style(heroGearSt).Disabled(func() bool {
					_, ok := a.Featured()
					return !ok
				}).OnClick(func() {
					if inst, ok := featuredPeek(a); ok {
						a.OpenDetail(inst)
					}
				}).Children(func() {
					ui.Icon(assets.Icon("settings")).Style(s.Width(18), s.Height(18))
				})
				ui.Box().Style(heroActBox).Children(func() {
					heroActionButton(a)
				})
			})
			cardProgress(a, instOf(a))
		})
	})
}

// instOf peeks the featured instance for helpers keyed by id
// (cardProgress hides itself when nothing is downloading).
func instOf(a *appmodel.App) instances.Instance {
	inst, _ := featuredPeek(a)
	return inst
}

func featuredPeek(a *appmodel.App) (instances.Instance, bool) {
	id := a.FeaturedID.Peek()
	if id == "" {
		return instances.Instance{}, false
	}
	for _, inst := range a.Filtered.Peek() {
		if inst.ID == id {
			return inst, true
		}
	}
	return instances.Instance{}, false
}

func effectiveState(a *appmodel.App, inst instances.Instance) string {
	if st := a.Store.Peek().States[inst.ID]; st != "" {
		return st
	}
	return string(inst.State)
}

func heroStateLabel(st string) string {
	switch instances.InstanceState(st) {
	case instances.StateNotInstalled:
		return "Not installed"
	case instances.StatePlanning, instances.StateDownloading, instances.StateVerifying:
		return "Preparing"
	}
	return stateLabel(instances.InstanceState(st))
}

func heroActionLabel(st string) string {
	switch instances.InstanceState(st) {
	case instances.StateReady, instances.StateStopped, instances.StateCrashed:
		return "Play"
	case instances.StateRunning:
		return "Stop"
	case instances.StateNotInstalled:
		return "Install"
	case instances.StateFailed:
		return "Retry"
	case instances.StatePlanning, instances.StateDownloading, instances.StateVerifying:
		return "Cancel"
	}
	return "Preparing"
}

func heroActionIcon(st string) string {
	switch instances.InstanceState(st) {
	case instances.StateRunning:
		return "player-stop"
	case instances.StateNotInstalled:
		return "download"
	case instances.StateFailed:
		return "refresh"
	case instances.StatePlanning, instances.StateDownloading, instances.StateVerifying:
		return "x"
	}
	return "player-play"
}

func heroPlayable(st string) bool {
	switch instances.InstanceState(st) {
	case instances.StateReady, instances.StateStopped, instances.StateCrashed:
		return true
	}
	return false
}

// heroActionButton is one static button whose label, icon, look and
// handler follow the featured state reactively (no recreation on
// featured changes, like the deck texts around it).
func heroActionButton(a *appmodel.App) {
	stOf := func() string {
		inst, _ := a.Featured()
		return effectiveState(a, inst)
	}
	ui.ButtonBase().Label(func() string {
		inst, ok := a.Featured()
		if !ok {
			return "Play"
		}
		return heroActionLabel(stOf()) + " " + inst.Name
	}).Style(s.Of(actBtn, s.Height(40), s.Dynamic(func() s.Attr {
		if heroPlayable(stOf()) {
			return s.Of(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), s.BorderWidth(0), s.FontWeight(s.Bold), s.Hover(s.Background(s.Palette.AccentHover)))
		}
		return s.Of(s.Background(s.Palette.Surface), s.TextColor(s.Palette.Text), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.FontWeight(s.Medium), s.Hover(s.Background(s.Palette.SurfaceHover)))
	}))).Disabled(func() bool {
		inst, ok := a.Featured()
		if !ok {
			return true
		}
		switch instances.InstanceState(stOf()) {
		case instances.StateRunning, instances.StatePlanning, instances.StateDownloading, instances.StateVerifying:
			return false
		}
		return a.Activity.Get().BusyID == inst.ID
	}).OnClick(func() {
		inst, ok := featuredPeek(a)
		if !ok {
			return
		}
		switch instances.InstanceState(effectiveState(a, inst)) {
		case instances.StateReady, instances.StateStopped, instances.StateCrashed:
			runAction(a, inst.ID, appmodel.ActionPlay)
		case instances.StateRunning:
			runAction(a, inst.ID, appmodel.ActionStop)
		case instances.StateNotInstalled:
			runAction(a, inst.ID, appmodel.ActionInstall)
		case instances.StateFailed:
			runAction(a, inst.ID, appmodel.ActionRetry)
		case instances.StatePlanning, instances.StateDownloading, instances.StateVerifying:
			runAction(a, inst.ID, appmodel.ActionCancel)
		}
	}).Children(func() {
		ui.Image(func() ui.ImageSource {
			return assets.Icon(heroActionIcon(stOf()))
		}).Style(s.Width(16), s.Height(16), s.Dynamic(func() s.Attr {
			if heroPlayable(stOf()) {
				return s.TextColor(s.Palette.AccentText)
			}
			return s.TextColor(s.Palette.Text)
		}))
		ui.Text(func() string { return heroActionLabel(stOf()) })
	})
}
