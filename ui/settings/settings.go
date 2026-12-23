// Package settings is the Settings sheet: a cover-first modal with a
// sidebar (General, Presence, Java, Data, About) and the content
// panel on the right. Borders are gone; depth comes from surface
// steps (Card, Strip, MetaStrip) like Home/Create/Detail.
package settings

import (
	"fmt"
	"strings"

	"plumelauncher/assets"
	"plumelauncher/internal/platform"
	"plumelauncher/internal/services"
	"plumelauncher/ui/appmodel"
	"plumelauncher/ui/primitives"
	"plumelauncher/ui/theme"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	panel       = s.Of(s.Width(1120), s.MaxWidth(s.Percent(94)), s.Height(s.Percent(90)), s.MaxHeight(900), s.Radius(18), s.Overflow(s.Clip), s.Background(theme.Card), s.Shadow(s.BoxShadow{Y: 16, Blur: 40, Color: s.RGBA(0, 0, 0, 0.45)}))
	header      = s.Of(s.Width(s.Fill), s.Padding(18, 28), s.Align(s.Center), s.Justify(s.SpaceBetween))
	bodyRow     = s.Of(s.Width(s.Fill), s.Grow(1), s.Height(0))
	navCol      = s.Of(s.Width(228), s.Height(s.Fill), s.Padding(16), s.Gap(6), s.Background(theme.Sidebar))
	navSize     = s.Of(s.Width(s.Fill), s.Height(46), s.Padding(10, 14), s.Radius(12), s.Gap(12), s.Justify(s.Start), s.FontSize(15), s.FontWeight(s.Semibold))
	contentCol  = s.Of(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Padding(24, 28))
	footer      = s.Of(s.Width(s.Fill), s.Padding(16, 28), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12))
	sectionTtl  = s.Of(s.FontSize(18), s.FontWeight(s.Bold))
	sectionHelp = s.Of(s.FontSize(14), s.TextColor(s.Palette.TextMuted))
	fieldStack  = s.Of(s.Gap(8))
	fieldLabel  = s.Of(s.FontSize(14), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
	segRow      = s.Of(s.Gap(4), s.Padding(4), s.Radius(12), s.Background(theme.MetaStrip))
	ghostSize   = s.Of(s.Height(42), s.Padding(10, 18), s.Radius(11), s.FontSize(14))
	smallSize   = s.Of(s.Height(40), s.Padding(8, 14), s.Radius(10), s.FontSize(13))
	primarySize = s.Of(s.Height(44), s.Padding(10, 24), s.Radius(11), s.FontSize(14))
	iconSize    = s.Of(s.Width(40), s.Height(40), s.Radius(20))
	smallMuted  = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	errSt       = s.Of(s.FontSize(13), s.TextColor(s.Palette.Danger))
	noticeSt    = s.Of(s.FontSize(13), s.TextColor(s.Palette.Success))
	warnSt      = s.Of(s.FontSize(13), s.TextColor(s.Palette.Warning))
	toggleRow   = s.Of(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(16))
	javaRow     = s.Of(s.Width(s.Fill), s.Padding(12, 14), s.Gap(12), s.Align(s.Center), s.Radius(12), s.Background(theme.MetaStrip), primitives.LuxeAnimate,
		s.Hover(s.Background(s.Palette.SurfaceHover), s.Y(-1)),
		s.Pressed(s.Scale(0.99)))
	javaRowOn = s.Of(s.Background(theme.Strip))

	monoSt = s.Of(s.Font(theme.FontMono), s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
	dlCard = s.Of(s.Width(s.Fill), s.Padding(16), s.Gap(12), s.Radius(14), s.Background(theme.MetaStrip), primitives.LuxeAnimate,
		s.Hover(s.Background(s.Palette.SurfaceHover), s.Y(-1)), s.Pressed(s.Scale(0.99)))
	progressRow = s.Of(s.Width(s.Fill), s.Padding(16), s.Gap(10), s.Radius(14), s.Background(theme.MetaStrip))
	factCard    = s.Of(s.Grow(1), s.Padding(16), s.Gap(6), s.Radius(14), s.Background(theme.MetaStrip))
	card        = s.Of(s.Width(s.Fill), s.Padding(18), s.Gap(12), s.Radius(14), s.Background(theme.Card))
	groupCard   = s.Of(s.Width(s.Fill), s.Padding(18), s.Gap(16), s.Radius(14), s.Background(theme.MetaStrip))
)

var navItems = []struct {
	label string
	icon  string
	tab   int
}{
	{"General", "settings", appmodel.SettingsTabGeneral},
	{"Presence", "eye", appmodel.SettingsTabPresence},
	{"Java", "coffee", appmodel.SettingsTabJava},
	{"Data", "folder-open", appmodel.SettingsTabData},
	{"About", "info-circle", appmodel.SettingsTabAbout},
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
				ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
					ui.Text("Settings").Style(s.FontSize(22), s.FontWeight(s.Bold))
					ui.Show(func() bool { return appmodel.SettingsDirty(a.Settings.Get()) }, func() {
						ui.Box().Style(s.Width(8), s.Height(8), s.Radius(4), s.Background(s.Palette.Accent), primitives.FadeAnimate, primitives.FadeEnter, primitives.FadeExit)
					})
				})
				primitives.IconButton("Close settings", func() {
					ui.Icon(assets.Icon("x")).Style(s.Width(18), s.Height(18))
				}).Style(iconSize).OnClick(func() {
					if appmodel.SettingsDirty(a.Settings.Peek()) {
						a.AskSettingsDiscard()
						return
					}
					a.CloseSettings()
				})
			})
			ui.Row().Style(bodyRow).Children(func() {
				ui.Column().Style(navCol).Children(func() {
					for _, item := range navItems {
						tab := item.tab
						primitives.SegmentContent(item.label, func() bool { return a.Settings.Get().Tab == tab }, func() { a.SetSettingsTab(tab) }, func() {
							ui.Icon(assets.Icon(item.icon)).Style(s.Width(20), s.Height(20))
							ui.Text(item.label)
						}).Style(navSize)
					}
				})
				ui.ScrollView().Style(contentCol).Children(func() {
					ui.Show(func() bool { return a.Settings.Get().Tab == appmodel.SettingsTabGeneral }, func() { generalTab(a) })
					ui.Show(func() bool { return a.Settings.Get().Tab == appmodel.SettingsTabPresence }, func() { presenceTab(a) })
					ui.Show(func() bool { return a.Settings.Get().Tab == appmodel.SettingsTabJava }, func() { javaTab(a) })
					ui.Show(func() bool { return a.Settings.Get().Tab == appmodel.SettingsTabData }, func() { dataTab(a) })
					ui.Show(func() bool { return a.Settings.Get().Tab == appmodel.SettingsTabAbout }, func() { aboutTab(a) })
					ui.Show(func() bool { return a.Settings.Get().Error != "" }, func() {
						ui.Text(func() string { return a.Settings.Get().Error }).Style(errSt)
					})
				})
			})
			ui.Row().Style(footer).Children(func() {
				ui.Text(func() string {
					if a.Settings.Get().Toast != "" {
						return a.Settings.Get().Toast
					}
					if appmodel.SettingsDirty(a.Settings.Get()) {
						return "Unsaved changes"
					}
					return ""
				}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
				ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
					primitives.ButtonContent("Close settings", primitives.ButtonGhost, func() {
						ui.Text("Close")
					}).Style(ghostSize).OnClick(func() {
						if appmodel.SettingsDirty(a.Settings.Peek()) {
							a.AskSettingsDiscard()
							return
						}
						a.CloseSettings()
					})
					primitives.ButtonContent("Save settings", primitives.ButtonPrimary, func() {
						ui.Text(func() string {
							if a.Settings.Get().Busy == "save" {
								return "Saving..."
							}
							return "Save settings"
						})
					}).Style(primarySize).Disabled(func() bool {
						s := a.Settings.Get()
						return !appmodel.SettingsDirty(s) || s.Busy != ""
					}).OnClick(func() { a.SaveSettings() })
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
	ui.Column().Style(s.Gap(24)).Children(func() {
		ui.Column().Style(s.Gap(14)).Children(func() {
			ui.Text("Appearance").Style(sectionTtl)
			choiceRow(a, "Theme", "Dark or light window colors.", []string{"dark", "light"}, themeLabel, func() string {
				return a.Settings.Get().Draft.Theme
			}, func(v string) { a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.Theme = v }) })
			choiceRow(a, "Renderer", "Graphics backend for the launcher window.", []string{"auto", "cpu", "gpu"}, rendererLabel, func() string {
				return a.Settings.Get().RendererMode
			}, func(v string) { a.SetRendererMode(v) })
			ui.Text(func() string {
				return "Active: " + a.Settings.Get().RendererActive + ". Restart to apply changes."
			}).Style(smallMuted)
			choiceRow(a, "Reduce motion", "Shorten or remove transitions.", []string{"follow-system", "reduced", "full"}, motionLabel, func() string {
				return a.Settings.Get().MotionMode
			}, func(v string) { a.SetMotionMode(v) })
			choiceRow(a, "Close action", "What happens when you close the window while playing.", []string{"keep_open", "minimize"}, closeActionLabel, func() string {
				return a.Settings.Get().Draft.CloseAction
			}, func(v string) { a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.CloseAction = v }) })
		})
		ui.Column().Style(s.Gap(14)).Children(func() {
			ui.Text("Default window").Style(sectionTtl)
			choiceRow(a, "Window mode", "Used when a new instance launches.", []string{"Windowed", "Fullscreen", "Borderless"}, capitalize, func() string {
				return a.Settings.Get().Draft.WindowMode
			}, func(v string) { a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.WindowMode = v }) })
			choiceRow(a, "GPU preference", "Which graphics adapter Minecraft uses.", []string{"auto", "discrete", "integrated"}, capitalize, func() string {
				return a.Settings.Get().Draft.GPUPreference
			}, func(v string) { a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.GPUPreference = v }) })
			ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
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
		memoryTabSection(a)
	})
}

