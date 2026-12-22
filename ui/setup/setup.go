// Package setup is the first-run setup wizard (Fase 7): Welcome → Java →
// Account → Ready, shown when the launcher has no accounts yet.
package setup

import (
	"strings"

	"plumelauncher/assets"
	"plumelauncher/ui/appmodel"
	"plumelauncher/ui/theme"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	root      = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(24))
	card      = s.Of(s.Width(420), s.Gap(18))
	stepRow   = s.Of(s.Width(s.Fill), s.Align(s.Start), s.Justify(s.SpaceBetween), s.Gap(4))
	stepCol   = s.Of(s.Grow(1), s.Align(s.Center), s.Gap(4))
	dot       = s.Of(s.Width(34), s.Height(34), s.Radius(999), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	dotActive = s.Of(s.Background(s.Palette.Accent), s.BorderColor(s.Palette.Accent))
	dotDone   = s.Of(s.Background(s.Palette.Accent.Alpha(0.15)), s.BorderColor(s.Palette.Accent.Alpha(0.4)))
	centered  = s.Of(s.Align(s.Center), s.Gap(8), s.Width(s.Fill))
	heading   = s.Of(s.FontSize(20), s.FontWeight(s.Bold), s.TextAlign(s.Center))
	sub       = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center))
	factBox   = s.Of(s.Width(s.Fill), s.Padding(10), s.Gap(8), s.Radius(8), s.Background(theme.Card), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	factRow   = s.Of(s.Width(s.Fill), s.Gap(8), s.Align(s.Center))
	primary   = s.Of(s.Width(s.Fill), s.Height(40), s.Radius(8), s.Align(s.Center), s.Justify(s.Center), s.FontSize(13), s.FontWeight(s.Bold), s.Background(s.Palette.Text), s.TextColor(s.Palette.Background))
	ghost     = s.Of(s.Width(s.Fill), s.Height(36), s.Radius(8), s.Align(s.Center), s.Justify(s.Center), s.FontSize(12), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Hover(s.Background(s.Palette.SurfaceHover)))
	sideBtn   = s.Of(s.Padding(6, 12), s.Radius(8), s.FontSize(12), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Hover(s.Background(s.Palette.SurfaceHover)))
	rowBtns   = s.Of(s.Width(s.Fill), s.Gap(8))
	inputSt   = s.Of(s.Width(s.Fill), s.Height(38), s.Padding(8, 10), s.Radius(8), s.FontSize(13), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	tile      = s.Of(s.Grow(1), s.Padding(10), s.Gap(6), s.Radius(10), s.Align(s.Center), s.Background(theme.Card), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Hover(s.Background(s.Palette.SurfaceHover)))
	javaRow   = s.Of(s.Width(s.Fill), s.Padding(8, 10), s.Gap(8), s.Align(s.Center), s.Radius(8), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(theme.Card))
	errSt     = s.Of(s.FontSize(12), s.TextColor(s.Palette.Danger))
	mutedSt   = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
)

var stepLabels = []string{"Welcome", "Java", "Account", "Ready"}

// Wizard renders the setup wizard when Setup.Active is true.
func Wizard(a *appmodel.App) {
	ui.Box().Style(root).Children(func() {
		ui.Column().Style(card).Children(func() {
			indicator(a)
			ui.DynamicOn(func() int { return a.Setup.Get().Step }, func(step int) {
				switch step {
				case 1:
					welcomeStep(a)
				case 2:
					javaStep(a)
				case 3:
					accountStep(a)
				default:
					readyStep(a)
				}
			})
		})
	})
}

func indicator(a *appmodel.App) {
	ui.DynamicOn(func() int { return a.Setup.Get().Step }, func(cur int) {
		indicatorRow(cur)
	})
}

func indicatorRow(cur int) {
	ui.Column().Style(s.Gap(8)).Children(func() {
		ui.Row().Style(stepRow).Children(func() {
			for i, label := range stepLabels {
				num := i + 1
				active := cur == num
				done := cur > num
				numCopy, labelCopy, activeCopy, doneCopy := num, label, active, done
				ui.Column().Style(stepCol).Children(func() {
					dotSt := dot
					if activeCopy {
						dotSt = s.Of(dot, dotActive)
					} else if doneCopy {
						dotSt = s.Of(dot, dotDone)
					}
					ui.Box().Style(dotSt).Children(func() {
						if doneCopy {
							ui.Icon(assets.Icon("circle-check")).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.Accent))
						} else {
							ui.Text(itoa(numCopy)).Style(s.FontSize(12), s.FontWeight(s.Bold))
						}
					})
					ui.Text(labelCopy).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
				})
			}
		})
		ui.ProgressBar(float64(cur) / 4).Label("Setup progress").Style(s.Height(4))
	})
}

