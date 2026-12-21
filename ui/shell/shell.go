package shell

import (
	"plumelauncher/assets"
	"plumelauncher/internal/instances"
	"plumelauncher/ui/appmodel"
	"plumelauncher/ui/theme"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	page    = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(12))
	muted   = s.TextColor(s.Palette.TextMuted)
	cardBox = s.Of(s.Padding(12), s.Gap(4), s.Radius(8), s.Background(theme.Card), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	titleSt = s.Of(s.FontSize(22), s.FontWeight(s.Bold))
)

// View is the persistent shell: one window, one root. Screens swap inside
// it; the shell itself never remounts.
func View(a *appmodel.App) {
	ui.Column().Style(page).Children(func() {
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Image(assets.MarkSVG()).Style(s.Width(28), s.Height(28))
			ui.Text("Plume Launcher").Style(titleSt)
		})
		ui.Textf("%d instances", a.Count()).Style(muted)
		ui.GridView(a.InstancesMemo(), func(i instances.Instance) string { return i.ID }, func(i instances.Instance, _ ui.ListRow) {
			ui.Column().Style(cardBox).Children(func() {
				ui.Text(i.Name).Style(s.FontWeight(s.Bold))
				ui.Text(i.MCVersion + " - " + string(i.Loader)).Style(muted)
				ui.Text(a.Store.SelectFunc(func(m *appmodel.Model) string { return m.States[i.ID] }, func(x, y string) bool { return x == y })).Style(muted)
			})
		}).CellSize(240, 120).Label("Instances").Style(s.Grow(1), s.Height(0))
	})
}
