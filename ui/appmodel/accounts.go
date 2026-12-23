package appmodel

import (
	"context"
	"encoding/base64"
	"strings"
	"time"

	"plumelauncher/internal/auth"
	"plumelauncher/internal/services"

	"github.com/egoist/mygo/ui"
)

// AccountState is the Accounts dialog state (Fase 8).
type AccountState struct {
	Open      bool
	List      []services.Account
	Skins     map[string]*ui.Bitmap
	Type      string // offline | ely.by | microsoft
	ElyMethod string // browser | password
	MsMethod  string // browser | device

	Username string
	Password string

	DeviceSource string // "" | ely.by | microsoft
	DeviceCode   string
	UserCode     string
	URI          string
	ExpiresAt    time.Time
	TotalSeconds int
	Remaining    int
	BrowserOK    bool
	Copied       bool

	Adding        bool
	PendingRemove *services.Account
	Busy          bool
	Error         string
	CopiedUntil   time.Time
}

func (a *App) ActiveAccount() *services.Account {
	for i := range a.AccountListPeek() {
		if a.AccountListPeek()[i].Selected {
			acc := a.AccountListPeek()[i]
			return &acc
		}
	}
	return nil
}

func (a *App) AccountListPeek() []services.Account {
	return a.Store.Peek().Accounts
}

func (s AccountState) SubmitLabel() string {
	if s.Busy {
		return "Working…"
	}
	switch s.Type {
	case "microsoft":
		if s.MsMethod == "device" {
			return "Continue with device code"
		}
		return "Continue with Microsoft"
	case "ely.by":
		if s.ElyMethod == "browser" {
			return "Continue with Ely.by"
		}
		return "Sign in"
	}
	return "Add offline profile"
}

func (s AccountState) SubmitDisabled() bool {
	if s.Busy {
		return true
	}
	if s.Type == "offline" && strings.TrimSpace(s.Username) == "" {
		return true
	}
	if s.Type == "ely.by" && s.ElyMethod == "password" && (strings.TrimSpace(s.Username) == "" || s.Password == "") {
		return true
	}
	return false
}

// InitAccounts creates the accounts dialog signal.
func (a *App) InitAccounts() {
	a.AccountsState = ui.NewSignalFunc(AccountState{
		Type: "offline", ElyMethod: "browser", MsMethod: "browser",
	}, func(x, y AccountState) bool {
		return x.Open == y.Open && x.Type == y.Type && x.ElyMethod == y.ElyMethod && x.MsMethod == y.MsMethod &&
			x.Username == y.Username && x.Password == y.Password && x.DeviceSource == y.DeviceSource &&
			x.DeviceCode == y.DeviceCode && x.UserCode == y.UserCode && x.URI == y.URI &&
			x.ExpiresAt.Equal(y.ExpiresAt) && x.TotalSeconds == y.TotalSeconds && x.Remaining == y.Remaining &&
			x.BrowserOK == y.BrowserOK && x.Copied == y.Copied && x.Adding == y.Adding && x.Busy == y.Busy &&
			x.Error == y.Error && len(x.List) == len(y.List) && samePendingRemove(x.PendingRemove, y.PendingRemove)
	})
	a.AccountsOpen = ui.NewSignal(false)
	a.RemoveOpen = ui.NewSignal(false)
	if a.Store.Peek().Icons == nil {
		a.Store.Update(func(m *Model) { m.Icons = map[string]*ui.Bitmap{} })
	}
}

// OpenAccounts loads accounts and skin heads, then opens the dialog.
func (a *App) OpenAccounts() {
	a.refreshAccounts()
	a.AccountsState.Update(func(s AccountState) AccountState {
		s.Open = true
		s.Adding = false
		s.Error = ""
		s.DeviceSource = ""
		s.DeviceCode = ""
		return s
	})
	a.AccountsOpen.Set(true)
	a.loadSkins()
}

