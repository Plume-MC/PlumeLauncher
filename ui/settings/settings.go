// Package settings is the Settings sheet: sidebar with General, Java,
// Data and About sections, plus the A-6 reduced-motion choice.
package settings

import (
	"strings"

	"plumelauncher/assets"
	"plumelauncher/internal/services"
	"plumelauncher/ui/appmodel"
	"plumelauncher/ui/primitives"
	"plumelauncher/ui/theme"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	panel      = s.Of(s.Width(720), s.MaxWidth(720), s.Height(s.Percent(90)), s.MaxHeight(720), s.Radius(12), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Shadow(s.BoxShadow{Y: 8, Blur: 28, Color: s.RGBA(0, 0, 0, 0.40)}))
	header     = s.Of(s.Width(s.Fill), s.Padding(14, 20), s.Align(s.Center), s.Justify(s.SpaceBetween), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))
	bodyRow    = s.Of(s.Width(s.Fill), s.Grow(1), s.Height(0))
	navCol     = s.Of(s.Width(140), s.Height(s.Fill), s.Padding(8), s.Gap(4), s.BorderWidth(0, 1, 0, 0), s.BorderColor(s.Palette.Border))
	navBtn     = s.Of(s.Width(s.Fill), s.Padding(8, 10), s.Radius(8), s.Gap(8), s.Align(s.Center), s.Justify(s.Start), s.FontSize(12), s.FontWeight(s.Medium), s.Hover(s.Background(s.Palette.SurfaceHover)))
	navOn      = s.Of(s.Background(s.Palette.Accent.Alpha(0.12)), s.TextColor(s.Palette.Accent))
	navOff     = s.Of(s.TextColor(s.Palette.TextMuted))
	contentCol = s.Of(s.Grow(1), s.Width(0), s.Height(s.Fill), s.Padding(18, 20), s.Gap(14))
	footer     = s.Of(s.Width(s.Fill), s.Padding(10, 20), s.Align(s.Center), s.Justify(s.SpaceBetween), s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border))
	sectionTtl = s.Of(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
	fieldStack = s.Of(s.Gap(4))
	card       = s.Of(s.Width(s.Fill), s.Padding(14), s.Gap(8), s.Radius(8), s.Background(theme.Card), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	inputSt    = s.Of(s.Width(s.Fill), s.Height(34), s.Padding(6, 10), s.Radius(8), s.FontSize(12), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	selectSt   = s.Of(s.Width(s.Fill), s.Height(34), s.Padding(6, 10), s.Radius(8), s.FontSize(12), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(6), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Hover(s.Background(s.Palette.SurfaceHover)))
	selectTxt  = s.Of(s.FontSize(12), s.Grow(1), s.TextAlign(s.Start))
	popupSt    = s.Of(s.Padding(4), s.Gap(2), s.Radius(8), s.MaxHeight(220), s.Overflow(s.Scroll), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	itemSt     = s.Of(s.Padding(4, 8), s.Radius(6), s.FontSize(12), s.Hover(s.Background(s.Palette.SurfaceHover)))
	ghostBtn   = s.Of(s.Padding(5, 12), s.Radius(8), s.FontSize(12), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Hover(s.Background(s.Palette.SurfaceHover)))
	smallBtn   = s.Of(s.Padding(3, 9), s.Radius(6), s.FontSize(11), s.FontWeight(s.Medium), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Hover(s.Background(s.Palette.SurfaceHover)))
	primaryBtn = s.Of(s.Padding(5, 14), s.Radius(8), s.FontSize(12), s.FontWeight(s.Bold), s.Background(s.Palette.Text), s.TextColor(s.Palette.Background))
	iconBtn    = s.Of(s.Width(28), s.Height(28), s.Radius(6), s.Align(s.Center), s.Justify(s.Center), s.Hover(s.Background(s.Palette.SurfaceHover)))
	smallMuted = s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
	errSt      = s.Of(s.FontSize(12), s.TextColor(s.Palette.Danger))
	noticeSt   = s.Of(s.FontSize(11), s.TextColor(s.Palette.Success))
	warnSt     = s.Of(s.FontSize(11), s.TextColor(s.Palette.Warning))
	toggleRow  = s.Of(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8))
	toggleSub  = s.Of(s.Gap(6), s.Padding(0, 0, 0, 10), s.BorderWidth(0, 0, 0, 1), s.BorderColor(s.Palette.Border))
	javaRow    = s.Of(s.Width(s.Fill), s.Padding(8, 10), s.Gap(8), s.Align(s.Center), s.Radius(8), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface))
	badgeSt    = s.Of(s.Padding(1, 6), s.Radius(4), s.FontSize(9), s.FontWeight(s.Medium), s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.TextMuted))
	badgeSel   = s.Of(s.Padding(1, 6), s.Radius(4), s.FontSize(9), s.FontWeight(s.Medium), s.Background(s.Palette.Accent.Alpha(0.18)), s.TextColor(s.Palette.Accent))
	monoSt     = s.Of(s.Font(theme.FontMono), s.FontSize(10), s.TextColor(s.Palette.TextMuted))
	dlCard     = s.Of(s.Width(s.Fill), s.Padding(10), s.Gap(6), s.Radius(8), s.Background(theme.Card), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
)

var navItems = []struct {
	label string
	icon  string
}{
	{"General", "settings"},
	{"Java", "coffee"},
	{"Data", "folder-open"},
	{"About", "info-circle"},
}

var supportedMajors = []int{25, 21, 17, 8}

// Sheet is the Settings modal.
func Sheet(a *appmodel.App) {
	// Backdrop click / Escape closes through the open signal directly,
	// bypassing the dirty check on the close button: reopen behind the
	// discard confirmation so a dirty draft is never dropped silently.
	ui.Watch(func() bool { return a.SettingsOpen.Get() }, func(open bool, _ bool) {
		if !open && a.Settings.Peek().Open && appmodel.SettingsDirty(a.Settings.Peek()) {
			a.SettingsOpen.Set(true)
			a.AskSettingsDiscard()
		}
	})
	primitives.Modal(a.SettingsOpen, panel, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Row().Style(header).Children(func() {
				ui.Column().Style(s.Gap(2)).Children(func() {
					ui.Text("Settings").Style(s.FontSize(14), s.FontWeight(s.Bold))
					ui.Show(func() bool { return appmodel.SettingsDirty(a.Settings.Get()) }, func() {
						ui.Text("Unsaved changes").Style(s.FontSize(11), s.TextColor(s.Palette.Warning))
					})
				})
				ui.ButtonBase().Label("Close settings").Style(iconBtn).OnClick(func() {
					if appmodel.SettingsDirty(a.Settings.Peek()) {
						a.AskSettingsDiscard()
						return
					}
					a.CloseSettings()
				}).Children(func() {
					ui.Icon(assets.Icon("x")).Style(s.Width(14), s.Height(14))
				})
			})
			ui.Row().Style(bodyRow).Children(func() {
				ui.Column().Style(navCol).Children(func() {
					for i, item := range navItems {
						idx := i
						ui.ButtonBase().Label(item.label).Style(navBtn, s.Dynamic(func() s.Attr {
							if a.Settings.Get().Tab == idx {
								return navOn
							}
							return navOff
						})).OnClick(func() { a.SetSettingsTab(idx) }).Children(func() {
							ui.Icon(assets.Icon(item.icon)).Style(s.Width(14), s.Height(14))
							ui.Text(item.label)
						})
					}
				})
				ui.ScrollView().Style(contentCol).Children(func() {
					ui.Show(func() bool { return a.Settings.Get().Tab == 0 }, func() { generalTab(a) })
					ui.Show(func() bool { return a.Settings.Get().Tab == 1 }, func() { javaTab(a) })
					ui.Show(func() bool { return a.Settings.Get().Tab == 2 }, func() { dataTab(a) })
					ui.Show(func() bool { return a.Settings.Get().Tab == 3 }, func() { aboutTab() })
					ui.Show(func() bool { return a.Settings.Get().Error != "" }, func() {
						ui.Text(func() string { return a.Settings.Get().Error }).Style(errSt)
					})
				})
			})
			ui.Row().Style(footer).Children(func() {
				ui.Show(func() bool { return a.Settings.Get().Toast != "" }, func() {
					ui.Text(func() string { return a.Settings.Get().Toast }).Style(s.Of(s.FontSize(11), s.TextColor(s.Palette.Success)))
				})
				ui.ButtonBase().Label("Save settings").Style(primaryBtn).Disabled(func() bool {
					s := a.Settings.Get()
					return !appmodel.SettingsDirty(s) || s.Busy != ""
				}).OnClick(func() { a.SaveSettings() }).Children(func() {
					ui.Text(func() string {
						if a.Settings.Get().Busy == "save" {
							return "Saving..."
						}
						return "Save settings"
					})
				})
			})
		})
	})
	DiscardDialog(a)
	JavaDeleteDialog(a)
}

