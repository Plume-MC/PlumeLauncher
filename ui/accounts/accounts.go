// Package accounts is the Accounts dialog (Fase 8): active identity,
// switch identity, and the three add-account paths.
package accounts

import (
	"strings"

	"plumelauncher/assets"
	"plumelauncher/internal/services"
	"plumelauncher/ui/appmodel"
	"plumelauncher/ui/primitives"
	"plumelauncher/ui/theme"

	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	modalBackdrop  = s.Of(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center))
	panel          = s.Of(s.Width(1040), s.MaxWidth(s.Percent(94)), s.MaxHeight(s.Percent(90)), s.Radius(18), s.Overflow(s.Clip), s.Background(theme.Card), s.Shadow(s.BoxShadow{Y: 16, Blur: 40, Color: s.RGBA(0, 0, 0, 0.45)}))
	header         = s.Of(s.Width(s.Fill), s.Padding(18, 28), s.Align(s.Center), s.Justify(s.SpaceBetween))
	bodyRow        = s.Of(s.Width(s.Fill), s.Grow(1), s.Height(0))
	passportCol    = s.Of(s.Width(296), s.Height(s.Fill), s.Padding(24), s.Background(theme.Sidebar), s.Justify(s.Center))
	passportAnim   = s.Of(s.Width(s.Fill), s.Align(s.Center), s.Gap(14), primitives.PanelAnimate, s.Enter(s.Opacity(0), s.Y(8)), s.Exit(s.Opacity(0)))
	passportPlaque = s.Of(s.Width(108), s.Height(108), s.Radius(26), s.Background(theme.Strip), s.Align(s.Center), s.Justify(s.Center))
	passportName   = s.Of(s.FontSize(24), s.FontWeight(s.Bold), s.TextAlign(s.Center))
	passportMeta   = s.Of(s.FontSize(14), s.TextColor(s.Palette.TextMuted), s.TextAlign(s.Center))
	rightCol       = s.Of(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Padding(24, 28), s.Gap(14))
	paneAnim       = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Gap(14), primitives.PanelAnimate, s.Enter(s.Opacity(0), s.X(10)), s.Exit(s.Opacity(0), s.X(-8)))
	rosterList     = s.Of(s.Width(s.Fill), s.Gap(10))
	sectionTtl     = s.Of(s.FontSize(18), s.FontWeight(s.Bold))
	rowCard        = s.Of(s.Width(s.Fill), s.Padding(12, 14), s.Gap(12), s.Align(s.Center), s.Radius(14), s.Background(theme.MetaStrip), primitives.LuxeAnimate,
		s.Hover(s.Background(s.Palette.SurfaceHover), s.Y(-1)), s.Pressed(s.Y(0), s.Scale(0.995)))
	rowActive = s.Of(s.Background(theme.Strip))
	markerOn  = s.Of(s.Width(4), s.Height(36), s.Radius(2), s.Background(s.Palette.Accent))
	nameSt    = s.Of(s.FontSize(15), s.FontWeight(s.Semibold))
	metaSt    = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	activeSt  = s.Of(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent))
	addTile   = s.Of(s.Width(s.Fill), s.Height(56), s.Radius(14), s.Align(s.Center), s.Justify(s.Center), s.Gap(10), s.Background(theme.Strip), primitives.LuxeAnimate,
		s.Hover(s.Background(s.Palette.SurfaceHover), s.Y(-1)), s.Pressed(s.Y(0), s.Scale(0.99)))
	skinBtn = s.Of(s.Width(s.Fill), s.Height(44), s.Padding(10, 16), s.Radius(12), s.Align(s.Center), s.Justify(s.Center), s.FontSize(14), s.FontWeight(s.Semibold), s.Background(theme.Strip), primitives.LuxeAnimate,
		s.Hover(s.Background(s.Palette.SurfaceHover), s.Y(-1)), s.Pressed(s.Y(0), s.Scale(0.98)))
	segRow = s.Of(s.Gap(4), s.Padding(4), s.Radius(12), s.Background(theme.MetaStrip))
	segBtn = s.Of(s.Height(38), s.Padding(8, 16), s.Radius(9), s.Align(s.Center), s.Justify(s.Center), s.FontSize(14), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted), primitives.LuxeAnimate,
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)), s.Pressed(s.Scale(0.97)))
	segBtnOn   = s.Of(s.Background(theme.Strip), s.TextColor(s.Palette.Text), s.FontWeight(s.Semibold))
	segOff     = s.Of(s.TextColor(s.Palette.TextMuted))
	inputSt    = s.Of(s.Width(s.Fill), s.Height(48), s.Padding(10, 14), s.Radius(12), s.FontSize(15), s.Background(theme.MetaStrip))
	fieldStack = s.Of(s.Gap(8))
	fieldLabel = s.Of(s.FontSize(14), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
	noteSt     = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	errSt      = s.Of(s.FontSize(13), s.TextColor(s.Palette.Danger))
	ghostBtn   = s.Of(s.Height(42), s.Padding(10, 18), s.Radius(11), s.Gap(8), s.Align(s.Center), s.Justify(s.Center), s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted), primitives.LuxeAnimate,
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text), s.Y(-1)), s.Pressed(s.Y(0), s.Scale(0.97)))
	primaryBtn = s.Of(s.Height(44), s.Padding(10, 22), s.Radius(11), s.Gap(8), s.Align(s.Center), s.Justify(s.Center), s.FontSize(14), s.FontWeight(s.Bold), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), primitives.LuxeAnimate,
		s.Hover(s.Background(s.Palette.AccentHover), s.Y(-1), s.Scale(1.02), s.Shadow(s.BoxShadow{Y: 6, Blur: 16, Color: s.Palette.Accent.Alpha(0.30)})), s.Pressed(s.Y(0), s.Scale(0.97)))
	smallBtn = s.Of(s.Height(40), s.Padding(8, 16), s.Radius(10), s.Gap(8), s.Align(s.Center), s.Justify(s.Center), s.FontSize(14), s.FontWeight(s.Semibold), s.Background(theme.Strip), primitives.LuxeAnimate,
		s.Hover(s.Background(s.Palette.SurfaceHover), s.Y(-1)), s.Pressed(s.Y(0), s.Scale(0.97)))
	iconBtn    = s.Of(s.Width(40), s.Height(40), s.Radius(20), s.Align(s.Center), s.Justify(s.Center), primitives.LuxeAnimate, s.Hover(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Scale(0.94)))
	removeBtn  = s.Of(s.Width(40), s.Height(40), s.Radius(10), s.Align(s.Center), s.Justify(s.Center), primitives.LuxeAnimate, s.Hover(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Scale(0.94)))
	codeBox    = s.Of(s.Width(s.Fill), s.Padding(20), s.Radius(14), s.Background(theme.MetaStrip))
	waitCard   = s.Of(s.Width(s.Fill), s.Padding(20), s.Radius(14), s.Background(theme.MetaStrip))
	eyeBtn     = s.Of(s.Width(48), s.Height(48), s.Radius(12), s.Align(s.Center), s.Justify(s.Center), s.Background(theme.MetaStrip), primitives.LuxeAnimate, s.Hover(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Scale(0.96)))
	codeStyle  = s.Of(s.Font(theme.FontMono), s.FontSize(34), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
	uriStyle   = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	emptyBox   = s.Of(s.Width(s.Fill), s.Padding(34, 24), s.Radius(14), s.Background(theme.MetaStrip), s.Align(s.Center), s.Justify(s.Center))
	countBadge = s.Of(s.Padding(3, 9), s.Radius(11), s.FontSize(12), s.FontWeight(s.Semibold), s.Background(theme.Strip), s.TextColor(s.Palette.TextMuted))
)