// CloseAccounts closes the dialog and cancels any device flow.
func (a *App) CloseAccounts() {
	a.cancelDevice()
	a.cancelBrowserLogin()
	a.AccountsState.Update(func(s AccountState) AccountState {
		s.Open = false
		s.Adding = false
		s.Password = ""
		s.Busy = false
		s.Error = ""
		return s
	})
	a.AccountsOpen.Set(false)
	a.RemoveOpen.Set(false)
}

func (a *App) refreshAccounts() {
	if a.Accounts == nil {
		return
	}
	list, err := a.Accounts.ListAccounts()
	if err != nil {
		return
	}
	a.Store.Update(func(m *Model) { m.Accounts = list })
	a.AccountsState.Update(func(s AccountState) AccountState { s.List = list; return s })
}

func (a *App) loadSkins() {
	if a.Accounts == nil {
		return
	}
	list := a.Store.Peek().Accounts
	for _, acc := range list {
		uuid := acc.UUID
		go func() {
			dataURL, err := a.Accounts.GetAccountSkin(uuid)
			if err != nil || dataURL == "" {
				return
			}
			png, derr := decodeSkinDataURL(dataURL)
			if derr != nil || len(png) == 0 {
				return
			}
			bmp, derr := ui.DecodeBitmap(png)
			if derr == nil {
				bmp = bmp.Pixelated()
			}
			a.post(func() {
				if derr != nil {
					return
				}
				a.Store.Update(func(m *Model) {
					if m.Icons == nil {
						m.Icons = map[string]*ui.Bitmap{}
					}
					// Head: 8x8 face at (8,8) of a 64x64 skin, scaled up.
					m.Icons[uuid] = bmp
				})
			})
		}()
	}
}

func decodeSkinDataURL(s string) ([]byte, error) {
	const prefix = "data:image/png;base64,"
	if !strings.HasPrefix(s, prefix) {
		return nil, nil
	}
	return base64.StdEncoding.DecodeString(strings.TrimPrefix(s, prefix))
}

// SetAccountType / SetElyMethod / SetMsMethod switch the add-band form.
func (a *App) SetAccountType(v string) {
	a.AccountsState.Update(func(s AccountState) AccountState { s.Type = v; s.Error = ""; return s })
}
func (a *App) SetElyMethod(v string) {
	a.AccountsState.Update(func(s AccountState) AccountState { s.ElyMethod = v; s.Error = ""; return s })
}
func (a *App) SetMsMethod(v string) {
	a.AccountsState.Update(func(s AccountState) AccountState { s.MsMethod = v; s.Error = ""; return s })
}
func (a *App) SetAccountUsername(v string) {
	a.AccountsState.Update(func(s AccountState) AccountState { s.Username = v; return s })
}
func (a *App) SetAccountPassword(v string) {
	a.AccountsState.Update(func(s AccountState) AccountState { s.Password = v; return s })
}

// OpenAddBand shows the add-account form.
func (a *App) OpenAddBand() {
	a.AccountsState.Update(func(s AccountState) AccountState { s.Adding = true; return s })
}

// HideAddBand hides the form and cancels a device flow.
func (a *App) HideAddBand() {
	a.cancelDevice()
	a.cancelBrowserLogin()
	a.AccountsState.Update(func(s AccountState) AccountState {
		s.Adding = false
		s.Password = ""
		s.Busy = false
		s.Error = ""
		return s
	})
}

// SelectAccountByUUID switches the active account.
func (a *App) SelectAccountByUUID(uuid string) {
	if a.Accounts == nil || a.AccountsState.Peek().Busy {
		return
	}
	a.AccountsState.Update(func(s AccountState) AccountState { s.Busy = true; s.Error = ""; return s })
	go func() {
		err := a.Accounts.SelectAccount(uuid)
		a.post(func() {
			a.AccountsState.Update(func(s AccountState) AccountState { s.Busy = false; return s })
			if err != nil {
				a.AccountsState.Update(func(s AccountState) AccountState { s.Error = err.Error(); return s })
				return
			}
			a.refreshAccounts()
			a.loadSkins()
		})
	}()
}

