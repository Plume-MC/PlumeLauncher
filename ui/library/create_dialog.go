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
	createPanel     = s.Of(s.Width(680), s.MaxWidth(s.Percent(94)), s.Radius(16), s.Overflow(s.Clip), s.Background(theme.Card), s.Shadow(s.BoxShadow{Y: 16, Blur: 40, Color: s.RGBA(0, 0, 0, 0.45)}))
	createPanelWide = s.Of(s.Width(s.Percent(94)), s.MaxWidth(1120), s.Height(s.Percent(90)), s.Radius(16), s.Overflow(s.Clip), s.Background(theme.Card), s.Shadow(s.BoxShadow{Y: 16, Blur: 40, Color: s.RGBA(0, 0, 0, 0.45)}))
	createBanner    = s.Of(s.Width(s.Fill), s.Height(188), s.Position(s.Relative), s.Overflow(s.Clip))
	bannerMetaSt    = s.Of(s.Padding(5, 10), s.Radius(12), s.FontSize(13), s.FontWeight(s.Medium), s.Background(theme.BannerScrim), s.TextColor(theme.OnBanner))
	createClose     = s.Of(s.Position(s.Absolute), s.Top(12), s.Right(12), s.Width(36), s.Height(36), s.Radius(18), s.Align(s.Center), s.Justify(s.Center), s.Background(s.RGBA(23, 16, 22, 0.55)), s.TextColor(theme.OnBanner), primitives.LuxeAnimate,
		s.Hover(s.Background(s.RGBA(23, 16, 22, 0.78)), s.Scale(1.04)),
		s.Pressed(s.Scale(0.94)))
	createBody  = s.Of(s.Width(s.Fill), s.Padding(18, 22), s.Gap(14))
	createFoot  = s.Of(s.Width(s.Fill), s.Padding(14, 22), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12))
	nameFieldSt = s.Of(s.Height(44), s.Padding(10, 12), s.Radius(10), s.FontSize(15))
	createP     = s.Of(s.Height(42), s.Padding(8, 22), s.Radius(12), s.FontSize(14))
	createG     = s.Of(s.Height(42), s.Padding(8, 18), s.Radius(12), s.FontSize(14))
	loaderSegSt = s.Of(s.Height(42), s.Padding(8, 12), s.Radius(10), s.FontSize(13), s.FontWeight(s.Bold), s.Grow(1))
)

var loaders = []struct {
	id, label string
}{
	{"vanilla", "Vanilla"},
	{"fabric", "Fabric"},
	{"quilt", "Quilt"},
	{"legacyfabric", "Legacy Fabric"},
	{"forge", "Forge"},
	{"neoforge", "NeoForge"},
}

// CreateDialog is the New Instance modal: the manual form or, when the
// Modrinth source is selected, the modpack browser (like Prism Launcher).
func CreateDialog(a *appmodel.App) {
	panel := s.Dynamic(func() s.Attr {
		if a.Create.Get().Mode == appmodel.CreateModeModrinth {
			return createPanelWide
		}
		return createPanel
	})
	primitives.Modal(a.CreateOpen, panel, func() {
		name := ui.NewSignal(a.Create.Peek().Name)
		ui.Watch(func() string { return name.Get() }, func(v string, _ string) {
			a.Create.Update(func(c appmodel.CreateState) appmodel.CreateState { c.Name = v; return c })
		})
		ui.Watch(func() string { return a.Create.Get().Name }, func(v string, _ string) {
			if name.Peek() != v {
				name.Set(v)
			}
		})
		ui.Show(func() bool { return a.Create.Get().Mode != appmodel.CreateModeModrinth }, func() {
			createManualView(a, name)
		})
		ui.Show(func() bool { return a.Create.Get().Mode == appmodel.CreateModeModrinth }, func() {
			createModrinthView(a, name)
		})
	})
}

// createModeRow switches the New Instance source between the manual form
// and Modrinth modpacks.
func createModeRow(a *appmodel.App) {
	ui.Row().Style(s.Gap(8), s.Padding(8, 22, 0, 22)).Children(func() {
		primitives.SegmentButton("Manual", func() bool {
			return a.Create.Get().Mode != appmodel.CreateModeModrinth
		}, func() { a.SetCreateMode(appmodel.CreateModeManual) })
		primitives.SegmentButton("Modrinth", func() bool {
			return a.Create.Get().Mode == appmodel.CreateModeModrinth
		}, func() { a.SetCreateMode(appmodel.CreateModeModrinth) })
	})
}

