// Package settings is the Settings sheet (Fase 7): sidebar with General,
// Java, Data and About sections, plus the A-6 reduced-motion choice.
package settings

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
	panel      = s.Of(s.Width(720), s.Height(560), s.Radius(12), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Shadow(s.BoxShadow{Y: 8, Blur: 28, Color: s.RGBA(0, 0, 0, 0.40)}))
	header     = s.Of(s.Width(s.Fill), s.Padding(14, 20), s.Align(s.Center), s.Justify(s.SpaceBetween), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))
	bodyRow    = s.Of(s.Width(s.Fill), s.Grow(1), s.Height(0))
	navCol     = s.Of(s.Width(140), s.Height(s.Fill), s.Padding(8), s.Gap(4), s.BorderWidth(0, 1, 0, 0), s.BorderColor(s.Palette.Border))
	navBtn     = s.Of(s.Width(s.Fill), s.Padding(8, 10), s.Radius(8), s.Gap(8), s.Align(s.Center), s.FontSize(12), s.FontWeight(s.Medium), s.Hover(s.Background(s.Palette.SurfaceHover)))
	navOn      = s.Of(s.Background(s.Palette.Accent.Alpha(0.12)), s.TextColor(s.Palette.Accent))
	navOff     = s.Of(s.TextColor(s.Palette.TextMuted))
	contentCol = s.Of(s.Grow(1), s.Width(0), s.Height(s.Fill), s.Padding(18, 20), s.Gap(14))
	footer     = s.Of(s.Width(s.Fill), s.Padding(10, 20), s.Align(s.Center), s.Justify(s.End), s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border))
	sectionTtl = s.Of(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
	fieldStack = s.Of(s.Gap(4))
	card       = s.Of(s.Width(s.Fill), s.Padding(14), s.Gap(8), s.Radius(8), s.Background(theme.Card), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	inputSt    = s.Of(s.Width(s.Fill), s.Height(34), s.Padding(6, 10), s.Radius(8), s.FontSize(12), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	selectSt   = s.Of(s.Width(s.Fill), s.Height(34), s.Padding(6, 10), s.Radius(8), s.FontSize(12), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	popupSt    = s.Of(s.Padding(4), s.Gap(2), s.Radius(8), s.MaxHeight(220), s.Overflow(s.Scroll), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	itemSt     = s.Of(s.Padding(4, 8), s.Radius(6), s.FontSize(12), s.Hover(s.Background(s.Palette.SurfaceHover)))
	ghostBtn   = s.Of(s.Padding(5, 12), s.Radius(8), s.FontSize(12), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Hover(s.Background(s.Palette.SurfaceHover)))
	primaryBtn = s.Of(s.Padding(5, 14), s.Radius(8), s.FontSize(12), s.FontWeight(s.Bold), s.Background(s.Palette.Text), s.TextColor(s.Palette.Background))
	iconBtn    = s.Of(s.Width(28), s.Height(28), s.Radius(6), s.Align(s.Center), s.Justify(s.Center), s.Hover(s.Background(s.Palette.SurfaceHover)))
	smallMuted = s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
	errSt      = s.Of(s.FontSize(12), s.TextColor(s.Palette.Danger))
	noticeSt   = s.Of(s.FontSize(11), s.TextColor(s.Palette.Warning))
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

// Sheet is the Settings modal.
func Sheet(a *appmodel.App) {
	ui.Dialog(a.SettingsOpen, func(p ui.Element) {
		p.Style(panel)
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
					selectField("Reduce motion", []string{"follow-system", "reduced", "full"}, motionLabel, func() string {
						return a.Settings.Get().MotionMode
					}, func(v string) { a.SetMotionMode(v) })
				})
			})
		})
		ui.Column().Style(card).Children(func() {
			ui.Text("GLOBAL INSTANCES").Style(sectionTtl)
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
					textField("Default width", func() string { return a.Settings.Get().Draft.DefaultResolutionW }, func(v string) {
						a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.DefaultResolutionW = v })
					})
				})
				box(func() {
					textField("Default height", func() string { return a.Settings.Get().Draft.DefaultResolutionH }, func(v string) {
						a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.DefaultResolutionH = v })
					})
				})
			})
			ui.Text("Memory").Style(sectionTtl)
			ui.Row().Style(s.Gap(12)).Children(func() {
				box(func() {
					textField("Min RAM (MB)", func() string { return a.Settings.Get().Draft.DefaultMinRamMB }, func(v string) {
						a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.DefaultMinRamMB = v })
					})
				})
				box(func() {
					textField("Max RAM (MB)", func() string { return a.Settings.Get().Draft.DefaultMaxRamMB }, func(v string) {
						a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.DefaultMaxRamMB = v })
					})
				})
			})
			textField("Default JVM arguments", func() string { return a.Settings.Get().Draft.DefaultJvmArgs }, func(v string) {
				a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.DefaultJvmArgs = v })
			})
			textField("Wrapper command", func() string { return a.Settings.Get().Draft.WrapperCommand }, func(v string) {
				a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.WrapperCommand = v })
			})
		})
		ui.Column().Style(card).Children(func() {
			ui.Text("DISCORD RICH PRESENCE").Style(sectionTtl)
			ui.Text("Show your Minecraft activity on your Discord profile. Applies the next time you launch an instance.").Style(smallMuted)
			boolField("Show activity in Discord", func() bool { return a.Settings.Get().Draft.DiscordPresenceEnabled }, func(v bool) {
				a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.DiscordPresenceEnabled = v })
			})
			boolField("Instance name", func() bool { return a.Settings.Get().Draft.DiscordShowInstance }, func(v bool) {
				a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.DiscordShowInstance = v })
			})
			boolField("Minecraft version", func() bool { return a.Settings.Get().Draft.DiscordShowVersion }, func(v bool) {
				a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.DiscordShowVersion = v })
			})
			boolField("Mod loader (Fabric/Quilt)", func() bool { return a.Settings.Get().Draft.DiscordShowLoader }, func(v bool) {
				a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.DiscordShowLoader = v })
			})
			boolField("Elapsed time", func() bool { return a.Settings.Get().Draft.DiscordShowElapsed }, func(v bool) {
				a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.DiscordShowElapsed = v })
			})
			boolField("Server address", func() bool { return a.Settings.Get().Draft.DiscordShowServer }, func(v bool) {
				a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.DiscordShowServer = v })
			})
			ui.Show(func() bool { return a.Settings.Get().Presence != "" }, func() {
				ui.Text(func() string { return "Discord: " + presenceLabel(a.Settings.Get().Presence) }).Style(smallMuted)
			})
			presencePreview(a)
		})
	})
}