func welcomeStep(a *appmodel.App) {
	ui.Column().Style(s.Gap(14)).Children(func() {
		ui.Column().Style(centered).Children(func() {
			ui.Image(assets.PlumeMark()).Style(s.Width(56), s.Height(56), s.Radius(12))
			ui.Text("Plume Launcher").Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
			ui.Text("Set up once. Launch clean.").Style(heading)
			ui.Text("Configure Java and an account. Everything else lives under one data root.").Style(sub)
		})
		ui.Column().Style(factBox).Children(func() {
			fact("stack-2", "Isolated instances with shared assets")
			fact("terminal-2", "Exact Java major per Minecraft version")
			fact("shield", "Offline play and online sessions kept safely on this device")
		})
		ui.ButtonBase().Label("Continue").Style(primary).OnClick(func() { a.SetupNext() }).Children(func() {
			ui.Text("Continue")
		})
	})
}

func fact(icon, text string) {
	ui.Row().Style(factRow).Children(func() {
		ui.Icon(assets.Icon(icon)).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
		ui.Text(text).Style(s.FontSize(13))
	})
}

func javaStep(a *appmodel.App) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Column().Style(centered).Children(func() {
			ui.Text("Java runtime").Style(heading)
			ui.Text("Each Minecraft version needs a minimum Java version. The launcher picks it automatically.").Style(sub)
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
			ui.Text("Detected on this machine").Style(s.Of(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted)))
			ui.ButtonBase().Label("Rescan").Style(sideBtn).OnClick(func() { a.ScanSetupJava() }).Children(func() {
				ui.Icon(assets.Icon("refresh")).Style(s.Width(12), s.Height(12))
				ui.Text("Rescan")
			})
		})
		ui.Show(func() bool { return a.Setup.Get().LoadingJava }, func() {
			ui.Text("Scanning...").Style(mutedSt)
		}, func() {
			ui.Show(func() bool { return len(a.Setup.Get().JavaList) == 0 }, func() {
				ui.Text("No Java found. Continue to skip; you can set a Java path later in Settings.").Style(mutedSt)
			}, func() {
				ui.Column().Style(s.Gap(6)).Children(func() {
					for _, j := range a.Setup.Peek().JavaList {
						jp := j.Path
						ver := j.Version
						ui.ButtonBase().Label("Java "+ver+" "+jp).Style(javaRow, s.Dynamic(func() s.Attr {
							if a.Setup.Get().SelectedJava == jp {
								return s.Background(s.Palette.Accent.Alpha(0.12))
							}
							return s.Attr{}
						})).OnClick(func() { a.SetupSetSelectedJava(jp) }).Children(func() {
							ui.Text("Java "+ver).Style(s.FontSize(12), s.FontWeight(s.Bold))
							ui.Text(jp).Style(s.Of(s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.Width(s.Fill)))
						})
					}
				})
			})
		})
		ui.Show(func() bool { return a.Setup.Get().Error != "" }, func() {
			ui.Text(func() string { return a.Setup.Get().Error }).Style(errSt)
		})
		ui.Row().Style(rowBtns).Children(func() {
			ui.ButtonBase().Label("Back").Style(s.Of(ghost, s.Width(s.Auto), s.Padding(6, 12))).OnClick(func() { a.SetupBack() }).Children(func() {
				ui.Text("Back")
			})
			ui.ButtonBase().Label("Continue").Style(s.Of(primary, s.Grow(1), s.Width(s.Auto))).OnClick(func() { a.SetupSaveJava() }).Children(func() {
				ui.Text("Continue")
			})
		})
	})
}

