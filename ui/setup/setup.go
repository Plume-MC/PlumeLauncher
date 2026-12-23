// Package setup is the first-run setup wizard: Welcome -> Java -> Account ->
// Ready, shown when the launcher has no accounts yet.
package setup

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
	root        = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(24))
	panel       = s.Of(s.Width(920), s.MaxWidth(s.Percent(94)), s.Height(600), s.MaxHeight(s.Percent(92)), s.Radius(18), s.Overflow(s.Clip), s.Background(theme.Card), s.Shadow(s.BoxShadow{Y: 16, Blur: 40, Color: s.RGBA(0, 0, 0, 0.45)}))
	brandCol    = s.Of(s.Width(240), s.Height(s.Fill), s.Padding(24), s.Background(theme.Sidebar))
	brandPlaque = s.Of(s.Width(96), s.Height(96), s.Radius(24), s.Background(theme.Strip), s.Align(s.Center), s.Justify(s.Center))
	brandTitle  = s.Of(s.FontSize(17), s.FontWeight(s.Bold), s.TextAlign(s.Center))
	brandVer    = s.Of(s.Font(theme.FontMono), s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center))
	formCol     = s.Of(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Padding(20, 28), s.Gap(14))
	stepRow     = s.Of(s.Width(s.Fill), s.Align(s.Start), s.Justify(s.SpaceBetween), s.Gap(8))
	stepCol     = s.Of(s.Grow(1), s.Align(s.Center), s.Gap(8))
	dot         = s.Of(s.Width(34), s.Height(34), s.Radius(999), s.Align(s.Center), s.Justify(s.Center), s.Background(theme.MetaStrip), primitives.LuxeAnimate)
	dotActive   = s.Of(s.Background(s.Palette.Accent))
	dotDone     = s.Of(s.Background(s.Palette.Accent.Alpha(0.15)))
	stepLabel   = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	stepLabelOn = s.Of(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
	content     = s.Of(s.Width(s.Fill), s.Gap(16), s.Padding(4, 0))
	centered    = s.Of(s.Align(s.Center), s.Gap(8), s.Width(s.Fill))
	heading     = s.Of(s.FontSize(24), s.FontWeight(s.Bold), s.TextAlign(s.Center))
	sub         = s.Of(s.FontSize(14), s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center))
	primary     = s.Of(s.Height(46), s.Padding(10, 24), s.Radius(11), s.Gap(8), s.Align(s.Center), s.Justify(s.Center), s.FontSize(15), s.FontWeight(s.Bold), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), primitives.LuxeAnimate,
		s.Hover(s.Background(s.Palette.AccentHover), s.Y(-1), s.Scale(1.02), s.Shadow(s.BoxShadow{Y: 6, Blur: 16, Color: s.Palette.Accent.Alpha(0.30)})), s.Pressed(s.Y(0), s.Scale(0.97)))
	ghost = s.Of(s.Height(46), s.Padding(10, 20), s.Radius(11), s.Gap(8), s.Align(s.Center), s.Justify(s.Center), s.FontSize(14), s.FontWeight(s.Semibold), s.Background(theme.MetaStrip), s.TextColor(s.Palette.Text), primitives.LuxeAnimate,
		s.Hover(s.Background(s.Palette.SurfaceHover), s.Y(-1)), s.Pressed(s.Y(0), s.Scale(0.97)))
	smallBtn = s.Of(s.Height(40), s.Padding(8, 14), s.Radius(10), s.Gap(8), s.Align(s.Center), s.Justify(s.Center), s.FontSize(13), s.FontWeight(s.Semibold), s.Background(theme.MetaStrip), s.TextColor(s.Palette.Text), primitives.LuxeAnimate,
		s.Hover(s.Background(s.Palette.SurfaceHover), s.Y(-1)), s.Pressed(s.Y(0), s.Scale(0.97)))
	rowBtns    = s.Of(s.Width(s.Fill), s.Gap(10), s.Align(s.Center))
	inputSt    = s.Of(s.Width(s.Fill), s.Height(48), s.Padding(10, 14), s.Radius(12), s.FontSize(15), s.Background(theme.MetaStrip))
	fieldLabel = s.Of(s.FontSize(14), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
	fieldStack = s.Of(s.Gap(8))
	eyeBtn     = s.Of(s.Width(48), s.Height(48), s.Radius(12), s.Align(s.Center), s.Justify(s.Center), s.Background(theme.MetaStrip), primitives.LuxeAnimate, s.Hover(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Scale(0.96)))
	tile       = s.Of(s.Grow(1), s.Padding(14, 12), s.Gap(6), s.Radius(14), s.Align(s.Center), s.Background(theme.MetaStrip), primitives.LuxeAnimate,
		s.Hover(s.Background(s.Palette.SurfaceHover), s.Y(-1)), s.Pressed(s.Y(0), s.Scale(0.98)))
	tileOn  = s.Of(s.Background(theme.Strip))
	javaRow = s.Of(s.Width(s.Fill), s.Padding(12, 14), s.Gap(12), s.Align(s.Center), s.Radius(14), s.Background(theme.MetaStrip), primitives.LuxeAnimate,
		s.Hover(s.Background(s.Palette.SurfaceHover), s.Y(-1)), s.Pressed(s.Y(0), s.Scale(0.995)))
	javaOn   = s.Of(s.Background(theme.Strip))
	infoBox  = s.Of(s.Width(s.Fill), s.Padding(14, 16), s.Radius(12), s.Background(theme.MetaStrip))
	emptyBox = s.Of(s.Width(s.Fill), s.Padding(18, 16), s.Radius(14), s.Background(theme.MetaStrip))
	errBox   = s.Of(s.Width(s.Fill), s.Padding(12, 14), s.Radius(12), s.Gap(10), s.Align(s.Start), s.Background(s.Palette.Danger.Alpha(0.12)))
	errSt    = s.Of(s.FontSize(13), s.TextColor(s.Palette.Danger))
	mutedSt  = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	badgeSt  = s.Of(s.Padding(2, 8), s.Radius(10), s.FontSize(12), s.FontWeight(s.Semibold), s.Background(s.Palette.Accent.Alpha(0.16)), s.TextColor(s.Palette.Accent))
)