// Avatar returns the skin-head bitmap for an account, or the initial-letter
// tile. It rebuilds when the bitmap arrives in the store after mount.
func Avatar(a *appmodel.App, acc services.Account, size float32) ui.Element {
	return ui.Box().Style(s.Width(size), s.Height(size)).Children(func() {
		ui.DynamicOn(func() bool {
			return a.Store.Get().Icons[acc.UUID] != nil
		}, func(has bool) {
			if has {
				if bmp := a.SkinBitmap(acc.UUID); bmp != nil {
					ui.Box().Style(s.Width(size), s.Height(size), s.Radius(6)).Draw(func(p *ui.Painter, r ui.Rect) {
						w, _ := bmp.Size()
						if w <= 0 {
							return
						}
						face := float32(w) / 8
						if face <= 0 {
							return
						}
						p.ImageRegion(bmp, ui.Rect{X: face, Y: face, W: face, H: face}, r)
					})
					return
				}
			}
			initial := strings.ToUpper(firstRune(acc.DisplayName))
			if initial == "" {
				initial = strings.ToUpper(firstRune(acc.Username))
			}
			if initial == "" {
				initial = "?"
			}
			bg := s.Palette.SurfaceHover
			if acc.Selected {
				bg = s.Palette.Accent
			}
			fg := s.Palette.Text
			if acc.Selected {
				fg = s.Palette.AccentText
			}
			ui.Box().Style(s.Width(size), s.Height(size), s.Radius(6), s.Background(bg), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Text(initial).Style(s.Of(s.FontSize(size*0.45), s.FontWeight(s.Bold), s.TextColor(fg)))
			})
		})
	})
}

