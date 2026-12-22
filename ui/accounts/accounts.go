// Package accounts is the Accounts dialog (Fase 8): active identity,
// switch identity, and the three add-account paths.
package accounts

import (
	"strings"
	"time"

	"plumelauncher/assets"
	"plumelauncher/internal/services"
	"plumelauncher/ui/appmodel"
	"plumelauncher/ui/primitives"
	"plumelauncher/ui/theme"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	panel      = s.Of(s.Width(860), s.MaxWidth(860), s.Height(s.Percent(90)), s.MaxHeight(720), s.Radius(12), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Shadow(s.BoxShadow{Y: 8, Blur: 28, Color: s.RGBA(0, 0, 0, 0.40)}))
	header     = s.Of(s.Width(s.Fill), s.Padding(12, 24), s.Align(s.Center), s.Justify(s.SpaceBetween), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))
	body       = s.Of(s.Width(s.Fill), s.Grow(1), s.Height(0), s.Padding(16, 24), s.Gap(14))
	activeCard = s.Of(s.Width(s.Fill), s.Padding(12, 16), s.Gap(12), s.Align(s.Center), s.Radius(8), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	rowCard    = s.Of(s.Width(0), s.Grow(1), s.Padding(10), s.Gap(10), s.Align(s.Center), s.Radius(8), s.Background(theme.Card), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	rowActive  = s.Of(s.BorderColor(s.Palette.Accent))
	addTile    = s.Of(s.Width(s.Fill), s.Height(56), s.Radius(8), s.Align(s.Center), s.Justify(s.Center), s.Gap(8), s.BorderWidth(1), s.BorderStyle(s.Dashed), s.BorderColor(s.Palette.Border), s.Hover(s.Background(s.Palette.SurfaceHover)))
	sepDot     = s.Of(s.Width(3), s.Height(3), s.Radius(2), s.Background(s.Palette.TextMuted))
	nameSt     = s.Of(s.FontSize(13), s.FontWeight(s.Medium))
	metaSt     = s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
	activeSt   = s.Of(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.Accent))
	sectionTtl = s.Of(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
	bandBox    = s.Of(s.Width(s.Fill), s.Padding(14, 16), s.Gap(12), s.Radius(8), s.Background(theme.Card), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	groupBox   = s.Of(s.Gap(4), s.Padding(4), s.Radius(8), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	segBtn     = s.Of(s.Padding(5, 12), s.Radius(6), s.Align(s.Center), s.Justify(s.Center), s.FontSize(12), s.FontWeight(s.Medium), s.Hover(s.Background(s.Palette.SurfaceHover)))
	segOn      = s.Of(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text))
	segOff     = s.Of(s.TextColor(s.Palette.TextMuted))
	inputSt    = s.Of(s.Width(s.Fill), s.Height(38), s.Padding(8, 10), s.Radius(8), s.FontSize(13), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	fieldLabel = s.Of(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
	noteSt     = s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
	errSt      = s.Of(s.FontSize(12), s.TextColor(s.Palette.Danger))
	ghostBtn   = s.Of(s.Padding(5, 12), s.Radius(8), s.FontSize(12), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Hover(s.Background(s.Palette.SurfaceHover)))
	primaryBtn = s.Of(s.Padding(5, 14), s.Radius(8), s.FontSize(12), s.FontWeight(s.Bold), s.Background(s.Palette.Text), s.TextColor(s.Palette.Background))
	smallBtn   = s.Of(s.Padding(4, 10), s.Radius(6), s.FontSize(11), s.FontWeight(s.Medium), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Hover(s.Background(s.Palette.SurfaceHover)))
	iconBtn    = s.Of(s.Width(28), s.Height(28), s.Radius(6), s.Align(s.Center), s.Justify(s.Center), s.Hover(s.Background(s.Palette.SurfaceHover)))
	removeBtn  = s.Of(s.Width(28), s.Height(28), s.Radius(6), s.Align(s.Center), s.Justify(s.Center), s.Hover(s.Background(s.Palette.SurfaceHover)))
	codeStyle  = s.Of(s.FontSize(26), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
	uriStyle   = s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
	codeBox    = s.Of(s.Width(s.Fill), s.Padding(14), s.Radius(8), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	countBadge = s.Of(s.Padding(1, 6), s.Radius(4), s.FontSize(10), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.TextColor(s.Palette.TextMuted))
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
	primitives.Modal(a.AccountsOpen, panel, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Row().Style(header).Children(func() {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Text("Accounts").Style(s.FontSize(15), s.FontWeight(s.Bold))
					ui.Textf("%d", a.AccountsCount()).Style(countBadge)
				})
				ui.ButtonBase().Label("Close accounts").Style(iconBtn).OnClick(func() { a.CloseAccounts() }).Children(func() {
					ui.Icon(assets.Icon("x")).Style(s.Width(14), s.Height(14))
				})
			})
			ui.ScrollView().Style(body).Children(func() {
				activeSection(a)
				skinCapeSection(a)
				switchSection(a)
				addBand(a)
				ui.Show(func() bool { return a.AccountsState.Get().Error != "" }, func() {
					ui.Text(func() string { return a.AccountsState.Get().Error }).Style(errSt)
				})
			})
		})
	})
	RemoveDialog(a)
}

func activeSection(a *appmodel.App) {
	ui.DynamicOn(func() string {
		for _, acc := range a.Store.Get().Accounts {
			if acc.Selected {
				return acc.UUID
			}
		}
		return ""
	}, func(uuid string) {
		if uuid == "" {
			return
		}
		var acc services.Account
		for _, x := range a.Store.Peek().Accounts {
			if x.UUID == uuid {
				acc = x
				break
			}
		}
		ui.Row().Style(activeCard).Children(func() {
			Avatar(a, acc, 44)
			ui.Column().Style(s.Gap(2), s.Grow(1), s.Width(0)).Children(func() {
				ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
					ui.Text(displayName(acc)).Style(s.Of(s.FontSize(15), s.FontWeight(s.Bold)))
					ui.Row().Style(s.Gap(2), s.Align(s.Center)).Children(func() {
						ui.Icon(assets.Icon("check")).Style(s.Width(12), s.Height(12), s.TextColor(s.Palette.Accent))
						ui.Text("Active").Style(activeSt)
					})
				})
				ui.Text(providerLine(acc)).Style(metaSt)
			})
		})
	})
}