// createManualView is the original cover-first manual instance form.
func createManualView(a *appmodel.App, name *ui.Signal[string]) {
	ui.Column().Style(s.Width(s.Fill)).Children(func() {
		createModeRow(a)
		createBannerView(a)
		ui.Column().Style(createBody).Children(func() {
			ui.Column().Style(createBody).Children(func() {
				ui.Column().Style(s.Gap(6)).Children(func() {
					ui.Text("Name").Style(fieldLabel)
					func() {
						el := primitives.Input(name)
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
					ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Wrap(true)).Children(func() {
						for _, l := range loaders {
							id, label := l.id, l.label
							primitives.SegmentContent(label, func() bool { return a.Create.Get().Loader == id }, func() { a.SetCreateLoader(id) }, func() {
								ui.Image(assets.LoaderIcon(id)).Style(s.Width(24), s.Height(24), s.Radius(6))
								ui.Text(label).Style(s.FontSize(13), s.FontWeight(s.Bold))
							}).Style(loaderSegSt, s.Dynamic(func() s.Attr {
								if a.Create.Get().Loader == id {
									return s.Background(theme.Strip)
								}
								return s.Background(theme.MetaStrip)
							}))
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
					primitives.Button("Cancel", primitives.ButtonGhost).Style(createG).OnClick(func() { a.CloseCreate() })
					primitives.ButtonContent("Create", primitives.ButtonPrimary, func() {
						ui.Icon(assets.Icon("plus")).Style(s.Width(16), s.Height(16))
						ui.Text(func() string {
							if a.Create.Get().Creating {
								return "Creating..."
							}
							return "Create"
						})
					}).Style(createP).Disabled(func() bool {
						return !appmodel.CreateCanSubmit(a.Create.Get())
					}).OnClick(func() { a.SubmitCreate() })
				})
			})
		})
	})
}

// createModrinthView hosts the modpack browser inside the New Instance
// dialog: search + filters + results + selected pack detail with the
// version picker and Install modpack action.
func createModrinthView(a *appmodel.App, name *ui.Signal[string]) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Padding(16, 22, 0, 22)).Children(func() {
			ui.Column().Style(s.Gap(2)).Children(func() {
				ui.Text("New instance").Style(s.FontSize(22), s.FontWeight(s.Bold))
				ui.Text("Install a Modrinth modpack as a new instance").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
			})
			primitives.IconButton("Close", func() {
				ui.Icon(assets.Icon("x")).Style(s.Width(18), s.Height(18))
			}).Style(ghostSize).OnClick(func() { a.CloseCreate() })
		})
		createModeRow(a)
		ui.Column().Style(s.Padding(8, 22, 0, 22), s.Gap(6)).Children(func() {
			ui.Text("Name").Style(fieldLabel)
			el := primitives.Input(name)
			el.Element.Style(nameFieldSt, s.Width(s.Fill))
			el.MaxLength(48)
			el.Placeholder("Modpack instance name")
			el.Label("Name")
		})
		ui.Column().Style(s.Padding(6, 22, 0, 22), s.Gap(8)).Children(func() {
			ui.Show(func() bool {
				return a.PackInstall != nil && (a.PackInstall.Get().Active || a.PackInstall.Get().Error != "")
			}, func() {
				packInstallBanner(a)
				packInstallFailed(a)
			})
			modrinthSearchRow(a)
			modrinthSortRow(a)
			modrinthFilterBar(a)
			modrinthErrorRow(a)
		})
		ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.Height(0), s.Gap(16), s.Padding(8, 22, 16, 22), s.Align(s.Start)).Children(func() {
			ui.Box().Style(s.Grow(1), s.Width(0), s.MinWidth(0), s.Height(s.Fill)).Children(func() {
				modrinthResultsPane(a)
			})
			ui.Box().Style(detailPane).Children(func() {
				modrinthDetail(a)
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
		primitives.IconButton("Close", func() {
			ui.Icon(assets.Icon("x")).Style(s.Width(16), s.Height(16))
		}).Style(createClose).OnClick(func() { a.CloseCreate() })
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
	primitives.Select(sig, "Minecraft version", primitives.SelectMedium,
		func() string {
			if a.Create.Get().LoadingVersions {
				return "Loading versions..."
			}
			if v := sig.Get(); v != "" {
				return v
			}
			return "Pick a version"
		},
		func() []primitives.SelectOption[string] {
			var out []primitives.SelectOption[string]
			for _, v := range a.Create.Peek().Versions {
				out = append(out, primitives.SelectOption[string]{Value: v, Label: v})
			}
			return out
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
	primitives.Select(sig, "Loader version", primitives.SelectMedium,
		func() string {
			if a.Create.Get().LoadingLoaders {
				return "Loading loader versions..."
			}
			if v := sig.Get(); v != "" {
				return v
			}
			return "No loader version"
		},
		func() []primitives.SelectOption[string] {
			var out []primitives.SelectOption[string]
			for _, v := range a.Create.Peek().LoaderVersions {
				out = append(out, primitives.SelectOption[string]{Value: v, Label: v})
			}
			return out
		})
}