// JavaDeleteDialog confirms deleting a downloaded JDK runtime.
func JavaDeleteDialog(a *appmodel.App) {
	ui.AlertDialog(a.JavaDeleteOpen, "Delete Java runtime?",
		func() string {
			major := a.Settings.Get().JavaDeleteMajor
			return "This removes the downloaded Java " + itoa(major) + " runtime from this device. Instances that need it will use another Java or ask you to install one."
		},
		ui.AlertButton{Label: "Cancel", OnClick: func() { a.CancelDeleteManagedJava() }},
		ui.AlertButton{Label: "Delete", Destructive: true, OnClick: func() { a.ConfirmDeleteManagedJava() }},
	)
}

// DiscardDialog confirms closing dirty settings.
func DiscardDialog(a *appmodel.App) {
	ui.AlertDialog(a.SettingsDiscardOpen, "Discard unsaved settings?", "Your launcher settings changes will be lost.",
		ui.AlertButton{Label: "Keep editing", OnClick: func() { a.CancelSettingsDiscard() }},
		ui.AlertButton{Label: "Discard", Destructive: true, OnClick: func() { a.DiscardSettingsClose() }},
	)
}

func generalTab(a *appmodel.App) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Column().Style(card).Children(func() {
			ui.Text("APPEARANCE").Style(sectionTtl)
			ui.Row().Style(s.Gap(12)).Children(func() {
				box(func() {
					selectField("Theme", []string{"dark", "light"}, capitalize, func() string {
						return a.Settings.Get().Draft.Theme
					}, func(v string) { a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.Theme = v }) })
				})
				box(func() {
					selectField("Close action", []string{"keep_open", "minimize"}, closeActionLabel, func() string {
						return a.Settings.Get().Draft.CloseAction
					}, func(v string) { a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.CloseAction = v }) })
				})
			})
			ui.Row().Style(s.Gap(12)).Children(func() {
				box(func() {
					selectField("Reduce motion", []string{"follow-system", "reduced", "full"}, motionLabel, func() string {
						return a.Settings.Get().MotionMode
					}, func(v string) { a.SetMotionMode(v) })
				})
				box(func() {
					selectField("Renderer", []string{"auto", "cpu", "gpu"}, rendererLabel, func() string {
						return a.Settings.Get().RendererMode
					}, func(v string) { a.SetRendererMode(v) })
					ui.Text(func() string {
						return "Active: " + a.Settings.Get().RendererActive + " — restart to apply changes."
					}).Style(smallMuted)
				})
			})
		})
		ui.Column().Style(card).Children(func() {
			ui.Text("GLOBAL INSTANCES").Style(sectionTtl)
			ui.Text("Applied when you create a new instance.").Style(smallMuted)
			ui.Row().Style(s.Gap(12)).Children(func() {
				box(func() {
					selectField("Window mode", []string{"Windowed", "Fullscreen", "Borderless"}, capitalize, func() string {
						return a.Settings.Get().Draft.WindowMode
					}, func(v string) { a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.WindowMode = v }) })
				})
				box(func() {
					selectField("GPU preference", []string{"auto", "discrete", "integrated"}, capitalize, func() string {
						return a.Settings.Get().Draft.GPUPreference
					}, func(v string) { a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.GPUPreference = v }) })
				})
			})
			ui.Row().Style(s.Gap(12)).Children(func() {
				box(func() {
					textField(a, "Default width", func() string { return a.Settings.Get().Draft.DefaultResolutionW }, func(v string) {
						a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.DefaultResolutionW = v })
					})
				})
				box(func() {
					textField(a, "Default height", func() string { return a.Settings.Get().Draft.DefaultResolutionH }, func(v string) {
						a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.DefaultResolutionH = v })
					})
				})
			})
		})
		ui.Column().Style(card).Children(func() {
			ui.Text("MEMORY").Style(sectionTtl)
			ui.Row().Style(s.Gap(12)).Children(func() {
				box(func() {
					textField(a, "Min RAM (MB)", func() string { return a.Settings.Get().Draft.DefaultMinRamMB }, func(v string) {
						a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.DefaultMinRamMB = v })
					})
				})
				box(func() {
					textField(a, "Max RAM (MB)", func() string { return a.Settings.Get().Draft.DefaultMaxRamMB }, func(v string) {
						a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.DefaultMaxRamMB = v })
					})
				})
			})
		})
		ui.Column().Style(card).Children(func() {
			ui.Text("DISCORD RICH PRESENCE").Style(sectionTtl)
			ui.Text("Show your Minecraft activity on your Discord profile. Applies the next time you launch an instance.").Style(smallMuted)
			enabled := func() bool { return a.Settings.Get().Draft.DiscordPresenceEnabled }
			toggleRowOf("Show activity in Discord", enabled, func(v bool) {
				a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.DiscordPresenceEnabled = v })
			}, false, func() bool { return false })
			ui.Column().Style(toggleSub, s.Padding(0, 0, 0, 12)).Children(func() {
				toggleRowOf("Instance name", func() bool { return a.Settings.Get().Draft.DiscordShowInstance }, func(v bool) {
					a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.DiscordShowInstance = v })
				}, true, func() bool { return !enabled() })
				toggleRowOf("Minecraft version", func() bool { return a.Settings.Get().Draft.DiscordShowVersion }, func(v bool) {
					a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.DiscordShowVersion = v })
				}, true, func() bool { return !enabled() })
				toggleRowOf("Mod loader (Fabric/Quilt)", func() bool { return a.Settings.Get().Draft.DiscordShowLoader }, func(v bool) {
					a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.DiscordShowLoader = v })
				}, true, func() bool { return !enabled() })
				toggleRowOf("Elapsed time", func() bool { return a.Settings.Get().Draft.DiscordShowElapsed }, func(v bool) {
					a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.DiscordShowElapsed = v })
				}, true, func() bool { return !enabled() })
				toggleRowOf("Server address", func() bool { return a.Settings.Get().Draft.DiscordShowServer }, func(v bool) {
					a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.DiscordShowServer = v })
				}, true, func() bool { return !enabled() })
				toggleRowOf("Server port", func() bool { return a.Settings.Get().Draft.DiscordShowServerPort }, func(v bool) {
					a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.DiscordShowServerPort = v })
				}, true, func() bool {
					return !enabled() || !a.Settings.Get().Draft.DiscordShowServer
				})
			})
			ui.Show(func() bool { return a.Settings.Get().Presence != "" }, func() {
				ui.Text(func() string { return "Discord: " + presenceLabel(a.Settings.Get().Presence) }).Style(smallMuted)
			})
			presencePreview(a)
		})
	})
}