// choiceRow is a label+help on the left and a segmented control on
// the right, the Settings row pattern from app-rust.
func choiceRow(a *appmodel.App, label, help string, choices []string, display func(string) string, get func() string, set func(string)) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(20)).Children(func() {
		ui.Column().Style(s.Gap(4), s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(label).Style(s.FontSize(15), s.FontWeight(s.Medium))
			ui.Text(help).Style(sectionHelp)
		})
		ui.Row().Style(segRow).Children(func() {
			for _, c := range choices {
				v := c
				primitives.SegmentButton(display(v), func() bool {
					_ = a.Settings.Get()
					return get() == v
				}, func() { set(v) })
			}
		})
	})
}

func presenceTab(a *appmodel.App) {
	enabledFn := func() bool { return a.Settings.Get().Draft.DiscordPresenceEnabled }
	master := ui.NewMemoFunc(enabledFn, func(x, y bool) bool { return x == y })
	enabled := func() bool { return master.Get() }
	ui.Column().Style(s.Gap(22)).Children(func() {
		ui.Column().Style(s.Gap(12)).Children(func() {
			ui.Text("Discord Rich Presence").Style(sectionTtl)
			ui.Column().Style(groupCard).Children(func() {
				toggleRowOf("Show activity in Discord", "Show Plume as your current activity on Discord.", enabled, func(v bool) {
					a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.DiscordPresenceEnabled = v })
				}, func() bool { return false })
				ui.Row().Style(s.Width(s.Fill), s.Gap(28), s.Align(s.Start)).Children(func() {
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(16)).Children(func() {
						toggleRowOf("Instance name", "Name of the running instance.", func() bool { return a.Settings.Get().Draft.DiscordShowInstance }, func(v bool) {
							a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.DiscordShowInstance = v })
						}, func() bool { return !enabled() })
						toggleRowOf("Mod loader", "Fabric, Quilt or Vanilla.", func() bool { return a.Settings.Get().Draft.DiscordShowLoader }, func(v bool) {
							a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.DiscordShowLoader = v })
						}, func() bool { return !enabled() })
						toggleRowOf("Server address", "Host of the joined server.", func() bool { return a.Settings.Get().Draft.DiscordShowServer }, func(v bool) {
							a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.DiscordShowServer = v })
						}, func() bool { return !enabled() })
					})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(16)).Children(func() {
						toggleRowOf("Minecraft version", "Version of the running instance.", func() bool { return a.Settings.Get().Draft.DiscordShowVersion }, func(v bool) {
							a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.DiscordShowVersion = v })
						}, func() bool { return !enabled() })
						toggleRowOf("Elapsed time", "How long the session has run.", func() bool { return a.Settings.Get().Draft.DiscordShowElapsed }, func(v bool) {
							a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.DiscordShowElapsed = v })
						}, func() bool { return !enabled() })
						toggleRowOf("Server port", "Port appended to the server address.", func() bool { return a.Settings.Get().Draft.DiscordShowServerPort }, func(v bool) {
							a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.DiscordShowServerPort = v })
						}, func() bool { return !enabled() || !a.Settings.Get().Draft.DiscordShowServer })
					})
				})
			})
			ui.Show(func() bool { return a.Settings.Get().Presence != "" }, func() {
				ui.Text(func() string { return "Discord: " + presenceLabel(a.Settings.Get().Presence) }).Style(smallMuted)
			})
		})
		ui.Column().Style(s.Gap(12)).Children(func() {
			ui.Text("Activity preview").Style(sectionTtl)
			presencePreview(a)
		})
	})
}