// RequestRemove opens the remove confirmation.
func (a *App) RequestRemove(acc services.Account) {
	a.AccountsState.Update(func(s AccountState) AccountState {
		cp := acc
		s.PendingRemove = &cp
		return s
	})
	a.RemoveOpen.Set(true)
}

// CancelRemove closes the remove confirmation.
func (a *App) CancelRemove() {
	a.AccountsState.Update(func(s AccountState) AccountState { s.PendingRemove = nil; return s })
	a.RemoveOpen.Set(false)
}

// ConfirmRemove deletes the pending account. Last account cannot be removed.
func (a *App) ConfirmRemove() {
	st := a.AccountsState.Peek()
	if st.PendingRemove == nil || a.Accounts == nil {
		return
	}
	uuid := st.PendingRemove.UUID
	a.AccountsState.Update(func(s AccountState) AccountState { s.Busy = true; s.Error = ""; return s })
	a.RemoveOpen.Set(false)
	go func() {
		err := a.Accounts.DeleteAccount(uuid)
		a.post(func() {
			a.AccountsState.Update(func(s AccountState) AccountState {
				s.Busy = false
				s.PendingRemove = nil
				if err != nil {
					s.Error = err.Error()
				}
				return s
			})
			if err == nil {
				a.refreshAccounts()
				a.loadSkins()
			}
		})
	}()
}

// SubmitAccount dispatches the add-account form by provider/method.
func (a *App) SubmitAccount() {
	st := a.AccountsState.Peek()
	if st.SubmitDisabled() || a.Accounts == nil {
		return
	}
	switch st.Type {
	case "microsoft":
		if st.MsMethod == "device" {
			a.startDeviceFlow("microsoft")
		} else {
			a.startBrowserLogin()
		}
	case "ely.by":
		if st.ElyMethod == "password" {
			a.addPasswordAccount()
		} else {
			a.startDeviceFlow("ely.by")
		}
	default:
		a.addOfflineAccount()
	}
}

func (a *App) addOfflineAccount() {
	name := strings.TrimSpace(a.AccountsState.Peek().Username)
	a.AccountsState.Update(func(s AccountState) AccountState { s.Busy = true; s.Error = ""; return s })
	go func() {
		_, err := a.Accounts.CreateOffline(name)
		a.post(func() {
			a.finishAdd(err)
		})
	}()
}

func (a *App) addPasswordAccount() {
	st := a.AccountsState.Peek()
	a.AccountsState.Update(func(s AccountState) AccountState { s.Busy = true; s.Error = ""; return s })
	go func() {
		_, err := a.Accounts.LoginElyBy(strings.TrimSpace(st.Username), st.Password)
		a.post(func() { a.finishAdd(err) })
	}()
}

func (a *App) startBrowserLogin() {
	a.cancelBrowserLogin()
	gen := a.browserLoginGen
	ctx, cancel := context.WithCancel(context.Background())
	a.browserLoginCancel = cancel
	a.AccountsState.Update(func(s AccountState) AccountState { s.Busy = true; s.Error = ""; return s })
	go func() {
		defer cancel()
		_, err := a.Accounts.LoginMicrosoftContext(ctx)
		a.post(func() {
			if a.browserLoginGen != gen {
				return
			}
			a.browserLoginCancel = nil
			a.finishAdd(err)
		})
	}()
}

func (a *App) finishAdd(err error) {
	a.AccountsState.Update(func(s AccountState) AccountState {
		s.Busy = false
		s.Password = ""
		if err != nil {
			s.Error = err.Error()
			return s
		}
		s.Username = ""
		s.Adding = false
		return s
	})
	if err == nil {
		a.refreshAccounts()
		a.loadSkins()
	}
}

// Device-flow generation: bump to invalidate stale polls.
func (a *App) bumpDeviceGen() int {
	a.deviceGen++
	return a.deviceGen
}

