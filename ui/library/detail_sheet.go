package library

import (
	"fmt"
	"strings"

	"plumelauncher/assets"
	"plumelauncher/internal/instances"
	"plumelauncher/internal/platform"
	"plumelauncher/ui/appmodel"
	"plumelauncher/ui/primitives"
	"plumelauncher/ui/theme"

	"github.com/egoist/mygo/plugins/glass"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Instance Detail, rebuilt as the cover-first "studio" (Fase 12 part
// 2): a centered modal whose banner reuses the instance's stable
// scene, then Identity full width and Memory / Display / Launch in
// two columns. Borders are gone; depth comes from surface steps
// (Card, Strip, MetaStrip) the same way as Home. The RAM slider is a
// ui.RangeSlider kept in sync with the two numeric draft fields, and
// preset chips set Max only.
var (
	studioBackdrop = s.Of(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center))
	// Shared field styles (also used by the create dialog).
	fieldLabel   = s.Of(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
	errText      = s.Of(s.FontSize(12), s.TextColor(s.Palette.Danger))
	iconBtn      = s.Of(s.Width(32), s.Height(32), s.Radius(16), s.Align(s.Center), s.Justify(s.Center), primitives.LuxeAnimate, s.Hover(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Scale(0.94)))
	selectTr     = s.Of(s.Width(s.Fill), s.Height(42), s.Padding(8, 12), s.Radius(10), s.FontSize(14), s.Background(theme.MetaStrip), primitives.LuxeAnimate, s.Hover(s.Background(s.Palette.SurfaceHover)))
	popupPanel   = s.Of(s.Padding(6), s.Gap(2), s.Radius(12), s.MaxHeight(320), s.Overflow(s.Scroll), s.Background(theme.Popover), primitives.PanelAnimate, s.Enter(s.Opacity(0), s.Y(6)), s.Exit(s.Opacity(0), s.Y(4)))
	popupItem    = s.Of(s.Padding(8, 10), s.Radius(8), s.FontSize(13), primitives.LuxeAnimate, s.Hover(s.Background(s.Palette.SurfaceHover)))
	studioPanel  = s.Of(s.Width(920), s.MaxWidth(s.Percent(94)), s.MaxHeight(s.Percent(90)), s.Radius(16), s.Overflow(s.Clip), s.Background(theme.Card), s.Shadow(s.BoxShadow{Y: 16, Blur: 40, Color: s.RGBA(0, 0, 0, 0.45)}))
	studioBanner = s.Of(s.Width(s.Fill), s.Height(176), s.Position(s.Relative), s.Overflow(s.Clip))
	studioBody   = s.Of(s.Width(s.Fill), s.Padding(16, 20))
	studioFoot   = s.Of(s.Width(s.Fill), s.Padding(14, 22), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12))
	// Shared field styles. Create has its own 2-suffixed variants.
	sectionTitle = s.Of(s.FontSize(14), s.FontWeight(s.Bold))
	fieldStack   = s.Of(s.Gap(6))
	draftInputSt = s.Of(s.Width(s.Fill), s.Height(42), s.Padding(8, 12), s.Radius(10), s.FontSize(14), s.Background(theme.MetaStrip))
	chipPresetSt = s.Of(s.Height(32), s.Padding(6, 12), s.Radius(16), s.Align(s.Center), s.Justify(s.Center), s.FontSize(12), s.FontWeight(s.Semibold), s.Background(theme.MetaStrip), primitives.LuxeAnimate,
		s.Hover(s.Background(s.Palette.SurfaceHover), s.Y(-1)), s.Pressed(s.Scale(0.96)))
	chipPresetOn = s.Of(s.Background(theme.Strip), s.TextColor(s.Palette.Text))
	btnGhostSt   = s.Of(s.Height(38), s.Padding(8, 14), s.Radius(10), s.Gap(8), s.Align(s.Center), s.Justify(s.Center), s.FontSize(13), s.FontWeight(s.Semibold), s.Background(theme.MetaStrip), primitives.LuxeAnimate,
		s.Hover(s.Background(s.Palette.SurfaceHover), s.Y(-1)), s.Pressed(s.Y(0), s.Scale(0.97)))
	btnSaveSt = s.Of(s.Height(38), s.Padding(8, 20), s.Radius(10), s.Gap(8), s.Align(s.Center), s.Justify(s.Center), s.FontSize(13), s.FontWeight(s.Bold), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), primitives.LuxeAnimate,
		s.Hover(s.Background(s.Palette.AccentHover), s.Y(-1), s.Scale(1.02), s.Shadow(s.BoxShadow{Y: 6, Blur: 16, Color: s.Palette.Accent.Alpha(0.30)})),
		s.Pressed(s.Y(0), s.Scale(0.97)))
	btnDangerSt = s.Of(s.Height(38), s.Padding(8, 14), s.Radius(10), s.Gap(8), s.Align(s.Center), s.Justify(s.Center), s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Danger), primitives.LuxeAnimate,
		s.Hover(s.Background(s.Palette.Danger.Alpha(0.12)), s.Y(-1)), s.Pressed(s.Y(0), s.Scale(0.97)))
	studioCloseSt = s.Of(s.Position(s.Absolute), s.Top(12), s.Right(12), s.Width(36), s.Height(36), s.Radius(18), s.Align(s.Center), s.Justify(s.Center), s.Background(s.RGBA(23, 16, 22, 0.55)), s.TextColor(theme.OnBanner), primitives.LuxeAnimate,
		s.Hover(s.Background(s.RGBA(23, 16, 22, 0.78)), s.Scale(1.04)),
		s.Pressed(s.Scale(0.94)))
)