func accountStep(a *appmodel.App) {
	submitOnEnter := func() {
		st := a.Setup.Peek()
		if st.Saving {
			return
		}
		if st.AccountType != "microsoft" {
			if strings.TrimSpace(st.Username) == "" {
				return
			}
			if st.AccountType == "ely.by" && st.Password == "" {
				return
			}
		}
		a.SetupCreateAccount()
	}
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Column().Style(centered).Children(func() {
			ui.Text("Add account").Style(heading)
			ui.Text("Pick offline play, Ely.by, or Microsoft. Tokens stay safely on this device.").Style(sub)
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			for _, c := range []struct{ id, title, sub string }{
				{"offline", "Offline", "Local profile"},
				{"ely.by", "Ely.by", "Online session"},
				{"microsoft", "Microsoft", "Online session"},
			} {
				id, title, subLabel := c.id, c.title, c.sub
				ui.ButtonBase().Label(title).Style(tile, s.Dynamic(func() s.Attr {
					if a.Setup.Get().AccountType == id {
						return s.Of(s.Background(s.Palette.Accent.Alpha(0.12)), s.BorderColor(s.Palette.Accent.Alpha(0.5)))
					}
					return s.Attr{}
				})).OnClick(func() { a.SetupSetAccountType(id) }).Children(func() {
					ui.Column().Style(s.Align(s.Center), s.Gap(2)).Children(func() {
						ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Bold))
						ui.Text(subLabel).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
					})
				})
			}
		})
		ui.Show(func() bool { return a.Setup.Get().AccountType == "microsoft" }, func() {
			ui.Text("Opens a Microsoft sign-in window. Tokens stay safely on this device.").Style(sub)
		}, func() {
			ui.Column().Style(s.Gap(8)).Children(func() {
				ui.Column().Style(s.Gap(4)).Children(func() {
					ui.Text("Username").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
					un := ui.NewSignal("")
					ui.Watch(func() string { return un.Get() }, func(v string, _ string) { a.SetupSetUsername(v) })
					ui.Watch(func() string { return a.Setup.Get().Username }, func(v string, _ string) {
						if un.Peek() != v {
							un.Set(v)
						}
					})

					el := ui.TextInputBase(un)
					el.Element.Style(inputSt)
					el.Label("Username")
					el.OnSubmit(submitOnEnter)
				})
				ui.Show(func() bool { return a.Setup.Get().AccountType == "ely.by" }, func() {
					ui.Column().Style(s.Gap(4)).Children(func() {
						ui.Text("Password").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
						pw := ui.NewSignal("")
						ui.Watch(func() string { return pw.Get() }, func(v string, _ string) { a.SetupSetPassword(v) })
						el := ui.TextInputBase(pw)
						el.Element.Style(inputSt)
						el.Password(true)
						el.Label("Password")
						el.OnSubmit(submitOnEnter)
					})
				})
			})
		})
		ui.Show(func() bool { return a.Setup.Get().Error != "" }, func() {
			ui.Text(func() string { return a.Setup.Get().Error }).Style(errSt)
		})
		ui.Row().Style(rowBtns).Children(func() {
			ui.ButtonBase().Label("Back").Style(s.Of(ghost, s.Width(s.Auto), s.Padding(6, 12))).OnClick(func() { a.SetupBack() }).Children(func() {
				ui.Text("Back")
			})
			ui.ButtonBase().Label("Create account").Style(s.Of(primary, s.Grow(1), s.Width(s.Auto))).Disabled(func() bool {
				st := a.Setup.Get()
				if st.Saving {
					return true
				}
				if st.AccountType == "microsoft" {
					return false
				}
				if strings.TrimSpace(st.Username) == "" {
					return true
				}
				return st.AccountType == "ely.by" && st.Password == ""
			}).OnClick(func() { a.SetupCreateAccount() }).Children(func() {
				ui.Text(func() string {
					if a.Setup.Get().Saving {
						return "Working..."
					}
					return "Create account"
				})
			})
		})
	})
}

func readyStep(a *appmodel.App) {
	ui.Column().Style(s.Gap(14)).Children(func() {
		ui.Column().Style(centered).Children(func() {
			ui.Icon(assets.Icon("circle-check")).Style(s.Width(44), s.Height(44), s.TextColor(s.Palette.Accent))
			ui.Text("Ready").Style(heading)
			ui.Text("Opening the instance library.").Style(sub)
		})
		ui.ButtonBase().Label("Continue").Style(primary).OnClick(func() { a.SetupComplete() }).Children(func() {
			ui.Text("Continue")
		})
	})
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [8]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