func presencePreview(a *appmodel.App) {
	ui.Column().Style(groupCard).Children(func() {
		ui.Row().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
			ui.Image(assets.PlumeMark()).Style(s.Width(56), s.Height(56), s.Radius(12))
			ui.Column().Style(s.Gap(4), s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Text("Plume Launcher").Style(s.FontSize(16), s.FontWeight(s.Bold))
				ui.Dynamic(func() {
					for _, ln := range previewLines(a) {
						ui.Text(ln).Style(s.FontSize(14), s.TextColor(s.Palette.TextMuted))
					}
				})
				ui.Show(func() bool { return !a.Settings.Get().Draft.DiscordPresenceEnabled }, func() {
					ui.Text("Presence is off, so nothing is shown on Discord.").Style(smallMuted)
				})
				ui.Show(func() bool { return a.Settings.Get().Draft.DiscordPresenceEnabled }, func() {
					ui.Text("Idle").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				})
			})
		})
	})
}

func previewLines(a *appmodel.App) []string {
	// Tracked reads for the binding: draft and instance list go
	// through Get so toggling a presence field re-renders the preview.
	d := a.Settings.Get().Draft
	if !d.DiscordPresenceEnabled {
		return nil
	}
	insts := a.Store.Get().Instances
	if len(insts) == 0 {
		return []string{"Create an instance to preview activity."}
	}
	inst := insts[0]
	var lines []string
	if d.DiscordShowInstance {
		lines = append(lines, inst.Name)
	}
	var parts []string
	if d.DiscordShowVersion && inst.MCVersion != "" {
		parts = append(parts, "Minecraft "+inst.MCVersion)
	}
	if d.DiscordShowLoader {
		if label := loaderLabel(string(inst.Loader)); label != "" {
			parts = append(parts, label)
		}
	}
	if d.DiscordShowServer {
		srv := "play.example.com"
		if d.DiscordShowServerPort {
			srv += ":25565"
		}
		parts = append(parts, srv)
	}
	if len(parts) > 0 {
		lines = append(lines, strings.Join(parts, " \u00b7 "))
	}
	if d.DiscordShowElapsed {
		lines = append(lines, "12:34 elapsed")
	}
	return lines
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

func dataTab(a *appmodel.App) {
	ui.Column().Style(s.Gap(20)).Children(func() {
		ui.Text("Data root").Style(sectionTtl)
		ui.Text("Accounts, settings, logs, instances, assets, versions, and cache. Applies after restart. Existing data is not moved.").Style(sectionHelp)
		ui.Show(func() bool { return a.Settings.Get().Portable }, func() {
			ui.Text("Portable mode: data is stored beside the application. Move the app folder to relocate everything together.").Style(noticeSt)
		})
		ui.Column().Style(fieldStack).Children(func() {
			ui.Text("Path").Style(fieldLabel)
			path := ui.NewSignal(a.Settings.Peek().DataRoot)
			ui.Watch(func() string { return path.Get() }, func(v string, _ string) { a.SetSettingsDataRoot(v) })
			ui.Watch(func() string { return a.Settings.Get().DataRoot }, func(v string, _ string) {
				if path.Peek() != v {
					path.Set(v)
				}
			})
			el := primitives.Input(path)
			el.Label("Path")
			el.OnSubmit(func() {
				st := a.Settings.Peek()
				if st.DataRoot != "" && st.Busy == "" {
					a.SaveDataRoot()
				}
			})
		})
		primitives.ButtonContent("Save (applies after restart)", primitives.ButtonSoft, nil).Style(smallSize).Disabled(func() bool {
			s := a.Settings.Get()
			return s.DataRoot == "" || s.Busy != ""
		}).OnClick(func() { a.SaveDataRoot() })
		ui.Text("Folders").Style(sectionTtl)
		ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			folderCard(a, "Data folder", func() string { return a.Settings.Get().DataRoot }, "Open", func() { a.OpenGameRoot() })
			folderCard(a, "Logs", func() string { return "Open log folder" }, "Open logs", func() { a.OpenLogFolder() })
		})
		ui.Show(func() bool { return a.Settings.Get().DataNotice != "" }, func() {
			ui.Text(func() string { return a.Settings.Get().DataNotice }).Style(warnSt)
		})
	})
}