func skinCapeSection(a *appmodel.App) {
	ui.Show(func() bool {
		for _, acc := range a.Store.Get().Accounts {
			if acc.Selected && acc.Type == "microsoft" {
				return true
			}
		}
		return false
	}, func() {
		ui.ButtonBase().Label("Skin & Cape").Style(s.Of(ghostBtn, s.Width(s.Fill))).OnClick(func() {
			acc := a.ActiveAccount()
			if acc == nil {
				return
			}
			name := acc.Username
			if acc.DisplayName != "" {
				name = acc.DisplayName
			}
			uuid := acc.UUID
			a.CloseAccounts()
			a.OpenSkinCape(uuid, name)
		}).Children(func() {
			ui.Text("Skin & Cape")
		})
	})
}

func switchSection(a *appmodel.App) {
	ui.Column().Style(s.Gap(8)).Children(func() {
		ui.Text("Switch identity").Style(sectionTtl)
		ui.DynamicOn(func() string {
			accs := a.Store.Get().Accounts
			sig := ""
			for _, acc := range accs {
				sel := "0"
				if acc.Selected {
					sel = "1"
				}
				sig += acc.UUID + "|" + acc.Username + "|" + acc.Type + "|" + sel + "|"
			}
			return sig
		}, func(sig string) {
			list := a.Store.Peek().Accounts
			if len(list) == 0 {
				ui.Box().Style(s.Width(s.Fill), s.Height(90), s.Radius(8), s.BorderWidth(1), s.BorderStyle(s.Dashed), s.BorderColor(s.Palette.Border), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Text("No identities yet. Add one below to start playing.").Style(smallMutedText())
				})
				return
			}
			for i := 0; i < len(list); i += 2 {
				first := list[i]
				var second *services.Account
				if i+1 < len(list) {
					second = &list[i+1]
				}
				ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Start)).Children(func() {
					accountRow(a, first)
					if second != nil {
						accountRow(a, *second)
					}
				})
			}
			ui.ButtonBase().Label("Add account").Style(addTile).OnClick(func() { a.OpenAddBand() }).Children(func() {
				ui.Icon(assets.Icon("plus")).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
				ui.Text("Add account").Style(smallMutedText())
			})
		})
	})
}