func (a *App) cancelDevice() {
	if a.deviceGenCancel != nil {
		a.deviceGenCancel()
		a.deviceGenCancel = nil
	}
	a.bumpDeviceGen()
	if st := a.AccountsState.Peek(); st.DeviceSource == "ely.by" && st.DeviceCode != "" && a.Accounts != nil {
		_ = a.Accounts.CancelElyByOAuth(st.DeviceCode)
	}
	a.AccountsState.Update(func(s AccountState) AccountState {
		s.DeviceSource = ""
		s.DeviceCode = ""
		s.UserCode = ""
		s.URI = ""
		s.BrowserOK = false
		s.TotalSeconds = 0
		s.Remaining = 0
		return s
	})
}

func (a *App) cancelBrowserLogin() {
	a.browserLoginGen++
	if a.browserLoginCancel != nil {
		a.browserLoginCancel()
		a.browserLoginCancel = nil
	}
}

// CancelWaiting cancels an in-flight browser/device sign-in.
func (a *App) CancelWaiting() {
	a.cancelDevice()
	a.cancelBrowserLogin()
	a.AccountsState.Update(func(s AccountState) AccountState { s.Busy = false; s.Error = ""; return s })
}

// UsePasswordInstead cancels the Ely.by device flow and switches method.
func (a *App) UsePasswordInstead() {
	a.cancelDevice()
	a.AccountsState.Update(func(s AccountState) AccountState {
		s.ElyMethod = "password"
		s.Busy = false
		s.Error = ""
		return s
	})
}

// CopyUserCode copies the device user code to the clipboard.
func (a *App) CopyUserCode() {
	st := a.AccountsState.Peek()
	if st.UserCode == "" {
		return
	}
	a.post(func() {
		// Clipboard handled by the view via Current().WriteClipboard when
		// available; the model records the copied state.
	})
	a.AccountsState.Update(func(s AccountState) AccountState {
		s.Copied = true
		s.CopiedUntil = time.Now().Add(1600 * time.Millisecond)
		return s
	})
	a.afterDelay(1600*time.Millisecond, func() {
		a.AccountsState.Update(func(s AccountState) AccountState { s.Copied = false; return s })
	})
}

// OpenDevicePage opens the verification URI in the system browser.
func (a *App) OpenDevicePage() {
	st := a.AccountsState.Peek()
	if st.URI == "" || a.System == nil {
		return
	}
	if err := a.System.OpenBrowserURL(st.URI); err != nil {
		label := "page"
		if st.DeviceSource == "microsoft" {
			label = "Microsoft"
		} else if st.DeviceSource == "ely.by" {
			label = "Ely.by"
		}
		a.AccountsState.Update(func(s AccountState) AccountState {
			s.Error = "Unable to open the " + label + " page. Use the URL shown below instead."
			return s
		})
	}
}

func (a *App) startDeviceFlow(source string) {
	gen := a.bumpDeviceGen()
	a.AccountsState.Update(func(s AccountState) AccountState {
		s.Busy = true
		s.Error = ""
		s.DeviceSource = source
		return s
	})
	go func() {
		var deviceCode, userCode, uri string
		var expiresIn, interval int
		var err error
		if source == "microsoft" {
			var start auth.MicrosoftDeviceCodeStart
			start, err = a.Accounts.StartMicrosoftDeviceCode()
			deviceCode, userCode, uri, expiresIn, interval = start.DeviceCode, start.UserCode, start.VerificationURI, start.ExpiresIn, start.Interval
		} else {
			var start auth.ElyDeviceCodeStart
			start, err = a.Accounts.StartElyByOAuth()
			deviceCode, userCode, uri, expiresIn, interval = start.DeviceCode, start.UserCode, start.VerificationURI, start.ExpiresIn, start.Interval
		}
		if err != nil {
			a.post(func() { a.finishDeviceError(gen, err) })
			return
		}
		browserOK := true
		if a.System != nil {
			if uerr := a.System.OpenBrowserURL(uri); uerr != nil {
				browserOK = false
			}
		}
		if interval < 5 {
			interval = 5
		}
		total := expiresIn
		if total < 1 {
			if source == "microsoft" {
				total = 900
			} else {
				total = 600
			}
		}
		a.post(func() {
			if a.deviceGen != gen {
				return
			}
			a.AccountsState.Update(func(s AccountState) AccountState {
				s.DeviceSource = source
				s.DeviceCode = deviceCode
				s.UserCode = userCode
				s.URI = uri
				s.TotalSeconds = total
				s.Remaining = total
				s.ExpiresAt = time.Now().Add(time.Duration(total) * time.Second)
				s.BrowserOK = browserOK
				return s
			})
			a.scheduleDevicePoll(gen, source, deviceCode, interval)
			a.scheduleDeviceCountdown(gen)
		})
	}()
}