func firstRune(s string) string {
	for _, r := range s {
		return string(r)
	}
	return ""
}

func providerLabel(t string) string {
	switch t {
	case "microsoft":
		return "Microsoft"
	case "ely.by":
		return "Ely.by"
	}
	return "Offline"
}

func providerLine(acc services.Account) string {
	switch acc.Type {
	case "microsoft":
		return "Microsoft, sign-in window"
	case "ely.by":
		if acc.OAuth {
			return "Ely.by, browser sign-in"
		}
		return "Ely.by, password sign-in"
	}
	return "Offline, no sign-in"
}

func displayName(acc services.Account) string {
	if acc.DisplayName != "" {
		return acc.DisplayName
	}
	return acc.Username
}

// Dialog is the Accounts modal.
func Dialog(a *appmodel.App) {
	ui.DialogBase(a.AccountsOpen, func(backdrop, panelEl ui.Element) {
		backdrop.Style(modalBackdrop).Material(glass.Blur{Radius: 14})
		panelEl.Style(panel, s.Height(func() float32 { return accountPanelHeight(a) }), primitives.PanelEnter, primitives.PanelExit, ui.Animate(&ui.Transition{Animation: primitives.AnimPanel, Height: true, Pose: true, Opacity: true}))
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Row().Style(header).Children(func() {
				ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
					ui.Text("Accounts").Style(s.FontSize(22), s.FontWeight(s.Bold))
					ui.Textf("%d", a.AccountsCount()).Style(countBadge)
				})
				ui.ButtonBase().Label("Close accounts").Style(iconBtn).OnClick(func() { a.CloseAccounts() }).Children(func() {
					ui.Icon(assets.Icon("x")).Style(s.Width(18), s.Height(18))
				})
			})
			ui.Row().Style(bodyRow).Children(func() {
				ui.Show(func() bool { return activeAccountKey(a) != "" }, func() {
					ui.Column().Style(passportCol).Children(func() { passportBody(a) })
				})
				ui.Column().Style(rightCol).Children(func() {
					ui.DynamicOn(func() string {
						if a.AccountsState.Get().Adding {
							return "add"
						}
						return "roster"
					}, func(mode string) {
						if mode == "add" {
							addPane(a)
							return
						}
						rosterPane(a)
					})
					ui.Show(func() bool { return a.AccountsState.Get().Error != "" }, func() {
						ui.Text(func() string { return a.AccountsState.Get().Error }).Style(errSt)
					})
				})
			})
		})
	})
	RemoveDialog(a)
}