func smallMutedText() s.Attr { return s.FontSize(12) }

func accountRow(a *appmodel.App, acc services.Account) {
	st := rowCard
	if acc.Selected {
		st = s.Of(rowCard, rowActive)
	}
	ui.Row().Style(st).Children(func() {
		Avatar(a, acc, 36)
		ui.Column().Style(s.Gap(2), s.Grow(1), s.Width(0)).Children(func() {
			ui.Text(displayName(acc)).Style(nameSt)
			ui.Text(providerLine(acc)).Style(metaSt)
		})
		ui.Show(func() bool { return acc.Selected }, func() {
			ui.Row().Style(s.Gap(2), s.Align(s.Center)).Children(func() {
				ui.Icon(assets.Icon("check")).Style(s.Width(12), s.Height(12), s.TextColor(s.Palette.Accent))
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
			ui.Icon(assets.Icon("trash")).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted))
		})
	})
}

func addBand(a *appmodel.App) {
	ui.Show(func() bool { return a.AccountsState.Get().Adding }, func() {
		ui.Column().Style(bandBox).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
				ui.Text("Add account").Style(sectionTtl)
				ui.ButtonBase().Label("Hide add account").Style(iconBtn).OnClick(func() { a.HideAddBand() }).Children(func() {
					ui.Icon(assets.Icon("x")).Style(s.Width(12), s.Height(12))
				})
			})
			ui.Show(func() bool { return a.AccountsState.Get().DeviceSource == "" }, func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Wrap(true)).Children(func() {
					providerGroup(a)
					ui.Show(func() bool { return a.AccountsState.Get().Type == "ely.by" }, func() {
						ui.Row().Style(groupBox).Children(func() {
							segButton("Browser", a.AccountsState.Peek().ElyMethod == "browser", func() { a.SetElyMethod("browser") })
							segButton("Password", a.AccountsState.Peek().ElyMethod == "password", func() { a.SetElyMethod("password") })
						})
					})
				})
			})
			ui.Show(func() bool { return a.AccountsState.Get().DeviceSource != "" }, func() {
				devicePanel(a)
			}, func() {
				providerForm(a)
			})
		})
	})
}

func providerGroup(a *appmodel.App) {
	st := a.AccountsState.Peek()
	ui.Row().Style(groupBox).Children(func() {
		for _, prov := range []struct{ id, label string }{
			{"offline", "Offline"},
			{"ely.by", "Ely.by"},
			{"microsoft", "Microsoft"},
		} {
			id := prov.id
			segButton(prov.label, st.Type == id, func() { a.SetAccountType(id) })
		}
	})
}

func segButton(label string, active bool, fn func()) {
	st := segOff
	if active {
		st = s.Of(segBtn, segOn)
	} else {
		st = s.Of(segBtn, segOff)
	}
	ui.ButtonBase().Label(label).Style(st).OnClick(fn).Children(func() {
		ui.Text(label)
	})
}

func providerForm(a *appmodel.App) {
	ui.DynamicOn(func() string {
		s := a.AccountsState.Get()
		return s.Type + "/" + s.ElyMethod + "/" + s.MsMethod
	}, func(key string) {
		st := a.AccountsState.Peek()
		providerFormBody(a, st)
	})
}