func (a *App) scheduleDeviceCountdown(gen int) {
	a.afterDelay(time.Second, func() {
		if a.deviceGen != gen {
			return
		}
		a.AccountsState.Update(func(s AccountState) AccountState {
			if s.Remaining > 0 {
				s.Remaining--
			}
			return s
		})
		a.scheduleDeviceCountdown(gen)
	})
}

func (a *App) scheduleDevicePoll(gen int, source, deviceCode string, intervalSec int) {
	d := time.Duration(intervalSec) * time.Second
	if d <= 0 {
		d = 5 * time.Second
	}
	a.afterDelay(d, func() {
		if a.deviceGen != gen {
			return
		}
		a.pollDeviceOnce(gen, source, deviceCode, intervalSec)
	})
}

func (a *App) pollDeviceOnce(gen int, source, deviceCode string, intervalSec int) {
	if a.Accounts == nil {
		return
	}
	go func() {
		var err error
		if source == "microsoft" {
			_, err = a.Accounts.FinishMicrosoftDeviceCode(deviceCode)
		} else {
			_, err = a.Accounts.FinishElyByOAuth(deviceCode)
		}
		a.post(func() {
			if a.deviceGen != gen {
				return
			}
			if err == nil {
				a.AccountsState.Update(func(s AccountState) AccountState {
					s.DeviceSource = ""
					s.DeviceCode = ""
					s.Busy = false
					s.Username = ""
					s.Adding = false
					return s
				})
				a.refreshAccounts()
				a.loadSkins()
				return
			}
			msg := err.Error()
			if strings.Contains(msg, "Waiting for") || strings.Contains(msg, "waiting") || strings.Contains(msg, "approval") {
				a.scheduleDevicePoll(gen, source, deviceCode, intervalSec)
				return
			}
			a.finishDeviceError(gen, err)
		})
	}()
}

func (a *App) finishDeviceError(gen int, err error) {
	if a.deviceGen != gen && !a.AccountsState.Peek().Busy {
		return
	}
	msg := err.Error()
	a.AccountsState.Update(func(s AccountState) AccountState {
		s.Busy = false
		s.DeviceSource = ""
		s.DeviceCode = ""
		if strings.Contains(strings.ToLower(msg), "cancel") {
			s.Error = ""
			return s
		}
		s.Error = msg
		return s
	})
}

// -------- skins / avatars --------

// SkinBitmap returns the decoded skin head bitmap for an account, or nil.
func (a *App) SkinBitmap(uuid string) *ui.Bitmap {
	if a.Store.Peek().Icons == nil {
		return nil
	}
	return a.Store.Peek().Icons[uuid]
}

// AccountsCount is the number of stored accounts.
func (a *App) AccountsCount() int { return len(a.Store.Peek().Accounts) }

// SetAccountsCache seeds the account list (boot, tests).
func (a *App) SetAccountsCache(list []services.Account) {
	a.Store.Update(func(m *Model) { m.Accounts = list })
	a.AccountsState.Update(func(s AccountState) AccountState { s.List = list; return s })
}

// samePendingRemove compares pending-remove pointers by account identity.
func samePendingRemove(x, y *services.Account) bool {
	if x == nil || y == nil {
		return x == y
	}
	return x.UUID == y.UUID
}

// LoadAccountSkins fetches skin-head bitmaps for cached accounts (boot).
func (a *App) LoadAccountSkins() { a.loadSkins() }