const (
	standinMinRamMB = 1024
	standinMaxRamMB = 4096
)

// DeleteDialog is the destructive AlertDialog for deleting an instance.
func DeleteDialog(a *appmodel.App) {
	ui.AlertDialog(a.DeleteOpen, "Delete instance?",
		func() string {
			d := a.Delete.Get()
			msg := "This permanently removes " + d.Name + " and its isolated game files."
			if d.Error != "" {
				msg += "\n" + d.Error
			}
			return msg
		},
		ui.AlertButton{Label: "Cancel", OnClick: func() { a.CancelDelete() }},
		ui.AlertButton{Label: "Delete", Destructive: true, OnClick: func() { a.ConfirmDelete() }},
	)
}

// DetailSheet is the cover-first instance studio modal.
func DetailSheet(a *appmodel.App) {
	ui.Watch(func() bool { return a.DetailOpen.Get() }, func(open bool, _ bool) {
		if !open && a.Detail.Peek().Open && appmodel.DetailDirty(a.Detail.Peek()) {
			a.DetailOpen.Set(true)
			a.AskDiscard()
		}
	})
	ui.DialogBase(a.DetailOpen, func(backdrop, panel ui.Element) {
		backdrop.Style(studioBackdrop).Material(glass.Blur{Radius: 12})
		panel.Style(studioPanel, primitives.PanelAnimate, primitives.PanelEnter, primitives.PanelExit)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			detailBanner(a)
			ui.ScrollView().Style(studioBody).Children(func() {
				ui.Column().Style(s.Gap(18)).Children(func() {
					identitySection(a)
					ui.Row().Style(s.Width(s.Fill), s.Gap(20), s.Align(s.Start)).Children(func() {
						ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
							ui.Column().Style(s.Gap(16)).Children(func() {
								memorySection(a)
								launchJavaSection(a)
							})
						})
						ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
							displayLaunchSection(a)
						})
					})
					ui.Show(func() bool { return a.Detail.Get().Error != "" }, func() {
						ui.Text(func() string { return a.Detail.Get().Error }).Style(errText)
					})
				})
			})
			detailFoot(a)
		})
	})
	DiscardDialog(a)
}