func folderCard(a *appmodel.App, title string, sub func() string, action string, onClick func()) {
	ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
		ui.Row().Style(factCard).Children(func() {
			ui.Icon(assets.Icon("folder-open")).Style(s.Width(18), s.Height(18), s.TextColor(s.Palette.TextMuted))
			ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Text(title).Style(s.FontSize(15), s.FontWeight(s.Semibold))
				ui.Text(func() string { return sub() }).Style(monoSt)
			})
			primitives.ButtonContent(action, primitives.ButtonSoft, nil).Style(smallSize).OnClick(onClick)
		})
	})
}

func aboutTab(a *appmodel.App) {
	ui.Column().Style(s.Gap(22)).Children(func() {
		ui.Row().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
			ui.Image(assets.PlumeMark()).Style(s.Width(56), s.Height(56), s.Radius(12))
			ui.Column().Style(s.Gap(4)).Children(func() {
				ui.Text("Plume Launcher").Style(s.FontSize(20), s.FontWeight(s.Bold))
				ui.Text("v1.2.0").Style(s.Font(theme.FontMono), s.FontSize(13), s.TextColor(theme.AccentForeground))
				ui.Text("Install, repair, launch. Isolated instances.").Style(s.FontSize(14), s.TextColor(s.Palette.TextMuted))
			})
		})
		ui.Column().Style(s.Gap(12)).Children(func() {
			ui.Text("Runtime").Style(sectionTtl)
			ui.Row().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
				factCardOf("Platform", func() string { return platformLabel() }, "device-desktop")
				factCardOf("Renderer active", func() string { return a.Settings.Get().RendererActive }, "settings")
			})
		})
		ui.Column().Style(s.Gap(12)).Children(func() {
			ui.Text("Source").Style(sectionTtl)
			ui.Row().Style(factCard).Children(func() {
				ui.Column().Style(s.Gap(4), s.Grow(1), s.MinWidth(0)).Children(func() {
					ui.Text("Repository").Style(fieldLabel)
					ui.Text("Plume Launcher on GitHub").Style(s.FontSize(14))
				})
				ui.Link("Open repository", "https://github.com/Plume-MC/PlumeLauncher").Style(s.FontSize(14), s.FontWeight(s.Semibold))
			})
		})
	})
}