func providerFormBody(a *appmodel.App, st appmodel.AccountState) {
	switch st.Type {
	case "microsoft":
		ui.Column().Style(s.Gap(8)).Children(func() {
			ui.Show(func() bool { return !st.Busy }, func() {
				ui.Row().Style(groupBox).Children(func() {
					segButton("Browser", st.MsMethod == "browser", func() { a.SetMsMethod("browser") })
					segButton("Device code", st.MsMethod == "device", func() { a.SetMsMethod("device") })
				})
			})
			if st.MsMethod == "device" {
				note("Shows a code to enter on the Microsoft website. Useful when no browser is available.")
			} else {
				note("Opens your browser for the Microsoft sign-in. Tokens stay safely on this device.")
			}
			submitRow(a, st)
		})
	case "ely.by":
		if st.ElyMethod == "browser" {
			ui.Column().Style(s.Gap(8)).Children(func() {
				note("Opens the Ely.by page in your browser. Your password never enters the launcher, and the code expires after 10 minutes.")
				submitRow(a, st)
			})
		} else {
			ui.Column().Style(s.Gap(8)).Children(func() {
				field(a, "Email or username", st.Username, false, func(v string) { a.SetAccountUsername(v) })
				field(a, "Password", "", true, func(v string) { a.SetAccountPassword(v) })
				note("Session is stored safely on this device. Password sign-in skips 2FA, use Browser for that.")
				submitRow(a, st)
			})
		}
	default: // offline
		ui.Column().Style(s.Gap(8)).Children(func() {
			field(a, "Username", st.Username, false, func(v string) { a.SetAccountUsername(v) })
			note("Username only. The profile never leaves this device.")
			submitRow(a, st)
		})
	}
}

func submitRow(a *appmodel.App, st appmodel.AccountState) {
	ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
		ui.Show(func() bool { return st.Busy }, func() {
			ui.ButtonBase().Label("Cancel").Style(ghostBtn).OnClick(func() { a.CancelWaiting() }).Children(func() {
				ui.Text("Cancel")
			})
		})
		ui.ButtonBase().Label(st.SubmitLabel()).Style(primaryBtn).Disabled(func() bool {
			return a.AccountsState.Get().SubmitDisabled()
		}).OnClick(func() { a.SubmitAccount() }).Children(func() {
			ui.Text(func() string { return a.AccountsState.Get().SubmitLabel() })
		})
	})
}

func field(a *appmodel.App, label, initial string, password bool, set func(string)) {
	ui.Column().Style(s.Gap(4)).Children(func() {
		ui.Text(label).Style(fieldLabel)
		sig := ui.NewSignal(initial)
		primed := false
		ui.Watch(func() string { return sig.Get() }, func(v string, _ string) {
			if primed {
				set(v)
			}
		})
		ui.Watch(func() string { return sig.Get() }, func(v string, _ string) { primed = true })
		el := ui.TextInputBase(sig)
		el.Element.Style(inputSt)
		el.Label(label)
		el.OnSubmit(func() { a.SubmitAccount() })
		if password {
			el.Password(true)
		} else {
			el.Placeholder("Player")
		}
	})
}

func devicePanel(a *appmodel.App) {
	srcLabel := func() string {
		if a.AccountsState.Get().DeviceSource == "microsoft" {
			return "Microsoft"
		}
		return "Ely.by"
	}
	ui.Column().Style(s.Gap(10)).Children(func() {
		ui.Box().Style(codeBox).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
				ui.Column().Style(s.Gap(4), s.Grow(1), s.Width(0)).Children(func() {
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
						ui.Icon(assets.Icon("check")).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.Accent))
					}, func() {
						ui.Icon(assets.Icon("copy")).Style(s.Width(14), s.Height(14))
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
		}).Label("Code time remaining").Style(s.Height(4))
		ui.Text(func() string {
			s := a.AccountsState.Get()
			return "Code expires in " + formatSeconds(s.Remaining)
		}).Style(metaSt)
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
		}).Style(metaSt)
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
			ui.ButtonBase().Label("Cancel").Style(ghostBtn).OnClick(func() { a.CancelWaiting() }).Children(func() {
				ui.Text("Cancel")
			})
			ui.Row().Style(s.Gap(8)).Children(func() {
				ui.ButtonBase().Label("Open page again").Style(ghostBtn).OnClick(func() { a.OpenDevicePage() }).Children(func() {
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
	ui.Row().Style(s.Gap(6), s.Align(s.Start)).Children(func() {
		ui.Icon(assets.Icon("lock")).Style(s.Width(12), s.Height(12), s.TextColor(s.Palette.TextMuted))
		ui.Text(msg).Style(noteSt)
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

var _ = time.Second
var _ = theme.Card
