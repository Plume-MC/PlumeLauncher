package shell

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
	// 72px fixed rail (app-rust shell/layout RAIL_PX): instance
	// medallions on top, create pinned at the foot.
	railBox       = s.Of(s.Width(72), s.Height(s.Fill), s.Background(theme.Sidebar), s.Align(s.Center))
	railTileRel   = s.Of(s.Position(s.Relative), s.Width(48), s.Height(48))
	railCreateBtn = s.Of(s.Width(42), s.Height(42), s.Radius(10), s.Align(s.Center), s.Justify(s.Center), s.Background(theme.Strip), primitives.LuxeAnimate,
		s.Hover(s.Background(s.Palette.SurfaceHover), s.Scale(1.04)),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Pressed(s.Scale(0.95)))
	railDot = s.Of(s.Position(s.Absolute), s.Right(1), s.Bottom(1), s.Width(10), s.Height(10), s.Radius(5), s.Background(s.Palette.Success), s.BorderWidth(2), s.BorderColor(theme.Sidebar))
)

// railView is the fixed left instance rail: one medallion per
// instance (custom icon or loader logo), the featured one ringed in
// Accent. Clicking features it in the hero (appmodel.Selected).
func railView(a *appmodel.App) {
	ui.Column().Style(railBox).Children(func() {
		ui.Box().Style(s.Grow(1), s.Height(0), s.Width(s.Fill)).Children(func() {
			list := a.InstancesMemo()
			ui.List(list, func(i instances.Instance) string { return i.ID }, func(i instances.Instance, _ ui.ListRow) {
				ui.Box().Style(s.Width(s.Fill), s.Height(48), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					medallion(a, i)
				})
			}).Label("Instances rail").Style(s.Grow(1), s.Height(0), s.Gap(8), s.Padding(12, 0)).EstimatedRowHeight(56)
		})
		ui.Box().Style(s.Padding(12, 0)).Children(func() {
			ui.ButtonBase().Label("Create instance").Style(railCreateBtn).OnClick(func() { a.OpenCreate() }).Children(func() {
				ui.Icon(assets.Icon("plus")).Style(s.Width(20), s.Height(20))
			})
		})
	})
}

func medallion(a *appmodel.App, i instances.Instance) {
	ui.Box().Style(railTileRel).Children(func() {
		ui.ButtonBase().Label(i.Name).Style(
			s.Width(48), s.Height(48), s.Radius(12), s.Align(s.Center), s.Justify(s.Center),
			primitives.LuxeAnimate,
			s.Hover(s.Background(s.Palette.SurfaceHover)),
			s.Pressed(s.Scale(0.95)),
			s.Dynamic(func() s.Attr {
				if a.FeaturedID.Get() == i.ID {
					return s.Of(s.Background(theme.Strip), s.BorderWidth(2), s.BorderColor(s.Palette.Accent))
				}
				return s.Of(s.BorderWidth(0))
			}),
		).OnClick(func() { a.Selected.Set(i.ID) }).Children(func() {
			icon := a.Store.SelectFunc(func(m *appmodel.Model) *ui.Bitmap {
				if m.Icons == nil {
					return nil
				}
				return m.Icons[i.ID]
			}, func(x, y *ui.Bitmap) bool { return x == y })
			ui.DynamicOn(func() bool { return icon.Get() != nil }, func(has bool) {
				if has {
					ui.Image(icon.Peek()).Style(s.Width(36), s.Height(36), s.Radius(8))
				} else {
					ui.Image(assets.LoaderIcon(string(i.Loader))).Style(s.Width(36), s.Height(36), s.Radius(8))
				}
			})
		})
		state := a.Store.SelectFunc(func(m *appmodel.Model) string { return m.States[i.ID] }, func(x, y string) bool { return x == y })
		ui.Show(func() bool { return state.Get() == "running" }, func() {
			ui.Box().Style(railDot)
		})
	})
}