func detailBanner(a *appmodel.App) {
	ui.Box().Style(studioBanner).Children(func() {
		ui.Image(func() ui.ImageSource {
			return assets.SceneForID(a.Detail.Get().ID)
		}).Fit(ui.Cover).ContentTransition(ui.ContentTransition{}).Style(s.Width(s.Fill), s.Height(s.Fill))
		// Local scrim behind the text corner only, fading out to
		// the right so the scene stays full-bleed; bone text
		// stays readable on any art (same as Create).
		ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(440), s.Height(176), ui.GradientFill(ui.LinearGradient{From: theme.BannerScrim, To: s.Transparent, Angle: 90, Start: 0.3, End: 1}))
		ui.Box().Style(s.Position(s.Absolute), s.Left(16), s.Bottom(12), s.Width(60), s.Height(60), s.Radius(14), s.Background(theme.BannerMatte), s.Align(s.Center), s.Justify(s.Center), s.Shadow(s.BoxShadow{Y: 4, Blur: 12, Color: s.RGBA(0, 0, 0, 0.35)})).Children(func() {
			ui.Image(func() ui.ImageSource {
				d := a.Detail.Get()
				if bmp := a.Store.Get().Icons[d.ID]; bmp != nil {
					return bmp
				}
				return assets.LoaderIcon(d.Loader)
			}).ContentTransition(ui.ContentTransition{}).Style(s.Width(44), s.Height(44), s.Radius(10))
		})
		ui.Column().Style(s.Position(s.Absolute), s.Left(88), s.Right(52), s.Bottom(12), s.Gap(6)).Children(func() {
			ui.Text(func() string { return a.Detail.Get().Name }).Style(s.FontSize(26), s.FontWeight(s.Bold), s.TextColor(theme.OnBanner), s.MaxLines(1))
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Text(func() string { return loaderLabel(a.Detail.Get().Loader) }).Style(s.Dynamic(func() s.Attr {
					return chipLoaderBanner(instancesLoader(a.Detail.Get().Loader))
				}))
				ui.Text(func() string { return stateLabelText(a.Detail.Get().State) }).Style(s.Dynamic(func() s.Attr {
					return chipStateBanner(instancesState(a.Detail.Get().State))
				}))
				ui.Text(func() string {
					d := a.Detail.Get()
					if d.MCVersion == "" {
						return loaderLabel(d.Loader)
					}
					return d.MCVersion
				}).Style(bannerMetaSt)
			})
		})
		ui.ButtonBase().Label("Close instance details").Style(studioCloseSt).OnClick(func() {
			if appmodel.DetailDirty(a.Detail.Peek()) {
				a.AskDiscard()
				return
			}
			a.CloseDetail()
		}).Children(func() {
			ui.Icon(assets.Icon("x")).Style(s.Width(16), s.Height(16))
		})
	})
}

func identitySection(a *appmodel.App) {
	ui.Column().Style(s.Gap(10)).Children(func() {
		ui.Text("Identity").Style(sectionTitle)
		ui.Row().Style(s.Width(s.Fill), s.Gap(16), s.Align(s.Start)).Children(func() {
			ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Column().Style(fieldStack).Children(func() {
					ui.Text("Name").Style(fieldLabel)
					ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
						rn := ui.NewSignal(a.Detail.Peek().RenameDraft)
						ui.Watch(func() string { return rn.Get() }, func(v string, _ string) {
							a.Detail.Update(func(d appmodel.DetailState) appmodel.DetailState {
								if d.RenameDraft != v {
									d.RenameDraft = v
								}
								return d
							})
						})
						ui.Watch(func() string { return a.Detail.Get().RenameDraft }, func(v string, _ string) {
							if rn.Peek() != v {
								rn.Set(v)
							}
						})
						el := ui.TextInputBase(rn)
						el.Element.Style(s.Width(s.Fill), s.Height(42), s.Padding(8, 12), s.Radius(10), s.FontSize(14), s.Background(theme.MetaStrip))
						el.Label("Instance name").Placeholder("Instance name")
						ui.ButtonBase().Label("Rename instance").Style(btnGhostSt).Disabled(func() bool {
							d := a.Detail.Get()
							return d.RenameBusy || strings.TrimSpace(d.RenameDraft) == ""
						}).OnClick(func() { a.RenameDetail() }).Children(func() {
							ui.Text("Rename")
						})
					})
					ui.Show(func() bool { return a.Detail.Get().RenameError != "" }, func() {
						ui.Text(func() string { return a.Detail.Get().RenameError }).Style(errText)
					})
				})
			})
			ui.Column().Style(fieldStack).Children(func() {
				ui.Text("Instance icon").Style(fieldLabel)
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.ButtonBase().Label("Upload icon").Style(btnGhostSt).Disabled(func() bool {
						return a.Detail.Get().IconBusy
					}).OnClick(func() { pickIcon(a) }).Children(func() {
						ui.Icon(assets.Icon("upload")).Style(s.Width(15), s.Height(15))
						ui.Text("Upload")
					})
					ui.ButtonBase().Label("Clear icon").Style(btnGhostSt).Disabled(func() bool {
						return a.Detail.Get().IconBusy
					}).OnClick(func() { a.ClearIcon(a.Detail.Peek().ID) }).Children(func() {
						ui.Text("Clear")
					})
				})
			})
		})
	})
}