func factCardOf(title string, get func() string, icon string) {
	ui.Box().Style(factCard).Children(func() {
		ui.Text(title).Style(fieldLabel)
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Icon(assets.Icon(icon)).Style(s.Width(17), s.Height(17), s.TextColor(s.Palette.TextMuted))
			ui.Text(func() string { return get() }).Style(s.FontSize(15), s.MaxLines(1))
		})
	})
}

func memoryTabSection(a *appmodel.App) {
	ui.Column().Style(s.Gap(14)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center), s.Gap(12)).Children(func() {
			ui.Text("Memory").Style(sectionTtl)
			ui.Text(func() string { _ = a.Settings.Get(); return ramRangeText(a) }).Style(smallMuted)
		})
		ramSlider(a)
		ramPresets(a)
		ui.Row().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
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
}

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
	d := a.Settings.Peek().Draft
	cur := ""
	standin := 1024
	if key == "maxRamMB" {
		standin = 4096
	}
	_ = d
	if a.System != nil {
		def := a.System.GetSettings()
		if def.DefaultMinRamMB > 0 && def.DefaultMaxRamMB > 0 {
			if key == "minRamMB" {
				standin = def.DefaultMinRamMB
			} else {
				standin = def.DefaultMaxRamMB
			}
		}
	}
	switch key {
	case "minRamMB":
		cur = d.DefaultMinRamMB
	case "maxRamMB":
		cur = d.DefaultMaxRamMB
	}
	if cur == "" {
		return standin, true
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
	return fmt.Sprintf("%s - %s of %s", ramLabel(minMB), ramLabel(maxMB), ramLabel(int(ramCapMB(a))))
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
	ui.Watch(func() [2]float64 { return [2]float64{minSig.Get(), maxSig.Get()} }, func(v [2]float64, _ [2]float64) {
		cmn, _ := ramStandin(a, "minRamMB")
		cmx, _ := ramStandin(a, "maxRamMB")
		if int(v[0]) == cmn && int(v[1]) == cmx {
			return
		}
		a.UpdateLauncherDraft(func(dd *appmodel.LauncherDraft) {
			dd.DefaultMinRamMB = fmt.Sprintf("%d", int(v[0]))
			dd.DefaultMaxRamMB = fmt.Sprintf("%d", int(v[1]))
		})
	})
	ui.Watch(func() appmodel.LauncherDraft { return a.Settings.Get().Draft }, func(v appmodel.LauncherDraft, _ appmodel.LauncherDraft) {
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
	ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
		ui.Text("Max").Style(fieldLabel)
		for _, p := range presets {
			mb, label := p.mb, p.label
			isOn := func() bool {
				cur, _ := ramStandin(a, "maxRamMB")
				return cur == mb
			}
			primitives.ToggleChip(label, func() bool {
				_ = a.Settings.Get()
				return isOn()
			}, func() {
				a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.DefaultMaxRamMB = fmt.Sprintf("%d", mb) })
			})
		}
		ui.Text("Sets max only. Min stays as entered.").Style(smallMuted)
	})
}