func presencePreview(a *appmodel.App) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(6), s.Padding(10), s.Radius(8), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Children(func() {
		ui.Text("PREVIEW").Style(sectionTtl)
		ui.Row().Style(s.Gap(10), s.Align(s.Start)).Children(func() {
			ui.Image(assets.PlumeMark()).Style(s.Width(48), s.Height(48), s.Radius(8))
			ui.Column().Style(s.Gap(2), s.Grow(1)).Children(func() {
				ui.Text("Plume Launcher").Style(s.FontSize(12), s.FontWeight(s.Bold))
				ui.Show(func() bool { return len(a.Store.Get().Instances) > 0 }, func() {
					ui.Text(func() string { return previewDetails(a) }).Style(s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted)))
					ui.Text(func() string { return previewState(a) }).Style(s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted)))
					ui.Show(func() bool { return a.Settings.Get().Draft.DiscordShowElapsed }, func() {
						ui.Text("elapsed time").Style(smallMuted)
					})
				}, func() {
					ui.Text("Create an instance to preview activity.").Style(smallMuted)
				})
			})
		})
		ui.Show(func() bool { return !a.Settings.Get().Draft.DiscordPresenceEnabled }, func() {
			ui.Text("Presence is off, so nothing is shown on Discord.").Style(smallMuted)
		})
	})
}