func presencePreview(a *appmodel.App) {
	ui.Show(func() bool {
		return a.Settings.Get().Draft.DiscordPresenceEnabled
	}, func() {
		ui.Column().Style(s.Gap(2), s.Padding(8, 10), s.Radius(6), s.Background(s.Palette.Surface)).Children(func() {
			ui.Text("Discord preview").Style(sectionTtl)
			ui.Text(func() string {
				st := a.Settings.Get()
				line := "Playing Minecraft"
				if st.Draft.DiscordShowVersion {
					if insts := a.Store.Get().Instances; len(insts) > 0 {
						line += " " + insts[0].MCVersion
					}
				}
				return line
			}).Style(s.FontSize(12), s.FontWeight(s.Medium))
			ui.Show(func() bool {
				return a.Settings.Get().Draft.DiscordShowInstance && len(a.Store.Get().Instances) > 0
			}, func() {
				ui.Text(func() string {
					if insts := a.Store.Get().Instances; len(insts) > 0 {
						return insts[0].Name
					}
					return ""
				}).Style(smallMuted)
			})
		})
	})
}

func javaTab(a *appmodel.App) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Column().Style(card).Children(func() {
			ui.Text("JAVA").Style(sectionTtl)
			textField("Default Java path", func() string { return a.Settings.Get().Draft.DefaultJavaPath }, func(v string) {
				a.UpdateLauncherDraft(func(d *appmodel.LauncherDraft) { d.DefaultJavaPath = v })
			})
			ui.Text("Java runtime manager (scan, managed runtimes) arrives in a later phase.").Style(smallMuted)
		})
	})
}

func dataTab(a *appmodel.App) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Column().Style(card).Children(func() {
			ui.Text("DATA ROOT").Style(sectionTtl)
			ui.Text("Accounts, settings, logs, instances, assets, versions, and cache. Applies after restart. Existing data is not moved.").Style(smallMuted)
			ui.Show(func() bool { return a.Settings.Get().Portable }, func() {
				ui.Text("Portable mode: data is stored beside the application. Move the app folder to relocate everything together.").Style(s.Of(smallMuted, s.TextColor(s.Palette.Success)))
			})
			path := ui.NewSignal(a.Settings.Peek().DataRoot)
			ui.Watch(func() string { return path.Get() }, func(v string, _ string) { a.SetSettingsDataRoot(v) })
			el := ui.TextInputBase(path)
			el.Element.Style(inputSt)
			el.Label("Path")
			ui.Row().Style(s.Gap(8)).Children(func() {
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
				ui.Text(func() string { return a.Settings.Get().DataNotice }).Style(noticeSt)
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
			ui.Text(platformLabel()).Style(s.FontSize(12), s.FontWeight(s.Medium))
		})
		ui.Column().Style(card).Children(func() {
			ui.Text("SOURCE").Style(sectionTtl)
			ui.Text("github.com/Plume-MC/PlumeLauncher").Style(s.FontSize(12), s.FontWeight(s.Medium))
		})
	})
}

func box(fn func()) {
	ui.Box().Style(s.Grow(1), s.Width(0)).Children(fn)
}

func textField(label string, get func() string, set func(string)) {
	ui.Column().Style(fieldStack).Children(func() {
		ui.Text(label).Style(s.FontSize(11), s.FontWeight(s.Medium))
		sig := ui.NewSignal("")
		syncField(sig, get, set)
		el := ui.TextInputBase(sig)
		el.Element.Style(inputSt)
		el.Label(label).Placeholder("Default")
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
			})
		})
		parts.Popup(func(p ui.Element) {
			p.Style(popupSt)
			for _, c := range choices {
				parts.Item(c).Label(display(c)).Style(itemSt).Children(func() { ui.Text(display(c)) })
			}
		})
	})
}

func boolField(label string, get func() bool, set func(bool)) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
		ui.Text(label).Style(s.FontSize(12))
		sig := ui.NewSignal(false)
		syncField(sig, get, set)
		ui.SwitchBase(sig).Label(label)
	})
}

func capitalize(v string) string {
	if v == "" {
		return v
	}
	return strings.ToUpper(v[:1]) + v[1:]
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

var _ = primitives.Badge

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