func javaTab(a *appmodel.App) {
	activeDownloads := a.Store.SelectFunc(func(m *appmodel.Model) bool {
		for _, p := range m.JavaDownloads {
			if activeDownloadStatus(p.Status) {
				return true
			}
		}
		return false
	}, func(x, y bool) bool { return x == y })
	ui.Column().Style(s.Gap(20)).Children(func() {
		ui.Column().Style(card).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12)).Children(func() {
				ui.Column().Style(s.Gap(4)).Children(func() {
					ui.Text("Java runtimes").Style(sectionTtl)
					ui.Text("The system default comes from the current PATH.").Style(sectionHelp)
				})
				primitives.ButtonContent("Rescan", primitives.ButtonSoft, func() {
					ui.Icon(assets.Icon("refresh")).Style(s.Width(14), s.Height(14))
					ui.Text(func() string {
						if a.Settings.Get().JavaScanning {
							return "Scanning..."
						}
						return "Rescan"
					})
				}).Style(smallSize).Disabled(func() bool { return a.Settings.Get().JavaScanning }).OnClick(func() {
					a.RefreshJava()
				})
			})
			ui.Show(func() bool { return len(a.Settings.Get().JavaList) == 0 && !a.Settings.Get().JavaScanning }, func() {
				ui.Text("No Java found. Download one below or paste a path.").Style(sectionHelp)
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
					ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
						for _, j := range a.Settings.Peek().JavaList {
							jp, ver, major, src := j.Path, j.Version, j.Major, j.Source
							ui.Row().Style(javaRow).Children(func() {
								ui.Column().Style(s.Gap(4), s.Grow(1), s.MinWidth(0)).Children(func() {
									ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
										ui.Text("Java "+ver).Style(s.FontSize(15), s.FontWeight(s.Bold))
										ui.Show(func() bool { return src != "" }, func() {
											primitives.Badge(src, primitives.BadgeNeutral)
										})
										ui.Show(func() bool { return a.Settings.Get().Draft.DefaultJavaPath == jp }, func() {
											primitives.Badge("Selected", primitives.BadgeAccent)
										})
									})
									ui.Text(appmodel.JavaRangeLabel(major)).Style(s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted)))
									ui.Text(jp).Style(monoSt)
								})
								primitives.ButtonContent("Use "+ver+" as default", primitives.ButtonSoft, func() {
									ui.Text("Use as default")
								}).Style(smallSize).Disabled(func() bool {
									return a.Settings.Get().Draft.DefaultJavaPath == jp
								}).OnClick(func() {
									a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.DefaultJavaPath = jp })
								})
							})
						}
					})
				})
			})
			ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
				custom := ui.NewSignal("")
				ui.Watch(func() string { return custom.Get() }, func(v string, _ string) { a.SetCustomJavaPath(v) })
				ui.Watch(func() string { return a.Settings.Get().CustomJavaPath }, func(v string, _ string) {
					if custom.Peek() != v {
						custom.Set(v)
					}
				})
				el := primitives.Input(custom)
				el.Element.Style(s.Grow(1), s.Width(0))
				el.Label("Custom Java executable path").Placeholder("Custom Java executable path")
				el.OnSubmit(func() {
					st := a.Settings.Peek()
					if strings.TrimSpace(st.CustomJavaPath) != "" && !st.JavaScanning {
						a.AddCustomJava()
					}
				})
				primitives.Button("Add", primitives.ButtonSoft).Style(smallSize).Disabled(func() bool {
					return strings.TrimSpace(a.Settings.Get().CustomJavaPath) == "" || a.Settings.Get().JavaScanning
				}).OnClick(func() { a.AddCustomJava() })
			})
			ui.Show(func() bool { return a.Settings.Get().JavaNotice != "" }, func() {
				ui.Text(func() string { return a.Settings.Get().JavaNotice }).Style(noticeSt)
			})
			ui.Show(func() bool { return a.Settings.Get().JavaError != "" }, func() {
				ui.Text(func() string { return a.Settings.Get().JavaError }).Style(errSt)
			})
		})
		ui.Column().Style(card).Children(func() {
			ui.Column().Style(s.Gap(4)).Children(func() {
				ui.Text("Download JDK (Temurin)").Style(sectionTtl)
				ui.Text("Download official Eclipse Temurin JDK runtimes.").Style(sectionHelp)
			})
			for i := 0; i < len(supportedMajors); i += 2 {
				m1 := supportedMajors[i]
				m2 := supportedMajors[i+1]
				ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Start)).Children(func() {
					box(func() { downloadCard(a, m1) })
					box(func() { downloadCard(a, m2) })
				})
			}
		})
		ui.Show(activeDownloads.Get, func() {
			ui.Column().Style(card).Children(func() { downloadProgressSection(a) })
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
	progress := selectJavaDownload(a, major)
	installed := func() bool { return a.Settings.Get().ManagedInstalled[major] }
	status := func() string {
		p := progress.Get()
		if p.Status != "" && p.Status != "cancelled" {
			return p.Status
		}
		if installed() {
			return "completed"
		}
		return "idle"
	}
	ui.Column().Style(dlCard).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
			ui.Text("Java "+itoa(major)).Style(s.FontSize(16), s.FontWeight(s.Bold))
			if major == 21 {
				primitives.Badge("Recommended", primitives.BadgeAccent)
			}
		})
		ui.Text(appmodel.JavaRangeLabel(major)).Style(s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted)))
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Show(func() bool {
				st := status()
				return st == "idle" || st == "failed"
			}, func() {
				primitives.ButtonContent("Download Java "+itoa(major), primitives.ButtonSoft, func() {
					ui.Icon(assets.Icon("download")).Style(s.Width(14), s.Height(14))
					ui.Text("Download").Style(s.NoWrap(true))
				}).Style(smallSize).OnClick(func() { a.DownloadJava(major) })
			})
			ui.Show(func() bool { return activeDownloadStatus(status()) }, func() {
				ui.Text(func() string { return downloadStatusLabel(status()) }).Style(smallMuted)
			})
			ui.Show(func() bool { return status() == "completed" && installed() }, func() {
				primitives.ButtonContent("Remove Java "+itoa(major), primitives.ButtonSoft, func() {
					ui.Icon(assets.Icon("trash")).Style(s.Width(14), s.Height(14))
				}).Style(smallSize).OnClick(func() { a.RequestDeleteManagedJava(major) })
			})
		})
		ui.Show(func() bool { return status() == "failed" }, func() {
			ui.Text(func() string {
				p := progress.Get()
				if p.Error == "" {
					return "Download failed"
				}
				return p.Error
			}).Style(errSt)
		})
		ui.Show(func() bool { return status() == "completed" && !installed() }, func() {
			ui.Text("Ready").Style(noticeSt)
		})
	})
}