func previewDetails(a *appmodel.App) string {
	if !a.Settings.Get().Draft.DiscordShowInstance {
		return ""
	}
	insts := a.Store.Get().Instances
	if len(insts) == 0 {
		return ""
	}
	return insts[0].Name
}

func previewState(a *appmodel.App) string {
	d := a.Settings.Get().Draft
	insts := a.Store.Get().Instances
	if len(insts) == 0 {
		return ""
	}
	inst := insts[0]
	var parts []string
	if d.DiscordShowServer {
		srv := "play.example.com"
		if d.DiscordShowServerPort {
			srv += ":25565"
		}
		parts = append(parts, srv)
	}
	if d.DiscordShowVersion && inst.MCVersion != "" {
		parts = append(parts, "Minecraft "+inst.MCVersion)
	}
	if d.DiscordShowLoader {
		if label := loaderLabel(string(inst.Loader)); label != "" {
			parts = append(parts, label)
		}
	}
	return strings.Join(parts, " — ")
}

func loaderLabel(loader string) string {
	switch loader {
	case "fabric":
		return "Fabric"
	case "quilt":
		return "Quilt"
	case "vanilla":
		return "Vanilla"
	}
	return ""
}

func javaTab(a *appmodel.App) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Column().Style(card).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
				ui.Column().Style(s.Gap(2)).Children(func() {
					ui.Text("JAVA RUNTIMES").Style(sectionTtl)
					ui.Text("The system default comes from the current PATH.").Style(smallMuted)
				})
				ui.ButtonBase().Label("Rescan").Style(smallBtn).Disabled(func() bool { return a.Settings.Get().JavaScanning }).OnClick(func() {
					a.RefreshJava()
				}).Children(func() {
					ui.Icon(assets.Icon("refresh")).Style(s.Width(12), s.Height(12))
					ui.Text(func() string {
						if a.Settings.Get().JavaScanning {
							return "Scanning..."
						}
						return "Rescan"
					})
				})
			})
			ui.Show(func() bool { return len(a.Settings.Get().JavaList) == 0 && !a.Settings.Get().JavaScanning }, func() {
				ui.Text("No Java found. Download one below or paste a path.").Style(smallMuted)
			}, func() {
				// Rebuild the rows when the scanned list changes: the
				// list is a snapshot read, so without this key a rescan
				// only shows after leaving and re-entering the tab.
				ui.DynamicOn(func() string {
					sig := ""
					for _, j := range a.Settings.Get().JavaList {
						sig += j.Path + "|" + j.Version + "|" + j.Source + ";"
					}
					return sig
				}, func(string) {
					ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
						for _, j := range a.Settings.Peek().JavaList {
							jp, ver, major, src := j.Path, j.Version, j.Major, j.Source
							ui.Row().Style(javaRow).Children(func() {
								ui.Column().Style(s.Gap(2), s.Grow(1)).Children(func() {
									ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
										ui.Text("Java "+ver).Style(s.FontSize(12), s.FontWeight(s.Bold))
										ui.Show(func() bool { return src != "" }, func() {
											ui.Text(src).Style(badgeSt)
										})
										ui.Show(func() bool { return a.Settings.Get().Draft.DefaultJavaPath == jp }, func() {
											ui.Text("Selected").Style(badgeSel)
										})
									})
									ui.Text(appmodel.JavaRangeLabel(major)).Style(s.Of(s.FontSize(10), s.TextColor(s.Palette.TextMuted)))
									ui.Text(jp).Style(monoSt)
								})
								ui.ButtonBase().Label("Use " + ver + " as default").Style(smallBtn).Disabled(func() bool {
									return a.Settings.Get().Draft.DefaultJavaPath == jp
								}).OnClick(func() {
									a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.DefaultJavaPath = jp })
								}).Children(func() {
									ui.Text("Use as default")
								})
							})
						}
					})
				})
			})
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				custom := ui.NewSignal("")
				ui.Watch(func() string { return custom.Get() }, func(v string, _ string) { a.SetCustomJavaPath(v) })
				ui.Watch(func() string { return a.Settings.Get().CustomJavaPath }, func(v string, _ string) {
					if custom.Peek() != v {
						custom.Set(v)
					}
				})
				el := ui.TextInputBase(custom)
				el.Element.Style(inputSt, s.Grow(1), s.Width(0))
				el.Label("Custom Java executable path").Placeholder("Custom Java executable path")
				el.OnSubmit(func() {
					st := a.Settings.Peek()
					if strings.TrimSpace(st.CustomJavaPath) != "" && !st.JavaScanning {
						a.AddCustomJava()
					}
				})
				ui.ButtonBase().Label("Add").Style(smallBtn).Disabled(func() bool {
					return strings.TrimSpace(a.Settings.Get().CustomJavaPath) == "" || a.Settings.Get().JavaScanning
				}).OnClick(func() { a.AddCustomJava() }).Children(func() {
					ui.Text("Add")
				})
			})
			ui.Show(func() bool { return a.Settings.Get().JavaNotice != "" }, func() {
				ui.Text(func() string { return a.Settings.Get().JavaNotice }).Style(noticeSt)
			})
			ui.Show(func() bool { return a.Settings.Get().JavaError != "" }, func() {
				ui.Text(func() string { return a.Settings.Get().JavaError }).Style(errSt)
			})
		})
		ui.Column().Style(card).Children(func() {
			ui.Text("DOWNLOAD JDK (TEMURIN)").Style(sectionTtl)
			ui.Text("Download official Eclipse Temurin JDK runtimes.").Style(smallMuted)
			for i := 0; i < len(supportedMajors); i += 2 {
				m1 := supportedMajors[i]
				m2 := supportedMajors[i+1]
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Start)).Children(func() {
					box(func() { downloadCard(a, m1) })
					box(func() { downloadCard(a, m2) })
				})
			}
		})
		ui.Column().Style(card).Children(func() {
			ui.Text("JVM").Style(sectionTtl)
			textField(a, "Default JVM arguments", func() string { return a.Settings.Get().Draft.DefaultJvmArgs }, func(v string) {
				a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.DefaultJvmArgs = v })
			})
			textField(a, "Wrapper command", func() string { return a.Settings.Get().Draft.WrapperCommand }, func(v string) {
				a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.WrapperCommand = v })
			})
		})
	})
}