func browserLoginWaiting(st appmodel.AccountState) bool {
	return st.Busy && st.DeviceSource == "" && st.Type == "microsoft" && st.MsMethod == "browser"
}

func accountPanelHeight(a *appmodel.App) float32 {
	st := a.AccountsState.Get()
	if st.Adding {
		switch {
		case st.DeviceSource != "":
			return 480
		case browserLoginWaiting(st):
			return 450
		case st.Type == "ely.by" && st.ElyMethod == "password":
			return 540
		default:
			return 410
		}
	}
	h := 240 + 78*len(a.Store.Get().Accounts)
	if st.Error != "" {
		h += 30
	}
	if h < 410 {
		h = 410
	}
	if h > 610 {
		h = 610
	}
	return float32(h)
}

func activeAccountKey(a *appmodel.App) string {
	for _, acc := range a.Store.Get().Accounts {
		if acc.Selected {
			key := acc.UUID + "|" + acc.Username + "|" + acc.DisplayName + "|" + acc.Type
			if acc.OAuth {
				key += "|oauth"
			}
			return key
		}
	}
	return ""
}

func accountListKey(a *appmodel.App) string {
	sig := ""
	for _, acc := range a.Store.Get().Accounts {
		sel, oauth := "0", "0"
		if acc.Selected {
			sel = "1"
		}
		if acc.OAuth {
			oauth = "1"
		}
		sig += acc.UUID + "|" + acc.Username + "|" + acc.DisplayName + "|" + acc.Type + "|" + oauth + "|" + sel + ";"
	}
	return sig
}

func passportBody(a *appmodel.App) {
	ui.DynamicOn(func() string { return activeAccountKey(a) }, func(key string) {
		if key == "" {
			return
		}
		var acc services.Account
		for _, x := range a.Store.Peek().Accounts {
			if x.Selected {
				acc = x
				break
			}
		}
		ui.Column().Style(passportAnim).Children(func() {
			ui.Box().Style(passportPlaque).Children(func() {
				Avatar(a, acc, 72)
			})
			ui.Column().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
				ui.Text(displayName(acc)).Style(passportName, s.MaxLines(2))
				ui.Text(providerLine(acc)).Style(passportMeta)
			})
			ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
				ui.Icon(assets.Icon("check")).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.Accent))
				ui.Text("Active").Style(activeSt)
			})
			if acc.Type == "microsoft" {
				ui.ButtonBase().Label("Skin & Cape").Style(skinBtn).OnClick(func() {
					name := acc.Username
					if acc.DisplayName != "" {
						name = acc.DisplayName
					}
					a.CloseAccounts()
					a.OpenSkinCape(acc.UUID, name)
				}).Children(func() {
					ui.Text("Skin & Cape")
				})
			}
		})
	})
}

func rosterPane(a *appmodel.App) {
	ui.Column().Style(paneAnim).Children(func() {
		ui.Text("Switch identity").Style(sectionTtl)
		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.Height(0)).Children(func() {
			ui.DynamicOn(func() string { return accountListKey(a) }, func(sig string) {
				list := a.Store.Peek().Accounts
				if len(list) == 0 {
					ui.Box().Style(emptyBox).Children(func() {
						ui.Text("No identities yet. Add one below to start playing.").Style(s.FontSize(14), s.TextColor(s.Palette.TextMuted))
					})
					return
				}
				ui.Column().Style(rosterList).Children(func() {
					for _, acc := range list {
						accountRow(a, acc)
					}
				})
			})
		})
		ui.ButtonBase().Label("Add account").Style(addTile).OnClick(func() { a.OpenAddBand() }).Children(func() {
			ui.Icon(assets.Icon("plus")).Style(s.Width(18), s.Height(18), s.TextColor(s.Palette.TextMuted))
			ui.Text("Add account").Style(s.FontSize(14), s.FontWeight(s.Semibold))
		})
	})
}

