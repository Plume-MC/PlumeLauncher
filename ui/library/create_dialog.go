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

// Create is the cover-first New instance card (design concept
// "Cover-first", Fase 12 part 2): a full-bleed scene banner with a
// live name/loader preview on top, then the form on the Card surface
// below. The banner reacts to the draft: typing the name updates the
// title, switching loader cross-fades the scene and medal, and the
// footer explains exactly why Create is still disabled.
var (
	// Shared field styles (used by the detail sheet too).
	fieldLabel   = s.Of(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
	errText      = s.Of(s.FontSize(12), s.TextColor(s.Palette.Danger))
	iconBtn      = s.Of(s.Width(32), s.Height(32), s.Radius(16), s.Align(s.Center), s.Justify(s.Center), primitives.LuxeAnimate, s.Hover(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Scale(0.94)))
	createPanel  = s.Of(s.Width(680), s.MaxWidth(s.Percent(94)), s.Radius(16), s.Overflow(s.Clip), s.Background(theme.Card), s.Shadow(s.BoxShadow{Y: 16, Blur: 40, Color: s.RGBA(0, 0, 0, 0.45)}))
	createBanner = s.Of(s.Width(s.Fill), s.Height(188), s.Position(s.Relative), s.Overflow(s.Clip))
	bannerMetaSt = s.Of(s.Padding(5, 10), s.Radius(12), s.FontSize(13), s.FontWeight(s.Medium), s.Background(theme.BannerScrim), s.TextColor(theme.OnBanner))
	createClose  = s.Of(s.Position(s.Absolute), s.Top(12), s.Right(12), s.Width(36), s.Height(36), s.Radius(18), s.Align(s.Center), s.Justify(s.Center), s.Background(s.RGBA(23, 16, 22, 0.55)), s.TextColor(theme.OnBanner), primitives.LuxeAnimate,
		s.Hover(s.Background(s.RGBA(23, 16, 22, 0.78)), s.Scale(1.04)),
		s.Pressed(s.Scale(0.94)))
	createBody = s.Of(s.Width(s.Fill), s.Padding(18, 22), s.Gap(14))
	createFoot = s.Of(s.Width(s.Fill), s.Padding(14, 22), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12))
	// NameField is the big title input inside the form body.
	nameFieldSt = s.Of(s.Height(44), s.Padding(10, 12), s.Radius(10), s.FontSize(15), s.Background(theme.MetaStrip))
	// CreatePrimary is the wide Create button.
	createPrimarySt = s.Of(s.Height(42), s.Padding(8, 22), s.Radius(12), s.Gap(8), s.Align(s.Center), s.Justify(s.Center), s.FontSize(14), s.FontWeight(s.Bold), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), primitives.LuxeAnimate,
		s.Hover(s.Background(s.Palette.AccentHover), s.Y(-1), s.Scale(1.02), s.Shadow(s.BoxShadow{Y: 6, Blur: 18, Color: s.Palette.Accent.Alpha(0.30)})),
		s.Pressed(s.Y(0), s.Scale(0.97)))
	createGhostSt = s.Of(s.Height(42), s.Padding(8, 18), s.Radius(12), s.Gap(8), s.Align(s.Center), s.Justify(s.Center), s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted), primitives.LuxeAnimate,
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text), s.Y(-1)),
		s.Pressed(s.Y(0), s.Scale(0.97)))
	loaderSegSt = s.Of(s.Height(42), s.Padding(8, 12), s.Radius(10), s.Gap(8), s.Align(s.Center), s.Justify(s.Center), s.Background(theme.MetaStrip), primitives.LuxeAnimate,
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Pressed(s.Scale(0.97)))
	loaderSegOnSt = s.Of(s.Background(theme.Strip), s.TextColor(s.Palette.Text))
	selectTr2     = s.Of(s.Width(s.Fill), s.Height(42), s.Padding(8, 12), s.Radius(10), s.FontSize(14), s.Background(theme.MetaStrip), primitives.LuxeAnimate, s.Hover(s.Background(s.Palette.SurfaceHover)))
	popupPanel2   = s.Of(s.Padding(6), s.Gap(2), s.Radius(12), s.MaxHeight(320), s.Overflow(s.Scroll), s.Background(theme.Popover), primitives.PanelAnimate, s.Enter(s.Opacity(0), s.Y(6)), s.Exit(s.Opacity(0), s.Y(4)))
	popupItem2    = s.Of(s.Padding(8, 10), s.Radius(8), s.FontSize(13), primitives.LuxeAnimate, s.Hover(s.Background(s.Palette.SurfaceHover)))
	createIconBtn = s.Of(s.Width(32), s.Height(32), s.Radius(16), s.Align(s.Center), s.Justify(s.Center), primitives.LuxeAnimate,
		s.Hover(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Scale(0.94)))
	// Classic select/button styles still used by the old detail sheet
	// until the studio rebuild, which replaces them outright.
	selectTr   = s.Of(s.Width(s.Fill), s.Height(38), s.Padding(8, 12), s.Radius(8), s.FontSize(13), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	popupPanel = s.Of(s.Padding(4), s.Gap(2), s.Radius(8), s.MaxHeight(280), s.Overflow(s.Scroll), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	popupItem  = s.Of(s.Padding(4, 8), s.Radius(6), s.FontSize(12), s.Hover(s.Background(s.Palette.SurfaceHover)))
	primaryBtn = s.Of(s.Padding(6, 16), s.Radius(8), s.FontSize(12), s.FontWeight(s.Bold), s.Background(s.Palette.Text), s.TextColor(s.Palette.Background))
)

var loaders = []struct {
	id, label string
}{
	{"vanilla", "Vanilla"},
	{"fabric", "Fabric"},
	{"quilt", "Quilt"},
}

// CreateDialog is the cover-first Create instance modal.
func CreateDialog(a *appmodel.App) {
	primitives.Modal(a.CreateOpen, createPanel, func() {
		name := ui.NewSignal("")
		ui.Watch(func() string { return name.Get() }, func(v string, _ string) {
			a.Create.Update(func(c appmodel.CreateState) appmodel.CreateState { c.Name = v; return c })
		})
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			createBannerView(a)
			ui.Column().Style(createBody).Children(func() {
				ui.Column().Style(s.Gap(6)).Children(func() {
					ui.Text("Name").Style(fieldLabel)
					func() {
						el := ui.TextInputBase(name)
						el.Element.Style(nameFieldSt)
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
				ui.Column().Style(s.Gap(6)).Children(func() {
					ui.Text("Loader").Style(fieldLabel)
					ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
						for _, l := range loaders {
							id, label := l.id, l.label
							ui.ButtonBase().Label(label).Style(loaderSegSt, s.Grow(1), s.Dynamic(func() s.Attr {
								if a.Create.Get().Loader == id {
									return loaderSegOnSt
								}
								return s.Attr{}
							})).OnClick(func() { a.SetCreateLoader(id) }).Children(func() {
								ui.Image(assets.LoaderIcon(id)).Style(s.Width(24), s.Height(24), s.Radius(6))
								ui.Text(label).Style(s.FontSize(13), s.FontWeight(s.Bold))
							})
						}
					})
				})
				ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Start)).Children(func() {
					ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						ui.Column().Style(s.Gap(6)).Children(func() {
							ui.Text("Minecraft version").Style(fieldLabel)
							versionSelect2(a)
						})
					})
					ui.Show(func() bool { return a.Create.Get().Loader != "vanilla" }, func() {
						ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
							ui.Column().Style(s.Gap(6)).Children(func() {
								ui.Text("Loader version").Style(fieldLabel)
								loaderVersionSelect2(a)
							})
						})
					})
				})
				ui.Show(func() bool { return a.Create.Get().Error != "" }, func() {
					ui.Text(func() string { return a.Create.Get().Error }).Style(errText)
				})
				ui.Text("Isolated install under your game data root.").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			})
			ui.Row().Style(createFoot).Children(func() {
				ui.Text(func() string { _ = a.Create.Get(); return createHint(a) }).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.ButtonBase().Label("Cancel").Style(createGhostSt).OnClick(func() { a.CloseCreate() }).Children(func() {
						ui.Text("Cancel")
					})
					ui.ButtonBase().Label("Create").Style(createPrimarySt).Disabled(func() bool {
						return !appmodel.CreateCanSubmit(a.Create.Get())
					}).OnClick(func() { a.SubmitCreate() }).Children(func() {
						ui.Icon(assets.Icon("plus")).Style(s.Width(16), s.Height(16))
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
	})
}

// createHint explains why Create is disabled, in plain words.
func createHint(a *appmodel.App) string {
	st := a.Create.Peek()
	switch {
	case st.Creating:
		return "Creating your instance..."
	case st.LoadingVersions:
		return "Loading versions..."
	case strings.TrimSpace(st.Name) == "":
		return "Add a name to continue"
	case st.Version == "":
		return "Pick a Minecraft version"
	case st.Loader != "vanilla" && st.LoadingLoaders:
		return "Loading loader versions..."
	case st.Loader != "vanilla" && st.LoaderVersion == "":
		return "Pick a loader version"
	}
	return "Ready to create"
}

// createBannerView is the full-bleed cover: stable scene for the
// typed name (falling back to a default seed while empty), loader
// medal, live title, and a meta line with loader accent.
func createBannerView(a *appmodel.App) {
	ui.Box().Style(createBanner).Children(func() {
		ui.Image(func() ui.ImageSource {
			st := a.Create.Get()
			seed := strings.TrimSpace(st.Name)
			if seed == "" {
				seed = "New instance"
			}
			return assets.SceneForID(seed)
		}).Fit(ui.Cover).ContentTransition(ui.ContentTransition{}).Style(s.Width(s.Fill), s.Height(s.Fill))
		// Local scrim behind the text corner only, fading out to the
		// right so the scene stays full-bleed; bone text stays
		// readable on any art.
		ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Bottom(0), s.Width(420), s.Height(140), ui.GradientFill(ui.LinearGradient{From: theme.BannerScrim, To: s.Transparent, Angle: 90, Start: 0.35, End: 1}))
		ui.Box().Style(s.Position(s.Absolute), s.Left(16), s.Bottom(12), s.Width(60), s.Height(60), s.Radius(14), s.Background(theme.BannerMatte), s.Align(s.Center), s.Justify(s.Center), s.Shadow(s.BoxShadow{Y: 4, Blur: 12, Color: s.RGBA(0, 0, 0, 0.35)})).Children(func() {
			ui.Image(func() ui.ImageSource {
				return assets.LoaderIcon(a.Create.Get().Loader)
			}).ContentTransition(ui.ContentTransition{}).Style(s.Width(44), s.Height(44), s.Radius(10))
		})
		ui.Column().Style(s.Position(s.Absolute), s.Left(90), s.Right(52), s.Bottom(14), s.Gap(6)).Children(func() {
			ui.Text(func() string {
				n := strings.TrimSpace(a.Create.Get().Name)
				if n == "" {
					return "New instance"
				}
				return n
			}).Style(s.FontSize(26), s.FontWeight(s.Bold), s.TextColor(theme.OnBanner), s.MaxLines(1))
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.Text(func() string {
					st := a.Create.Get()
					parts := []string{loaderLabel(st.Loader)}
					if st.Version != "" {
						parts = append(parts, st.Version)
					}
					if st.LoaderVersion != "" {
						parts = append(parts, st.LoaderVersion)
					}
					return strings.Join(parts, " \u00b7 ")
				}).Style(bannerMetaSt)
			})
		})
		ui.ButtonBase().Label("Close").Style(createClose).OnClick(func() { a.CloseCreate() }).Children(func() {
			ui.Icon(assets.Icon("x")).Style(s.Width(16), s.Height(16))
		})
	})
}

func versionSelect2(a *appmodel.App) {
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
	parts.Trigger.Label("Minecraft version").Style(selectTr2).Children(func() {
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
		ui.Icon(assets.Icon("chevron-down")).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
	})
	parts.Popup(func(panel ui.Element) {
		panel.Style(popupPanel2)
		for _, v := range a.Create.Peek().Versions {
			parts.Item(v).Label(v).Style(popupItem2).Children(func() { ui.Text(v) })
		}
	})
}

func loaderVersionSelect2(a *appmodel.App) {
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
	parts.Trigger.Label("Loader version").Style(selectTr2).Children(func() {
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
		ui.Icon(assets.Icon("chevron-down")).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
	})
	parts.Popup(func(panel ui.Element) {
		panel.Style(popupPanel2)
		for _, v := range a.Create.Peek().LoaderVersions {
			parts.Item(v).Label(v).Style(popupItem2).Children(func() { ui.Text(v) })
		}
	})
}