func downloadCard(a *appmodel.App, major int) {
	progress := a.Store.SelectFunc(func(m *appmodel.Model) services.JavaDownloadProgressEvent {
		if m.JavaDownloads == nil {
			return services.JavaDownloadProgressEvent{}
		}
		return m.JavaDownloads[major]
	}, func(x, y services.JavaDownloadProgressEvent) bool { return x == y })
	installed := func() bool { return a.Settings.Get().ManagedInstalled[major] }
	status := func() string {
		p := progress.Get()
		if p.Status != "" {
			return p.Status
		}
		if installed() {
			return "completed"
		}
		return "idle"
	}
	ui.Column().Style(dlCard).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.Justify(s.SpaceBetween), s.Gap(6)).Children(func() {
			ui.Column().Style(s.Gap(2), s.Grow(1), s.Width(0)).Children(func() {
				ui.Row().Style(s.Gap(4), s.Align(s.Center), s.Wrap(true)).Children(func() {
					ui.Text("Java "+itoa(major)).Style(s.FontSize(12), s.FontWeight(s.Bold))
					if major == 21 {
						ui.Text("Recommended").Style(badgeSel)
					}
				})
				ui.Text(appmodel.JavaRangeLabel(major)).Style(s.Of(s.FontSize(10), s.TextColor(s.Palette.TextMuted)))
			})
			ui.Show(func() bool { return status() == "idle" }, func() {
				ui.ButtonBase().Label("Download Java "+itoa(major)).Style(smallBtn, s.NoShrink(true)).OnClick(func() { a.DownloadJava(major) }).Children(func() {
					ui.Icon(assets.Icon("download")).Style(s.Width(12), s.Height(12))
					ui.Text("Download").Style(s.NoWrap(true))
				})
			})
			ui.Show(func() bool { return status() == "downloading" }, func() {
				ui.ButtonBase().Label("Pause Java "+itoa(major)).Style(smallBtn, s.NoShrink(true)).OnClick(func() {
					a.PauseJavaDownload(major)
				}).Children(func() {
					ui.Icon(assets.Icon("player-pause")).Style(s.Width(12), s.Height(12))
					ui.Text("Pause").Style(s.NoWrap(true))
				})
			})
			ui.Show(func() bool { return status() == "paused" }, func() {
				ui.ButtonBase().Label("Resume Java "+itoa(major)).Style(smallBtn, s.NoShrink(true)).OnClick(func() {
					a.ResumeJavaDownload(major)
				}).Children(func() {
					ui.Icon(assets.Icon("player-play")).Style(s.Width(12), s.Height(12))
					ui.Text("Resume").Style(s.NoWrap(true))
				})
			})
			ui.Show(func() bool {
				st := status()
				return st == "downloading" || st == "extracting" || st == "paused"
			}, func() {
				ui.ButtonBase().Label("Cancel Java " + itoa(major)).Style(s.Of(smallBtn, s.NoShrink(true), s.TextColor(s.Palette.Danger))).OnClick(func() {
					a.CancelJavaDownload(major)
				}).Children(func() {
					ui.Icon(assets.Icon("x")).Style(s.Width(12), s.Height(12))
					ui.Text("Cancel").Style(s.NoWrap(true))
				})
			})
			ui.Show(func() bool { return status() == "completed" && installed() }, func() {
				ui.ButtonBase().Label("Remove Java "+itoa(major)).Style(smallBtn, s.NoShrink(true)).OnClick(func() { a.RequestDeleteManagedJava(major) }).Children(func() {
					ui.Icon(assets.Icon("trash")).Style(s.Width(12), s.Height(12))
				})
			})
		})
		ui.Show(func() bool { return status() == "paused" }, func() {
			ui.Text("Paused").Style(noticeSt)
		})
		ui.Show(func() bool { return status() == "downloading" || status() == "paused" }, func() {
			ui.ProgressBar(func() float64 {
				p := progress.Get()
				if p.TotalBytes <= 0 {
					return 0
				}
				return float64(p.BytesRead) / float64(p.TotalBytes)
			}).Label("Java " + itoa(major) + " download").Style(s.Height(4))
			ui.Text(func() string {
				p := progress.Get()
				if p.TotalBytes <= 0 {
					return ""
				}
				return mb(p.BytesRead) + " / " + mb(p.TotalBytes)
			}).Style(monoSt)
		})
		ui.Show(func() bool { return status() == "extracting" }, func() {
			ui.Text("Extracting...").Style(smallMuted)
		})
		ui.Show(func() bool { return status() == "failed" }, func() {
			ui.Text(func() string {
				p := progress.Get()
				if p.Error == "" {
					return "Download failed"
				}
				return p.Error
			}).Style(s.Of(s.FontSize(10), s.TextColor(s.Palette.Danger)))
		})
		ui.Show(func() bool { return status() == "completed" && !installed() }, func() {
			ui.Text("Ready").Style(noticeSt)
		})
	})
}