func accountRow(a *appmodel.App, acc services.Account) {
	st := rowCard
	if acc.Selected {
		st = s.Of(rowCard, rowActive)
	}
	ui.Row().Style(st).Children(func() {
		if acc.Selected {
			ui.Box().Style(markerOn)
		}
		Avatar(a, acc, 44)
		ui.Column().Style(s.Gap(3), s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(displayName(acc)).Style(nameSt, s.MaxLines(1))
			ui.Text(providerLine(acc)).Style(metaSt, s.MaxLines(1))
		})
		ui.Show(func() bool { return acc.Selected }, func() {
			ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
				ui.Icon(assets.Icon("check")).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.Accent))
				ui.Text("Active").Style(activeSt)
			})
		}, func() {
			ui.ButtonBase().Label("Use " + displayName(acc)).Style(smallBtn).Disabled(func() bool {
				return a.AccountsState.Get().Busy
			}).OnClick(func() { a.SelectAccountByUUID(acc.UUID) }).Children(func() {
				ui.Text("Use")
			})
		})
		ui.ButtonBase().Label("Remove " + displayName(acc)).Style(removeBtn).Disabled(func() bool {
			return a.AccountsState.Get().Busy || len(a.AccountListPeek()) <= 1
		}).OnClick(func() { a.RequestRemove(acc) }).Children(func() {
			ui.Icon(assets.Icon("trash")).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
		})
	})
}

func addPane(a *appmodel.App) {
	ui.Column().Style(paneAnim).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12)).Children(func() {
			ui.Text("Add account").Style(sectionTtl)
			ui.ButtonBase().Label("Hide add account").Style(iconBtn).OnClick(func() { a.HideAddBand() }).Children(func() {
				ui.Icon(assets.Icon("x")).Style(s.Width(18), s.Height(18))
			})
		})
		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.Height(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
				ui.Show(func() bool { return a.AccountsState.Get().DeviceSource != "" }, func() {
					devicePanel(a)
				}, func() {
					ui.Show(func() bool { return browserLoginWaiting(a.AccountsState.Get()) }, func() {
						browserWaitPanel(a)
					}, func() {
						addProviderForm(a)
					})
				})
			})
		})
	})
}

func addProviderForm(a *appmodel.App) {
	ui.DynamicOn(func() string {
		st := a.AccountsState.Get()
		return st.Type + "/" + st.ElyMethod + "/" + st.MsMethod
	}, func(key string) {
		st := a.AccountsState.Peek()
		ui.Column().Style(s.Width(s.Fill), s.Gap(16)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center), s.Wrap(true)).Children(func() {
				providerGroup(a, st.Type)
				switch st.Type {
				case "ely.by":
					ui.Row().Style(segRow).Children(func() {
						segButton("Browser", st.ElyMethod == "browser", func() { a.SetElyMethod("browser") })
						segButton("Password", st.ElyMethod == "password", func() { a.SetElyMethod("password") })
					})
				case "microsoft":
					ui.Row().Style(segRow).Children(func() {
						segButton("Browser", st.MsMethod == "browser", func() { a.SetMsMethod("browser") })
						segButton("Device code", st.MsMethod == "device", func() { a.SetMsMethod("device") })
					})
				}
			})
			providerFormBody(a, st)
		})
	})
}

func providerGroup(a *appmodel.App, active string) {
	ui.Row().Style(segRow).Children(func() {
		for _, prov := range []struct{ id, label string }{
			{"offline", "Offline"},
			{"ely.by", "Ely.by"},
			{"microsoft", "Microsoft"},
		} {
			id := prov.id
			segButton(prov.label, active == id, func() { a.SetAccountType(id) })
		}
	})
}

func segButton(label string, active bool, fn func()) {
	st := s.Of(segBtn, segOff)
	if active {
		st = s.Of(segBtn, segBtnOn)
	}
	ui.ButtonBase().Label(label).Style(st).OnClick(fn).Children(func() {
		ui.Text(label)
	})
}