func pickIcon(a *appmodel.App) {
	go func() {
		paths, err := mygoDialogOpen()
		if err != nil || len(paths) == 0 {
			return
		}
		id := a.Detail.Peek().ID
		a.PostUI(func() { a.SetIconFromFile(id, paths[0]) })
	}()
}

// ramCapMB returns the slider ceiling for this machine.
func ramCapMB(a *appmodel.App) float64 {
	if a.System != nil {
		if capMB := a.System.RAMCapMB(); capMB > 0 {
			return float64(capMB)
		}
	}
	if total, ok := platform.TotalRAMMB(); ok && total > 0 {
		return float64(total)
	}
	return 16384
}

func ramStandin(a *appmodel.App, key string) (int, bool) {
	// The draft is "" when the instance inherits the launcher default.
	// Slider and labels show the effective value computed here.
	def := instances.DefaultLauncherDefaults()
	cur := ""
	if a.System != nil {
		d := a.System.GetSettings()
		if d.DefaultMinRamMB > 0 && d.DefaultMaxRamMB > 0 {
			def = d
		}
	}
	switch key {
	case "minRamMB":
		cur = a.Detail.Peek().Draft.MinRamMB
		if cur == "" {
			return def.DefaultMinRamMB, true
		}
	case "maxRamMB":
		cur = a.Detail.Peek().Draft.MaxRamMB
		if cur == "" {
			return def.DefaultMaxRamMB, true
		}
	}
	n, err := parseRAM(cur)
	if err != nil {
		return 0, false
	}
	return n, false
}

func parseRAM(s string) (int, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, fmt.Errorf("empty")
	}
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, fmt.Errorf("not a number")
		}
		n = n*10 + int(r-'0')
	}
	return n, nil
}

func ramLabel(mb int) string {
	if mb >= 1024 && mb%1024 == 0 {
		return fmt.Sprintf("%d GB", mb/1024)
	}
	if mb >= 1024 {
		return fmt.Sprintf("%.1f GB", float64(mb)/1024)
	}
	return fmt.Sprintf("%d MB", mb)
}

func ramRangeText(a *appmodel.App) string {
	minMB, _ := ramStandin(a, "minRamMB")
	maxMB, _ := ramStandin(a, "maxRamMB")
	capMB := ramCapMB(a)
	return fmt.Sprintf("%s - %s of %s", ramLabel(minMB), ramLabel(maxMB), ramLabel(int(capMB)))
}

func memorySection(a *appmodel.App) {
	ui.Column().Style(s.Gap(10)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
			ui.Text("Memory").Style(sectionTitle)
			ui.Text(func() string { _ = a.Detail.Get(); return ramRangeText(a) }).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		})
		ramSlider(a)
		ramPresets(a)
		ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			ui.Box().Style(s.Grow(1), s.Width(0)).Children(func() { draftField(a, "Min RAM (MB)", "minRamMB", "Default (1 GB)") })
			ui.Box().Style(s.Grow(1), s.Width(0)).Children(func() { draftField(a, "Max RAM (MB)", "maxRamMB", "Default (4 GB)") })
		})
	})
}

func ramSlider(a *appmodel.App) {
	capMB := ramCapMB(a)
	seed := func() (float64, float64) {
		mn, _ := ramStandin(a, "minRamMB")
		mx, _ := ramStandin(a, "maxRamMB")
		return clampRAM(float64(mn), capMB), clampRAM(float64(mx), capMB)
	}
	mn, mx := seed()
	minSig := ui.NewSignal(mn)
	maxSig := ui.NewSignal(mx)
	// Slider -> draft only when the user moves a knob. The numbers
	// are written only when the pair differs from what the draft
	// stands for, so merely opening the sheet never dirties it.
	ui.Watch(func() [2]float64 { return [2]float64{minSig.Get(), maxSig.Get()} }, func(v [2]float64, _ [2]float64) {
		mn, _ := ramStandin(a, "minRamMB")
		mx, _ := ramStandin(a, "maxRamMB")
		if int(v[0]) == mn && int(v[1]) == mx {
			return
		}
		a.UpdateDetailDraft(func(d *appmodel.SettingsDraft) {
			d.MinRamMB = fmt.Sprintf("%d", int(v[0]))
			d.MaxRamMB = fmt.Sprintf("%d", int(v[1]))
		})
	})
	// Draft -> slider when numeric fields or presets change the draft.
	ui.Watch(func() appmodel.SettingsDraft { return a.Detail.Get().Draft }, func(v appmodel.SettingsDraft, _ appmodel.SettingsDraft) {
		mn, mx := seed()
		if minSig.Peek() != mn {
			minSig.Set(mn)
		}
		if maxSig.Peek() != mx {
			maxSig.Set(mx)
		}
	})
	ui.RangeSlider(minSig, maxSig, 512, capMB, 256).Label("Memory (MB)").Style(s.Width(s.Fill), s.Height(36))
}