func dataTab(a *appmodel.App) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Column().Style(card).Children(func() {
			ui.Text("DATA ROOT").Style(sectionTtl)
			ui.Text("Accounts, settings, logs, instances, assets, versions, and cache. Applies after restart. Existing data is not moved.").Style(smallMuted)
			ui.Show(func() bool { return a.Settings.Get().Portable }, func() {
				ui.Text("Portable mode: data is stored beside the application. Move the app folder to relocate everything together.").Style(noticeSt)
			})
			ui.Text("Path").Style(s.Of(s.FontSize(11), s.FontWeight(s.Medium)))
			path := ui.NewSignal(a.Settings.Peek().DataRoot)
			ui.Watch(func() string { return path.Get() }, func(v string, _ string) { a.SetSettingsDataRoot(v) })
			ui.Watch(func() string { return a.Settings.Get().DataRoot }, func(v string, _ string) {
				if path.Peek() != v {
					path.Set(v)
				}
			})
			el := ui.TextInputBase(path)
			el.Element.Style(inputSt)
			el.Label("Path")
			el.OnSubmit(func() {
				st := a.Settings.Peek()
				if st.DataRoot != "" && st.Busy == "" {
					a.SaveDataRoot()
				}
			})
		})
		ui.Column().Style(card).Children(func() {
			ui.Text("Change applies after restart. All launcher data uses this root.").Style(smallMuted)
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Wrap(true)).Children(func() {
				ui.ButtonBase().Label("Save (applies after restart)").Style(ghostBtn).Disabled(func() bool {
					s := a.Settings.Get()
					return s.DataRoot == "" || s.Busy != ""
				}).OnClick(func() { a.SaveDataRoot() }).Children(func() {
					ui.Text("Save (applies after restart)")
				})
				ui.ButtonBase().Label("Open data folder").Style(ghostBtn).OnClick(func() { a.OpenGameRoot() }).Children(func() {
					ui.Text("Open data folder")
				})
				ui.ButtonBase().Label("Open logs").Style(ghostBtn).OnClick(func() { a.OpenLogFolder() }).Children(func() {
					ui.Text("Open logs")
				})
			})
			ui.Show(func() bool { return a.Settings.Get().DataNotice != "" }, func() {
				ui.Text(func() string { return a.Settings.Get().DataNotice }).Style(warnSt)
			})
		})
	})
}