func selectJavaDownload(a *appmodel.App, major int) *ui.Memo[services.JavaDownloadProgressEvent] {
	return a.Store.SelectFunc(func(m *appmodel.Model) services.JavaDownloadProgressEvent {
		if m.JavaDownloads == nil {
			return services.JavaDownloadProgressEvent{}
		}
		return m.JavaDownloads[major]
	}, func(x, y services.JavaDownloadProgressEvent) bool { return x == y })
}

func downloadProgressSection(a *appmodel.App) {
	ui.Column().Style(s.Gap(14)).Children(func() {
		ui.Column().Style(s.Gap(4)).Children(func() {
			ui.Text("Download progress").Style(sectionTtl)
			ui.Text("JDK downloads currently running. Pause, resume, or cancel below.").Style(sectionHelp)
		})
		for _, major := range supportedMajors {
			major := major
			progress := selectJavaDownload(a, major)
			ui.Show(func() bool { return activeDownloadStatus(progress.Get().Status) }, func() {
				downloadProgressRow(a, major)
			})
		}
	})
}

func downloadProgressRow(a *appmodel.App, major int) {
	progress := selectJavaDownload(a, major)
	status := func() string { return progress.Get().Status }
	ui.Column().Style(progressRow).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12)).Children(func() {
			ui.Column().Style(s.Gap(3), s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Text("Java "+itoa(major)).Style(s.FontSize(16), s.FontWeight(s.Bold))
				ui.Text(func() string { return downloadStatusLabel(status()) }).Style(smallMuted)
			})
			ui.Text(func() string { return downloadPercentText(progress.Get()) }).Style(s.FontSize(22), s.FontWeight(s.Bold), s.TextColor(theme.AccentForeground))
		})
		ui.ProgressBar(func() float64 { return downloadFraction(progress.Get()) }).Label("Java "+itoa(major)+" download").Style(s.Height(8), s.Radius(4))
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12), s.Wrap(true)).Children(func() {
			ui.Text(func() string { return downloadBytesText(progress.Get()) }).Style(monoSt)
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Show(func() bool { return status() == "downloading" }, func() {
					primitives.ButtonContent("Pause Java "+itoa(major), primitives.ButtonSoft, func() {
						ui.Icon(assets.Icon("player-pause")).Style(s.Width(14), s.Height(14))
						ui.Text("Pause").Style(s.NoWrap(true))
					}).Style(smallSize, s.NoShrink(true)).OnClick(func() {
						a.PauseJavaDownload(major)
					})
				})
				ui.Show(func() bool { return status() == "paused" }, func() {
					primitives.ButtonContent("Resume Java "+itoa(major), primitives.ButtonSoft, func() {
						ui.Icon(assets.Icon("player-play")).Style(s.Width(14), s.Height(14))
						ui.Text("Resume").Style(s.NoWrap(true))
					}).Style(smallSize, s.NoShrink(true)).OnClick(func() {
						a.ResumeJavaDownload(major)
					})
				})
				ui.Show(func() bool { return activeDownloadStatus(status()) }, func() {
					primitives.ButtonContent("Cancel Java "+itoa(major), primitives.ButtonDangerGhost, func() {
						ui.Icon(assets.Icon("x")).Style(s.Width(14), s.Height(14))
						ui.Text("Cancel").Style(s.NoWrap(true))
					}).Style(s.Of(smallSize, s.NoShrink(true))).OnClick(func() {
						a.CancelJavaDownload(major)
					})
				})
			})
		})
	})
}