func clampRAM(v, capMB float64) float64 {
	if v < 512 {
		return 512
	}
	if v > capMB {
		return capMB
	}
	return v
}

func ramPresets(a *appmodel.App) {
	presets := []struct {
		label string
		mb    int
	}{
		{"2 GB", 2048}, {"4 GB", 4096}, {"8 GB", 8192},
	}
	ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
		ui.Text("Max").Style(fieldLabel)
		for _, p := range presets {
			mb, label := p.mb, p.label
			isOn := func() bool {
				cur, _ := ramStandin(a, "maxRamMB")
				return cur == mb
			}
			ui.ButtonBase().Label(label).Style(chipPresetSt, s.Dynamic(func() s.Attr {
				_ = a.Detail.Get()
				if isOn() {
					return chipPresetOn
				}
				return s.Attr{}
			})).OnClick(func() {
				a.UpdateDetailDraft(func(d *appmodel.SettingsDraft) { d.MaxRamMB = fmt.Sprintf("%d", mb) })
			}).Children(func() {
				ui.Text(label)
			})
		}
		ui.Text("Sets max only. Min stays as entered.").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
	})
}

func launchJavaSection(a *appmodel.App) {
	ui.Column().Style(s.Gap(10)).Children(func() {
		ui.Text("Java").Style(sectionTitle)
		ui.Column().Style(fieldStack).Children(func() {
			ui.Text("Java runtime").Style(fieldLabel)
			javaSelect(a)
		})
		ui.Show(func() bool { return a.Detail.Get().JavaCustom }, func() {
			ui.Column().Style(s.Gap(6)).Children(func() {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					sig := ui.NewSignal(a.Detail.Peek().JavaCustomDraft)
					ui.Watch(func() string { return sig.Get() }, func(v string, _ string) {
						a.SetJavaCustomDraft(v)
					})
					el := ui.TextInputBase(sig)
					el.Element.Style(s.Grow(1), s.Width(0), draftInputSt)
					el.Label("Custom Java path").Placeholder("/path/to/java")
					el.OnSubmit(func() { a.VerifyJavaPath() })
					ui.ButtonBase().Label("Verify").Style(btnGhostSt).Disabled(func() bool {
						return a.Detail.Get().JavaVerifying
					}).OnClick(func() { a.VerifyJavaPath() }).Children(func() {
						ui.Text(func() string {
							if a.Detail.Get().JavaVerifying {
								return "Checking..."
							}
							return "Verify"
						})
					})
				})
				ui.Show(func() bool { return a.Detail.Get().JavaVerifyErr != "" }, func() {
					ui.Text(func() string { return a.Detail.Get().JavaVerifyErr }).Style(errText)
				})
				ui.Show(func() bool { return a.Detail.Get().JavaVerifyInfo != "" }, func() {
					ui.Text(func() string { return a.Detail.Get().JavaVerifyInfo }).Style(s.FontSize(12), s.TextColor(s.Palette.Success))
				})
			})
		})
		ui.Show(func() bool { return a.Detail.Get().RequiredJava > 0 }, func() {
			ui.Text(func() string {
				return "Minecraft " + a.Detail.Get().MCVersion + " needs Java " + itoa(a.Detail.Get().RequiredJava) + " or newer."
			}).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		})
	})
}

// javaSelectValue maps the draft to the select value: the saved path,
// "__custom__" while custom mode is on, else "" (auto).
func javaSelectValue(a *appmodel.App) string {
	d := a.Detail.Peek()
	if d.JavaCustom {
		return "__custom__"
	}
	return d.Draft.JavaPath
}