func providerFormBody(a *appmodel.App, st appmodel.AccountState) {
	switch st.Type {
	case "microsoft":
		ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
			if st.MsMethod == "device" {
				note("Shows a code to enter on the Microsoft website. Useful when no browser is available.")
			} else {
				note("Opens your browser for the Microsoft sign-in. Tokens stay safely on this device.")
			}
			submitRow(a, st)
		})
	case "ely.by":
		if st.ElyMethod == "browser" {
			ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
				note("Opens the Ely.by page in your browser. Your password never enters the launcher, and the code expires after 10 minutes.")
				submitRow(a, st)
			})
		} else {
			ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
				field(a, "Email or username", st.Username, false, func(v string) { a.SetAccountUsername(v) })
				field(a, "Password", "", true, func(v string) { a.SetAccountPassword(v) })
				note("Session is stored safely on this device. Password sign-in skips 2FA, use Browser for that.")
				submitRow(a, st)
			})
		}
	default: // offline
		ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
			field(a, "Username", st.Username, false, func(v string) { a.SetAccountUsername(v) })
			note("Username only. The profile never leaves this device.")
			submitRow(a, st)
		})
	}
}

func submitRow(a *appmodel.App, st appmodel.AccountState) {
	ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(10)).Children(func() {
		ui.ButtonBase().Label(st.SubmitLabel()).Style(primaryBtn).Disabled(func() bool {
			return a.AccountsState.Get().SubmitDisabled()
		}).OnClick(func() { a.SubmitAccount() }).Children(func() {
			ui.Text(func() string { return a.AccountsState.Get().SubmitLabel() })
		})
	})
}

func field(a *appmodel.App, label, initial string, password bool, set func(string)) {
	ui.Column().Style(fieldStack).Children(func() {
		ui.Text(label).Style(fieldLabel)
		sig := ui.NewSignal(initial)
		primed := false
		ui.Watch(func() string { return sig.Get() }, func(v string, _ string) {
			if primed {
				set(v)
			}
		})
		ui.Watch(func() string { return sig.Get() }, func(v string, _ string) { primed = true })
		if password {
			show := ui.NewSignal(false)
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
				el := ui.TextInputBase(sig)
				el.Element.Style(inputSt, s.Grow(1), s.Width(0))
				el.Label(label)
				el.OnSubmit(func() { a.SubmitAccount() })
				el.Password(func() bool { return !show.Get() })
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
			return
		}
		el := ui.TextInputBase(sig)
		el.Element.Style(inputSt)
		el.Label(label)
		el.OnSubmit(func() { a.SubmitAccount() })
		el.Placeholder("Player")
	})
}

func browserWaitPanel(a *appmodel.App) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
		ui.Box().Style(waitCard).Children(func() {
			ui.Text("Browser opened. Waiting for approval on Microsoft.").Style(s.FontSize(18), s.FontWeight(s.Semibold))
		})
		ui.ProgressBar(-1.0).Label("Microsoft browser sign-in").Style(s.Height(8), s.Radius(4))
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.Start), s.Gap(10)).Children(func() {
			ui.ButtonBase().Label("Cancel").Style(ghostBtn).OnClick(func() { a.CancelWaiting() }).Children(func() {
				ui.Text("Cancel")
			})
		})
	})
}