func aboutTab() {
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
			ui.Image(assets.PlumeMark()).Style(s.Width(40), s.Height(40), s.Radius(8))
			ui.Column().Style(s.Gap(2)).Children(func() {
				ui.Text("Plume Launcher").Style(s.FontSize(14), s.FontWeight(s.Bold))
				ui.Text("v1.2.0").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			})
		})
		ui.Text("Install, repair, launch. Isolated instances.").Style(s.FontSize(13))
		ui.Column().Style(card).Children(func() {
			ui.Text("PLATFORM").Style(sectionTtl)
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.Icon(assets.Icon("device-desktop")).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted))
				ui.Text(platformLabel()).Style(s.FontSize(12), s.FontWeight(s.Medium))
			})
		})
		ui.Column().Style(card).Children(func() {
			ui.Text("SOURCE").Style(sectionTtl)
			ui.Link("GitHub", "https://github.com/Plume-MC/PlumeLauncher").Style(s.FontSize(12), s.FontWeight(s.Medium))
		})
	})
}

func box(fn func()) {
	ui.Box().Style(s.Grow(1), s.Width(0)).Children(fn)
}

func textField(a *appmodel.App, label string, get func() string, set func(string)) {
	ui.Column().Style(fieldStack).Children(func() {
		ui.Text(label).Style(s.FontSize(11), s.FontWeight(s.Medium))
		sig := ui.NewSignal("")
		syncField(sig, get, set)
		el := ui.TextInputBase(sig)
		el.Element.Style(inputSt)
		el.Label(label).Placeholder("Default")
		el.OnSubmit(func() {
			st := a.Settings.Peek()
			if appmodel.SettingsDirty(st) && st.Busy == "" {
				a.SaveSettings()
			}
		})
	})
}