func javaSelectLabel(a *appmodel.App, v string) string {
	_ = a.Detail.Get()
	if v == "__custom__" {
		return "Custom path..."
	}
	if v == "" {
		return "Default (auto)"
	}
	for _, o := range a.Detail.Peek().JavaOptions {
		if o.Value == v {
			return o.Label
		}
	}
	return v
}

func javaSelect(a *appmodel.App) {
	sig := ui.NewSignal(javaSelectValue(a))
	ui.Watch(func() string { return sig.Get() }, func(v string, _ string) {
		if v == "__custom__" {
			a.SetJavaCustomMode(true)
			return
		}
		if a.Detail.Peek().JavaCustom {
			a.SetJavaCustomMode(false)
		}
		a.UpdateDetailDraft(func(d *appmodel.SettingsDraft) { d.JavaPath = v })
	})
	ui.Watch(func() string {
		d := a.Detail.Get()
		if d.JavaCustom {
			return "__custom__"
		}
		return d.Draft.JavaPath
	}, func(v string, _ string) {
		if sig.Peek() != v {
			sig.Set(v)
		}
	})
	parts := ui.SelectBase(sig)
	parts.Trigger.Label("Java runtime").Style(selectTr).Children(func() {
		ui.Text(func() string { return javaSelectLabel(a, sig.Get()) })
		ui.Icon(assets.Icon("chevron-down")).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
	})
	parts.Popup(func(panel ui.Element) {
		panel.Style(popupPanel)
		// Popup items are rebuilt when options load: read via Peek so
		// the panel lists whatever is currently known.
		for _, o := range a.Detail.Peek().JavaOptions {
			v, label := o.Value, o.Label
			parts.Item(v).Label(label).Style(popupItem).Children(func() { ui.Text(label) })
		}
		if len(a.Detail.Peek().JavaOptions) == 0 {
			parts.Item("").Label("Default (auto)").Style(popupItem).Children(func() { ui.Text("Default (auto)") })
			parts.Item("__custom__").Label("Custom path...").Style(popupItem).Children(func() { ui.Text("Custom path...") })
		}
	})
}

func displayLaunchSection(a *appmodel.App) {
	ui.Column().Style(s.Gap(16)).Children(func() {
		ui.Column().Style(s.Gap(10)).Children(func() {
			ui.Text("Display").Style(sectionTitle)
			ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				ui.Box().Style(s.Grow(1), s.Width(0)).Children(func() { draftField(a, "Width", "resolutionW", "Default (854)") })
				ui.Box().Style(s.Grow(1), s.Width(0)).Children(func() { draftField(a, "Height", "resolutionH", "Default (480)") })
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				ui.Box().Style(s.Grow(1), s.Width(0)).Children(func() {
					ui.Column().Style(fieldStack).Children(func() {
						ui.Text("Window mode").Style(fieldLabel)
						draftSelect(a, "windowMode", []string{"", "Windowed", "Fullscreen", "Borderless"}, func(v string) string {
							if v == "" {
								return "Default"
							}
							return v
						})
					})
				})
				ui.Box().Style(s.Grow(1), s.Width(0)).Children(func() {
					ui.Column().Style(fieldStack).Children(func() {
						ui.Text("Graphics (GPU)").Style(fieldLabel)
						draftSelect(a, "gpuPreference", []string{"", "auto", "discrete", "integrated"}, func(v string) string {
							if v == "" {
								return "Default"
							}
							return strings.ToUpper(v[:1]) + v[1:]
						})
					})
				})
			})
		})
		ui.Column().Style(s.Gap(10)).Children(func() {
			ui.Text("Launch").Style(sectionTitle)
			draftField(a, "JVM arguments", "jvmArgs", "Default (none)")
			draftField(a, "Wrapper command", "wrapperCommand", "Default (none)")
		})
	})
}

func draftField(a *appmodel.App, label, key, placeholder string) {
	ui.Column().Style(fieldStack).Children(func() {
		ui.Text(label).Style(fieldLabel)
		sig := ui.NewSignal(draftValue(a.Detail.Peek().Draft, key))
		ui.Watch(func() string { return sig.Get() }, func(v string, _ string) {
			a.UpdateDetailDraft(func(d *appmodel.SettingsDraft) { setDraftValue(d, key, v) })
		})
		ui.Watch(func() string { return draftValue(a.Detail.Get().Draft, key) }, func(v string, _ string) {
			if sig.Peek() != v {
				sig.Set(v)
			}
		})
		el := ui.TextInputBase(sig)
		el.Element.Style(draftInputSt)
		el.Label(label).Placeholder(placeholder)
		el.OnSubmit(func() {
			st := a.Detail.Peek()
			if appmodel.DetailDirty(st) && st.Busy == "" {
				a.SaveDetail()
			}
		})
	})
}