func activeDownloadStatus(status string) bool {
	switch status {
	case "downloading", "paused", "verifying", "extracting":
		return true
	}
	return false
}

func downloadStatusLabel(status string) string {
	switch status {
	case "downloading":
		return "Downloading"
	case "paused":
		return "Paused"
	case "verifying":
		return "Verifying checksum"
	case "extracting":
		return "Extracting"
	case "completed":
		return "Completed"
	case "failed":
		return "Download failed"
	case "cancelled":
		return "Cancelled"
	}
	return capitalize(status)
}

func downloadFraction(p services.JavaDownloadProgressEvent) float64 {
	if p.TotalBytes <= 0 {
		return -1
	}
	f := float64(p.BytesRead) / float64(p.TotalBytes)
	if f < 0 {
		return 0
	}
	if f > 1 {
		return 1
	}
	return f
}

func downloadPercentText(p services.JavaDownloadProgressEvent) string {
	if p.TotalBytes <= 0 {
		return "--"
	}
	pct := int(float64(p.BytesRead) / float64(p.TotalBytes) * 100)
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	return itoa(pct) + "%"
}

func downloadBytesText(p services.JavaDownloadProgressEvent) string {
	if p.TotalBytes <= 0 {
		return fmt.Sprintf("%.1f MB downloaded", float64(p.BytesRead)/1024/1024)
	}
	return fmt.Sprintf("%.1f MB of %.1f MB downloaded", float64(p.BytesRead)/1024/1024, float64(p.TotalBytes)/1024/1024)
}

func box(fn func()) {
	ui.Box().Style(s.Grow(1), s.Width(0)).Children(fn)
}

func textField(a *appmodel.App, label string, get func() string, set func(string)) {
	ui.Column().Style(fieldStack).Children(func() {
		ui.Text(label).Style(fieldLabel)
		sig := ui.NewSignal("")
		syncField(sig, get, set)
		el := primitives.Input(sig)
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
		ui.Text(label).Style(fieldLabel)
		sig := ui.NewSignal("")
		syncField(sig, get, set)
		primitives.Select(sig, label, primitives.SelectLarge,
			func() string {
				v := sig.Get()
				if v == "" {
					v = get()
				}
				return display(v)
			},
			func() []primitives.SelectOption[string] {
				out := make([]primitives.SelectOption[string], 0, len(choices))
				for _, c := range choices {
					out = append(out, primitives.SelectOption[string]{Value: c, Label: display(c)})
				}
				return out
			})
	})
}

// toggleRowOf renders a label with help on the left and a visible
// switch on the right; disabled rows ignore the label click.
func toggleRowOf(label, help string, get func() bool, set func(bool), disabled func() bool) {
	ui.Row().Style(toggleRow).Children(func() {
		sig := ui.NewSignal(false)
		ui.Watch(func() bool { return get() }, func(v bool, _ bool) {
			if sig.Peek() != v {
				sig.Set(v)
			}
		})
		ui.Watch(func() bool { return sig.Get() }, func(v bool, _ bool) { set(v) })
		ui.Column().Style(s.Gap(4), s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(label).Style(s.FontSize(15), s.FontWeight(s.Medium)).OnClick(func() {
				if !disabled() {
					sig.Set(!sig.Peek())
				}
			})
			if help != "" {
				ui.Text(help).Style(sectionHelp)
			}
		})
		primitives.Switch(sig, label).Disabled(disabled)
	})
}

func themeLabel(v string) string {
	switch v {
	case "dark":
		return "Dark"
	case "light":
		return "Light"
	}
	return v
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