func devicePanel(a *appmodel.App) {
	srcLabel := func() string {
		if a.AccountsState.Get().DeviceSource == "microsoft" {
			return "Microsoft"
		}
		return "Ely.by"
	}
	ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
		ui.Box().Style(codeBox).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.Justify(s.SpaceBetween), s.Gap(12)).Children(func() {
				ui.Column().Style(s.Gap(6), s.Grow(1), s.MinWidth(0)).Children(func() {
					ui.Text(func() string { return "Enter this code on " + srcLabel() }).Style(metaSt)
					ui.Text(func() string { return a.AccountsState.Get().UserCode }).Style(codeStyle)
					ui.Text(func() string { return a.AccountsState.Get().URI }).Style(uriStyle)
				})
				ui.ButtonBase().Label("Copy code").Style(iconBtn).OnClick(func() {
					if c := ui.Current(); c != nil {
						c.WriteClipboard(a.AccountsState.Peek().UserCode)
					}
					a.CopyUserCode()
				}).Children(func() {
					ui.Show(func() bool { return a.AccountsState.Get().Copied }, func() {
						ui.Icon(assets.Icon("check")).Style(s.Width(18), s.Height(18), s.TextColor(s.Palette.Accent))
					}, func() {
						ui.Icon(assets.Icon("copy")).Style(s.Width(18), s.Height(18))
					})
				})
			})
		})
		ui.ProgressBar(func() float64 {
			s := a.AccountsState.Get()
			if s.TotalSeconds <= 0 {
				return 0
			}
			return float64(s.Remaining) / float64(s.TotalSeconds)
		}).Label("Code time remaining").Style(s.Height(8), s.Radius(4))
		ui.Text(func() string {
			s := a.AccountsState.Get()
			return "Code expires in " + formatSeconds(s.Remaining)
		}).Style(s.Of(s.FontSize(14), s.FontWeight(s.Medium)))
		ui.Text(func() string {
			s := a.AccountsState.Get()
			if s.DeviceSource == "microsoft" {
				if s.BrowserOK {
					return "Browser opened. Waiting for approval on Microsoft."
				}
				return "Open the page manually. Waiting for approval on Microsoft."
			}
			if s.BrowserOK {
				return "Browser opened. Waiting for approval on Ely.by."
			}
			return "Open the page manually. Waiting for approval on Ely.by."
		}).Style(s.FontSize(14), s.TextColor(s.Palette.TextMuted))
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(10), s.Wrap(true)).Children(func() {
			ui.ButtonBase().Label("Cancel").Style(ghostBtn).OnClick(func() { a.CancelWaiting() }).Children(func() {
				ui.Text("Cancel")
			})
			ui.Row().Style(s.Gap(10), s.Align(s.Center), s.Wrap(true)).Children(func() {
				ui.ButtonBase().Label("Open page again").Style(primaryBtn).OnClick(func() { a.OpenDevicePage() }).Children(func() {
					ui.Text("Open page again")
				})
				ui.Show(func() bool { return a.AccountsState.Get().DeviceSource == "ely.by" }, func() {
					ui.ButtonBase().Label("Use password instead").Style(ghostBtn).OnClick(func() { a.UsePasswordInstead() }).Children(func() {
						ui.Text("Use password instead")
					})
				})
			})
		})
	})
}

func note(msg string) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Start)).Children(func() {
		ui.Icon(assets.Icon("lock")).Style(s.Width(15), s.Height(15), s.TextColor(s.Palette.TextMuted))
		ui.Text(msg).Style(noteSt, s.Grow(1), s.MinWidth(0))
	})
}

func formatSeconds(total int) string {
	if total < 0 {
		total = 0
	}
	return itoa(total/60) + ":" + pad2(total%60)
}

func pad2(n int) string {
	if n < 10 {
		return "0" + itoa(n)
	}
	return itoa(n)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [12]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

// RemoveDialog is the remove-account confirmation.
func RemoveDialog(a *appmodel.App) {
	ui.AlertDialog(a.RemoveOpen, "Remove account?",
		func() string {
			st := a.AccountsState.Get()
			if st.PendingRemove == nil {
				return ""
			}
			msg := "This removes " + displayName(*st.PendingRemove) + " from this device"
			if st.PendingRemove.Type == "microsoft" || st.PendingRemove.Type == "ely.by" {
				msg += " and signs it out"
			}
			return msg + "."
		},
		ui.AlertButton{Label: "Cancel", OnClick: func() { a.CancelRemove() }},
		ui.AlertButton{Label: "Remove", Destructive: true, OnClick: func() { a.ConfirmRemove() }},
	)
}