var stepLabels = []string{"Welcome", "Java", "Account", "Ready"}

// Wizard renders the first-run wizard when Setup.Active is true.
func Wizard(a *appmodel.App) {
	ui.Box().Style(root).Children(func() {
		ui.Row().Style(panel, primitives.PanelAnimate, primitives.PanelEnter, primitives.PanelExit).Children(func() {
			brandPanel()
			ui.Column().Style(formCol).Children(func() {
				indicator(a)
				ui.DynamicOn(func() int { return a.Setup.Get().Step }, func(step int) {
					switch step {
					case 1, 4:
						ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.Height(0), s.Align(s.Center), s.Justify(s.Center), primitives.PanelAnimate, s.Enter(s.Opacity(0), s.Y(10)), s.Exit(s.Opacity(0))).Children(func() {
							ui.Column().Style(content, s.MaxWidth(560)).Children(func() {
								if step == 1 {
									welcomeStep(a)
								} else {
									readyStep(a)
								}
							})
						})
					default:
						ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.Height(0), primitives.PanelAnimate, s.Enter(s.Opacity(0), s.Y(10)), s.Exit(s.Opacity(0))).Children(func() {
							ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
								ui.Box().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
									ui.Column().Style(content, s.MaxWidth(560)).Children(func() {
										if step == 2 {
											javaStep(a)
										} else {
											accountStep(a)
										}
									})
								})
							})
						})
					}
				})
			})
		})
	})
}

func brandPanel() {
	ui.Column().Style(brandCol).Children(func() {
		ui.Spacer()
		ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
			ui.Box().Style(brandPlaque).Children(func() {
				ui.Image(assets.PlumeMark()).Style(s.Width(60), s.Height(60), s.Radius(14))
			})
			ui.Text("Plume Launcher").Style(brandTitle)
			ui.Text("v1.2.0").Style(brandVer)
		})
		ui.Spacer()
	})
}

func indicator(a *appmodel.App) {
	ui.DynamicOn(func() int { return a.Setup.Get().Step }, func(cur int) {
		indicatorRow(cur)
	})
}

func indicatorRow(cur int) {
	ui.Column().Style(s.Gap(10)).Children(func() {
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
							ui.Icon(assets.Icon("circle-check")).Style(s.Width(18), s.Height(18), s.TextColor(s.Palette.Accent))
						} else if activeCopy {
							ui.Text(itoa(numCopy)).Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(s.Palette.AccentText))
						} else {
							ui.Text(itoa(numCopy)).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
						}
					})
					labelSt := stepLabel
					if activeCopy {
						labelSt = stepLabelOn
					}
					ui.Text(labelCopy).Style(labelSt)
				})
			}
		})
		ui.ProgressBar(func() float64 { return float64(cur) / 4 }).Label("Setup progress").Style(s.Height(6), s.Radius(3))
	})
}