func draftSelect(a *appmodel.App, key string, choices []string, label func(string) string) {
	sig := ui.NewSignal(draftValue(a.Detail.Peek().Draft, key))
	ui.Watch(func() string { return sig.Get() }, func(v string, _ string) {
		a.UpdateDetailDraft(func(d *appmodel.SettingsDraft) { setDraftValue(d, key, v) })
	})
	ui.Watch(func() string { return draftValue(a.Detail.Get().Draft, key) }, func(v string, _ string) {
		if sig.Peek() != v {
			sig.Set(v)
		}
	})
	parts := ui.SelectBase(sig)
	parts.Trigger.Label(key).Style(selectTr).Children(func() {
		ui.Text(func() string { return label(sig.Get()) })
		ui.Icon(assets.Icon("chevron-down")).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
	})
	parts.Popup(func(panel ui.Element) {
		panel.Style(popupPanel)
		for _, c := range choices {
			parts.Item(c).Label(label(c)).Style(popupItem).Children(func() { ui.Text(label(c)) })
		}
	})
}

func detailFoot(a *appmodel.App) {
	ui.Row().Style(studioFoot).Children(func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.ButtonBase().Label("Open folder").Style(btnGhostSt).OnClick(func() {
				a.OpenInstanceFolder(a.Detail.Peek().ID)
			}).Children(func() {
				ui.Icon(assets.Icon("folder-open")).Style(s.Width(15), s.Height(15))
				ui.Text("Open folder")
			})
			ui.ButtonBase().Label("Delete instance").Style(btnDangerSt).OnClick(func() {
				d := a.Detail.Peek()
				a.CloseDetail()
				a.RequestDelete(d.ID, d.Name)
			}).Children(func() {
				ui.Text("Delete")
			})
		})
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Show(func() bool { return appmodel.DetailDirty(a.Detail.Get()) }, func() {
				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Box().Style(s.Width(8), s.Height(8), s.Radius(4), s.Background(s.Palette.Accent), primitives.FadeAnimate, primitives.FadeEnter, primitives.FadeExit)
					ui.Text(func() string {
						return itoa(dirtyCount(a.Detail.Peek())) + " unsaved"
					}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				})
			})
			ui.ButtonBase().Label("Revert changes").Style(btnGhostSt).Disabled(func() bool {
				d := a.Detail.Get()
				return !appmodel.DetailDirty(d) || d.Busy != ""
			}).OnClick(func() {
				a.Detail.Update(func(d appmodel.DetailState) appmodel.DetailState { d.Draft = d.Saved; return d })
			}).Children(func() {
				ui.Text("Revert")
			})
			ui.ButtonBase().Label("Save settings").Style(btnSaveSt).Disabled(func() bool {
				d := a.Detail.Get()
				return !appmodel.DetailDirty(d) || d.Busy != ""
			}).OnClick(func() { a.SaveDetail() }).Children(func() {
				ui.Text(func() string {
					if a.Detail.Get().Busy == "save" {
						return "Saving..."
					}
					return "Save"
				})
			})
		})
	})
}

func dirtyCount(d appmodel.DetailState) int {
	n := 0
	if d.Draft.MinRamMB != d.Saved.MinRamMB {
		n++
	}
	if d.Draft.MaxRamMB != d.Saved.MaxRamMB {
		n++
	}
	if d.Draft.ResolutionW != d.Saved.ResolutionW {
		n++
	}
	if d.Draft.ResolutionH != d.Saved.ResolutionH {
		n++
	}
	if d.Draft.JavaPath != d.Saved.JavaPath {
		n++
	}
	if d.Draft.JVMArgs != d.Saved.JVMArgs {
		n++
	}
	if d.Draft.WindowMode != d.Saved.WindowMode {
		n++
	}
	if d.Draft.GPUPreference != d.Saved.GPUPreference {
		n++
	}
	if d.Draft.WrapperCommand != d.Saved.WrapperCommand {
		n++
	}
	return n
}
