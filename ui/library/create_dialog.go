package library

import (
	"strings"

	"plumelauncher/assets"
	"plumelauncher/ui/appmodel"
	"plumelauncher/ui/primitives"
	"plumelauncher/ui/theme"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	modalPanel = s.Of(s.Width(560), s.Padding(0), s.Radius(12), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Shadow(s.BoxShadow{Y: 8, Blur: 28, Color: s.RGBA(0, 0, 0, 0.40)}))
	modalHead  = s.Of(s.Width(s.Fill), s.Padding(16, 20), s.Align(s.Center), s.Justify(s.SpaceBetween), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))
	modalBody  = s.Of(s.Width(s.Fill), s.Padding(16, 20), s.Gap(14))
	modalFoot  = s.Of(s.Width(s.Fill), s.Padding(12, 20), s.Align(s.Center), s.Justify(s.End), s.Gap(8), s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border))
	fieldLabel = s.Of(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
	errText    = s.Of(s.FontSize(12), s.TextColor(s.Palette.Danger))
	loaderTile = s.Of(s.Height(44), s.Padding(8, 10), s.Radius(8), s.Gap(8), s.Align(s.Center), s.Background(theme.Card), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Hover(s.Background(s.Palette.SurfaceHover)))
	loaderOn   = s.Of(s.Background(s.Palette.Accent.Alpha(0.12)), s.BorderColor(s.Palette.Accent.Alpha(0.5)))
	selectTr   = s.Of(s.Width(s.Fill), s.Height(38), s.Padding(8, 12), s.Radius(8), s.FontSize(13), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	popupPanel = s.Of(s.Padding(4), s.Gap(2), s.Radius(8), s.MaxHeight(280), s.Overflow(s.Scroll), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	popupItem  = s.Of(s.Padding(4, 8), s.Radius(6), s.FontSize(12), s.Hover(s.Background(s.Palette.SurfaceHover)))
	ghostBtn   = s.Of(s.Padding(6, 12), s.Radius(8), s.FontSize(12), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Hover(s.Background(s.Palette.SurfaceHover)))
	primaryBtn = s.Of(s.Padding(6, 16), s.Radius(8), s.FontSize(12), s.FontWeight(s.Bold), s.Background(s.Palette.Text), s.TextColor(s.Palette.Background))
	iconBtn    = s.Of(s.Width(28), s.Height(28), s.Radius(6), s.Align(s.Center), s.Justify(s.Center), s.Hover(s.Background(s.Palette.SurfaceHover)))
)

var loaders = []struct {
	id, label string
}{
	{"vanilla", "Vanilla"},
	{"fabric", "Fabric"},
	{"quilt", "Quilt"},
}

// CreateDialog is the Create instance modal (Wails CreateInstanceDialog).
func CreateDialog(a *appmodel.App) {
	primitives.Modal(a.CreateOpen, modalPanel, func() {
		name := ui.NewSignal("")
		ui.Watch(func() string { return name.Get() }, func(v string, _ string) {
			a.Create.Update(func(c appmodel.CreateState) appmodel.CreateState { c.Name = v; return c })
		})
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			ui.Row().Style(modalHead).Children(func() {
				ui.Column().Style(s.Gap(2)).Children(func() {
					ui.Text("Create instance").Style(s.FontSize(15), s.FontWeight(s.Bold))
					ui.Text("Isolated install under your game data root.").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				})
				ui.ButtonBase().Label("Close").Style(iconBtn).OnClick(func() { a.CloseCreate() }).Children(func() {
					ui.Icon(assets.Icon("x")).Style(s.Width(14), s.Height(14))
				})
			})
			ui.Column().Style(modalBody).Children(func() {
				ui.Column().Style(s.Gap(4)).Children(func() {
					ui.Text("Name").Style(fieldLabel)
					func() {
						el := ui.TextInputBase(name)
						el.Element.Style(s.Height(38), s.Padding(8, 10), s.Radius(8), s.FontSize(13), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
						el.MaxLength(48)
						el.Placeholder("e.g. Survival 1.21")
						el.Label("Name")
						el.OnSubmit(func() {
							if appmodel.CreateCanSubmit(a.Create.Peek()) {
								a.SubmitCreate()
							}
						})
					}()
				})
				ui.Column().Style(s.Gap(4)).Children(func() {
					ui.Text("Loader").Style(fieldLabel)
					ui.Row().Style(s.Gap(8)).Children(func() {
						for _, l := range loaders {
							id, label := l.id, l.label
							ui.ButtonBase().Label(label).Style(loaderTile, s.Dynamic(func() s.Attr {
								if st := a.Create.Get(); st.Loader == id {
									return loaderOn
								}
								return s.Attr{}
							})).OnClick(func() { a.SetCreateLoader(id) }).Children(func() {
								ui.Image(assets.LoaderIcon(id)).Style(s.Width(28), s.Height(28), s.Radius(6))
								ui.Text(label).Style(s.FontSize(12), s.FontWeight(s.Bold))
							})
						}
					})
				})
				ui.Column().Style(s.Gap(4)).Children(func() {
					ui.Text("Minecraft version").Style(fieldLabel)
					versionSelect(a)
				})
				ui.Show(func() bool { return a.Create.Get().Loader != "vanilla" }, func() {
					ui.Column().Style(s.Gap(4)).Children(func() {
						ui.Text("Loader version").Style(fieldLabel)
						loaderVersionSelect(a)
					})
				})
				ui.Show(func() bool { return a.Create.Get().Error != "" }, func() {
					ui.Text(func() string { return a.Create.Get().Error }).Style(errText)
				})
			})
			ui.Row().Style(modalFoot).Children(func() {
				ui.ButtonBase().Label("Cancel").Style(ghostBtn).OnClick(func() { a.CloseCreate() }).Children(func() {
					ui.Text("Cancel")
				})
				ui.ButtonBase().Label("Create").Style(primaryBtn).Disabled(func() bool {
					return !appmodel.CreateCanSubmit(a.Create.Get())
				}).OnClick(func() { a.SubmitCreate() }).Children(func() {
					ui.Text(func() string {
						if a.Create.Get().Creating {
							return "Creating..."
						}
						return "Create"
					})
				})
			})
		})
	})
}

func versionSelect(a *appmodel.App) {
	sig := ui.NewSignal(a.Create.Peek().Version)
	ui.Watch(func() string { return sig.Get() }, func(v string, _ string) {
		if v != "" && a.Create.Peek().Version != v {
			a.SetCreateVersion(v)
		}
	})
	ui.Watch(func() string { return a.Create.Get().Version }, func(v string, _ string) {
		if v != "" && sig.Peek() != v {
			sig.Set(v)
		}
	})
	parts := ui.SelectBase(sig)
	parts.Trigger.Label("Minecraft version").Style(selectTr).Children(func() {
		ui.Text(func() string {
			if a.Create.Get().LoadingVersions {
				return "Loading versions..."
			}
			v := sig.Get()
			if v == "" {
				return "Pick a version"
			}
			return v
		})
	})
	parts.Popup(func(panel ui.Element) {
		panel.Style(popupPanel)
		for _, v := range a.Create.Peek().Versions {
			parts.Item(v).Label(v).Style(popupItem).Children(func() { ui.Text(v) })
		}
	})
}

func loaderVersionSelect(a *appmodel.App) {
	sig := ui.NewSignal(a.Create.Peek().LoaderVersion)
	ui.Watch(func() string { return sig.Get() }, func(v string, _ string) {
		a.Create.Update(func(c appmodel.CreateState) appmodel.CreateState {
			if c.LoaderVersion != v {
				c.LoaderVersion = v
			}
			return c
		})
	})
	ui.Watch(func() string { return a.Create.Get().LoaderVersion }, func(v string, _ string) {
		if v != "" && sig.Peek() != v {
			sig.Set(v)
		}
	})
	parts := ui.SelectBase(sig)
	parts.Trigger.Label("Loader version").Style(selectTr).Children(func() {
		ui.Text(func() string {
			if a.Create.Get().LoadingLoaders {
				return "Loading loader versions..."
			}
			v := sig.Get()
			if v == "" {
				return "No loader version"
			}
			return v
		})
	})
	parts.Popup(func(panel ui.Element) {
		panel.Style(popupPanel)
		for _, v := range a.Create.Peek().LoaderVersions {
			parts.Item(v).Label(v).Style(popupItem).Children(func() { ui.Text(v) })
		}
	})
}

var _ = strings.TrimSpace
var _ = theme.Card