func selectField(label string, choices []string, display func(string) string, get func() string, set func(string)) {
	ui.Column().Style(fieldStack).Children(func() {
		ui.Text(label).Style(s.FontSize(11), s.FontWeight(s.Medium))
		sig := ui.NewSignal("")
		syncField(sig, get, set)
		parts := ui.SelectBase(sig)
		parts.Trigger.Label(label).Style(selectSt).Children(func() {
			ui.Text(func() string {
				v := sig.Get()
				if v == "" {
					v = get()
				}
				return display(v)
			}).Style(selectTxt)
			ui.Icon(assets.Icon("chevron-down")).Style(s.Width(12), s.Height(12), s.TextColor(s.Palette.TextMuted))
		})
		parts.Popup(func(p ui.Element) {
			p.Style(popupSt)
			for _, c := range choices {
				parts.Item(c).Label(display(c)).Style(itemSt).Children(func() { ui.Text(display(c)) })
			}
		})
	})
}

// toggleRowOf renders a label with a visible switch on the right; sub
// rows are indented and can be disabled by the parent toggle.
func toggleRowOf(label string, get func() bool, set func(bool), sub bool, disabled func() bool) {
	st := toggleRow
	if sub {
		st = s.Of(toggleRow, s.Padding(0, 0, 0, 10))
	}
	ui.Row().Style(st).Children(func() {
		sig := ui.NewSignal(false)
		syncField(sig, get, set)
		ui.Text(label).Style(s.FontSize(12)).OnClick(func() {
			if !disabled() {
				sig.Set(!sig.Peek())
			}
		})
		switchBase(sig).Label(label).Disabled(disabled)
	})
}

// switchBase is a Plume switch: kit behavior (role, keys, checked state)
// with a drawn track and knob, since SwitchBase itself has no look.
func switchBase(on *ui.Signal[bool]) ui.Element {
	return ui.SwitchBase(on).Style(s.Width(34), s.Height(20), s.Padding(2), s.Radius(999), s.Direction(s.Horizontal), s.Align(s.Center), s.BorderWidth(1),
		s.Dynamic(func() s.Attr {
			if on.Get() {
				return s.Of(s.Background(s.Palette.Accent), s.BorderColor(s.Palette.Accent), s.Justify(s.End))
			}
			return s.Of(s.Background(s.Palette.SurfaceHover), s.BorderColor(s.Palette.Border), s.Justify(s.Start))
		})).Children(func() {
		ui.Box().Style(s.Width(14), s.Height(14), s.Radius(999), s.Background(theme.SwitchKnob))
	})
}

func capitalize(v string) string {
	if v == "" {
		return v
	}
	return strings.ToUpper(v[:1]) + v[1:]
}

func closeActionLabel(v string) string {
	switch v {
	case "minimize":
		return "Minimize"
	default:
		return "Keep open"
	}
}

func rendererLabel(v string) string {
	switch v {
	case "cpu":
		return "CPU"
	case "gpu":
		return "GPU"
	default:
		return "Auto"
	}
}

func motionLabel(v string) string {
	switch v {
	case "follow-system":
		return "Follow system"
	case "reduced":
		return "Reduced"
	case "full":
		return "Full"
	}
	return v
}

func presenceLabel(status string) string {
	switch status {
	case "connected":
		return "connected"
	case "unavailable":
		return "Discord is not running"
	case "reconnecting":
		return "reconnecting"
	case "error":
		return "could not connect"
	case "idle":
		return "ready, starts when a game launches"
	case "disabled":
		return "turned off"
	}
	return status
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func mb(bytes int64) string {
	return itoa(int(bytes/1024/1024)) + " MB"
}

// syncField keeps a local widget signal in step with the model: the
// first (model→signal) watch primes the signal, then signal changes
// write back to the model. Avoids wiping the draft with the empty zero.
func syncField[T comparable](sig *ui.Signal[T], get func() T, set func(T)) {
	primed := false
	ui.Watch(get, func(v T, _ T) {
		if sig.Peek() != v {
			sig.Set(v)
		}
		primed = true
	})
	ui.Watch(func() T { return sig.Get() }, func(v T, _ T) {
		if primed {
			set(v)
		}
	})
}