func welcomeStep(a *appmodel.App) {
	ui.Column().Style(s.Gap(22), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
		ui.Column().Style(centered).Children(func() {
			ui.Text("Set up once. Launch clean.").Style(heading)
			ui.Text("Configure Java and an account. Everything else lives under one data root.").Style(sub)
		})
		ui.ButtonBase().Label("Continue").Style(primary, s.Width(s.Fill)).OnClick(func() { a.SetupNext() }).Children(func() {
			ui.Text("Continue")
		})
	})
}

func javaStep(a *appmodel.App) {
	ui.Column().Style(s.Gap(16)).Children(func() {
		ui.Column().Style(centered).Children(func() {
			ui.Text("Java runtime").Style(heading)
			ui.Text("Each Minecraft version needs a minimum Java version. The launcher picks it automatically.").Style(sub)
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center), s.Gap(12)).Children(func() {
			ui.Text("Detected on this machine").Style(s.Of(s.FontSize(14), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted)))
			ui.ButtonBase().Label("Rescan").Style(smallBtn).OnClick(func() { a.ScanSetupJava() }).Children(func() {
				ui.Icon(assets.Icon("refresh")).Style(s.Width(14), s.Height(14))
				ui.Text("Rescan")
			})
		})
		ui.Show(func() bool { return a.Setup.Get().LoadingJava }, func() {
			ui.Column().Style(s.Gap(10)).Children(func() {
				ui.Text("Scanning for Java…").Style(mutedSt)
				ui.ProgressBar(-1.0).Label("Scanning for Java").Style(s.Height(4))
			})
		}, func() {
			ui.Show(func() bool { return len(a.Setup.Get().JavaList) == 0 }, func() {
				ui.Box().Style(emptyBox).Children(func() {
					ui.Text("No Java found. Continue to skip; you can set a Java path later in Settings.").Style(mutedSt)
				})
			}, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
					for _, j := range a.Setup.Peek().JavaList {
						jp := j.Path
						ver := j.Version
						ui.ButtonBase().Label("Java "+ver+" "+jp).Style(javaRow, s.Dynamic(func() s.Attr {
							if a.Setup.Get().SelectedJava == jp {
								return javaOn
							}
							return s.Attr{}
						})).OnClick(func() { a.SetupSetSelectedJava(jp) }).Children(func() {
							ui.Column().Style(s.Gap(3), s.Grow(1), s.MinWidth(0)).Children(func() {
								ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
									ui.Text("Java "+ver).Style(s.FontSize(15), s.FontWeight(s.Bold))
									ui.Show(func() bool { return a.Setup.Get().SelectedJava == jp }, func() {
										ui.Text("Selected").Style(badgeSt)
									})
								})
								ui.Text(jp).Style(s.Font(theme.FontMono), s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
							})
							ui.Show(func() bool { return a.Setup.Get().SelectedJava == jp }, func() {
								ui.Icon(assets.Icon("check")).Style(s.Width(18), s.Height(18), s.TextColor(s.Palette.Accent))
							})
						})
					}
				})
			})
		})
		ui.Show(func() bool { return a.Setup.Get().Error != "" }, func() {
			errorBanner(func() string { return a.Setup.Get().Error })
		})
		ui.Row().Style(rowBtns).Children(func() {
			ui.ButtonBase().Label("Back").Style(ghost).OnClick(func() { a.SetupBack() }).Children(func() {
				ui.Text("Back")
			})
			ui.ButtonBase().Label("Continue").Style(primary, s.Grow(1)).OnClick(func() { a.SetupSaveJava() }).Children(func() {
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
	ui.Column().Style(s.Gap(16)).Children(func() {
		ui.Column().Style(centered).Children(func() {
			ui.Text("Add account").Style(heading)
			ui.Text("Pick offline play, Ely.by, or Microsoft. Tokens stay safely on this device.").Style(sub)
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			for _, c := range []struct{ id, title, subLabel, icon string }{
				{"offline", "Offline", "Local profile", "user-circle"},
				{"ely.by", "Ely.by", "Online session", "cloud"},
				{"microsoft", "Microsoft", "Online session", "device-desktop"},
			} {
				id, title, subLabel, icon := c.id, c.title, c.subLabel, c.icon
				ui.ButtonBase().Label(title).Style(tile, s.Dynamic(func() s.Attr {
					if a.Setup.Get().AccountType == id {
						return tileOn
					}
					return s.Attr{}
				})).OnClick(func() { a.SetupSetAccountType(id) }).Children(func() {
					ui.Column().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
						ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
							ui.Icon(assets.Icon(icon)).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
							ui.Text(title).Style(s.FontSize(15), s.FontWeight(s.Bold))
						})
						ui.Text(subLabel).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
						ui.Show(func() bool { return a.Setup.Get().AccountType == id }, func() {
							ui.Icon(assets.Icon("check")).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.Accent))
						})
					})
				})
			}
		})
		ui.Show(func() bool { return a.Setup.Get().AccountType == "microsoft" }, func() {
			ui.Box().Style(infoBox).Children(func() {
				ui.Row().Style(s.Gap(10), s.Align(s.Start)).Children(func() {
					ui.Icon(assets.Icon("device-desktop")).Style(s.Width(18), s.Height(18), s.TextColor(s.Palette.TextMuted))
					ui.Text("Opens a Microsoft sign-in window. Tokens stay safely on this device.").Style(s.FontSize(14), s.TextColor(s.Palette.TextMuted), s.Grow(1), s.MinWidth(0))
				})
			})
		}, func() {
			ui.Column().Style(s.Gap(14)).Children(func() {
				ui.Column().Style(fieldStack).Children(func() {
					ui.Text("Username").Style(fieldLabel)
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
					ui.Column().Style(fieldStack).Children(func() {
						ui.Text("Password").Style(fieldLabel)
						pw := ui.NewSignal("")
						show := ui.NewSignal(false)
						ui.Watch(func() string { return pw.Get() }, func(v string, _ string) { a.SetupSetPassword(v) })
						ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
							el := ui.TextInputBase(pw)
							el.Element.Style(inputSt, s.Grow(1), s.Width(0))
							el.Password(func() bool { return !show.Get() })
							el.Label("Password")
							el.OnSubmit(submitOnEnter)
							ui.ButtonBase().Label(func() string {
								if show.Get() {
									return "Hide password"
								}
								return "Show password"
							}).Style(eyeBtn).OnClick(func() { show.Set(!show.Peek()) }).Children(func() {
								ui.Show(func() bool { return show.Get() }, func() {
									ui.Icon(assets.Icon("eye-off")).Style(s.Width(18), s.Height(18))
								}, func() {
									ui.Icon(assets.Icon("eye")).Style(s.Width(18), s.Height(18))
								})
							})
						})
					})
				})
				ui.Show(func() bool {
					st := a.Setup.Get()
					if st.Saving {
						return false
					}
					if strings.TrimSpace(st.Username) == "" {
						return true
					}
					return st.AccountType == "ely.by" && st.Password == ""
				}, func() {
					ui.Text(func() string {
						st := a.Setup.Get()
						if strings.TrimSpace(st.Username) == "" {
							return "Choose a username to continue."
						}
						return "Enter your Ely.by password to continue."
					}).Style(mutedSt)
				})
			})
		})
		ui.Show(func() bool { return a.Setup.Get().Error != "" }, func() {
			errorBanner(func() string { return a.Setup.Get().Error })
		})
		ui.Row().Style(rowBtns).Children(func() {
			ui.ButtonBase().Label("Back").Style(ghost).OnClick(func() { a.SetupBack() }).Children(func() {
				ui.Text("Back")
			})
			ui.ButtonBase().Label("Create account").Style(primary, s.Grow(1)).Disabled(func() bool {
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
						return "Working…"
					}
					return "Create account"
				})
			})
		})
	})
}

func readyStep(a *appmodel.App) {
	ui.Column().Style(s.Gap(18), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
		ui.Box().Style(s.Width(84), s.Height(84), s.Radius(999), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.Accent.Alpha(0.14))).Children(func() {
			ui.Icon(assets.Icon("circle-check")).Style(s.Width(44), s.Height(44), s.TextColor(s.Palette.Accent))
		})
		ui.Column().Style(centered).Children(func() {
			ui.Text("Ready").Style(heading)
			ui.Text("Opening the instance library.").Style(sub)
		})
		ui.ButtonBase().Label("Continue").Style(primary, s.Width(240)).OnClick(func() { a.SetupComplete() }).Children(func() {
			ui.Text("Continue")
		})
	})
}

func errorBanner(msg func() string) {
	ui.Box().Style(errBox).Children(func() {
		ui.Icon(assets.Icon("alert-triangle")).Style(s.Width(18), s.Height(18), s.TextColor(s.Palette.Danger))
		ui.Text(msg).Style(errSt, s.Grow(1), s.MinWidth(0))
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
