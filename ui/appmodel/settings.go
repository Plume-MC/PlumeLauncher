package appmodel

import (
	"strings"

	"plumelauncher/internal/instances"
	"plumelauncher/internal/java"
	"plumelauncher/internal/motion"
	"plumelauncher/internal/services"

	"github.com/egoist/mygo/ui"
)

// LauncherDraft is the comparable editing form of LauncherDefaults.
type LauncherDraft struct {
	Theme                  string
	WindowMode             string
	GPUPreference          string
	DefaultResolutionW     string
	DefaultResolutionH     string
	DefaultMinRamMB        string
	DefaultMaxRamMB        string
	DefaultJavaPath        string
	DefaultJvmArgs         string
	WrapperCommand         string
	DiscordPresenceEnabled bool
	DiscordShowInstance    bool
	DiscordShowVersion     bool
	DiscordShowLoader      bool
	DiscordShowElapsed     bool
	DiscordShowServer      bool
	DiscordShowServerPort  bool
}

// SettingsState is the Settings sheet state (Fase 7).
type SettingsState struct {
	Open          bool
	Tab           int // 0 general, 1 java, 2 data, 3 about
	Draft         LauncherDraft
	Saved         LauncherDraft
	Loaded        bool
	Busy          string
	Error         string
	DataRoot      string
	SavedDataRoot string
	Portable      bool
	DataNotice    string
	Presence      string
	MotionMode    string // follow-system | reduced | full
	SavedMotion   string
}

// SetupState is the first-run wizard state (Fase 7).
type SetupState struct {
	Active       bool
	Step         int // 1..4
	JavaList     []java.JavaInfo
	SelectedJava string
	LoadingJava  bool
	AccountType  string // offline | ely.by | microsoft
	Username     string
	Password     string
	Error        string
	Saving       bool
}

// InitSettings creates settings/setup signals. Call in NewApp.
func (a *App) InitSettings() {
	a.Settings = ui.NewSignal(SettingsState{})
	a.SettingsOpen = ui.NewSignal(false)
	a.SettingsDiscardOpen = ui.NewSignal(false)
	a.Setup = ui.NewSignalFunc(SetupState{AccountType: "offline", Username: "Player"}, func(x, y SetupState) bool {
		return x.Active == y.Active && x.Step == y.Step && x.SelectedJava == y.SelectedJava && x.LoadingJava == y.LoadingJava &&
			x.AccountType == y.AccountType && x.Username == y.Username && x.Password == y.Password && x.Error == y.Error &&
			x.Saving == y.Saving && len(x.JavaList) == len(y.JavaList)
	})
}

func draftFromDefaults(d instances.LauncherDefaults) LauncherDraft {
	return LauncherDraft{
		Theme: d.Theme, WindowMode: d.WindowMode, GPUPreference: d.GPUPreference,
		DefaultResolutionW: itoa(d.DefaultResolutionW), DefaultResolutionH: itoa(d.DefaultResolutionH),
		DefaultMinRamMB: itoa(d.DefaultMinRamMB), DefaultMaxRamMB: itoa(d.DefaultMaxRamMB),
		DefaultJavaPath: d.DefaultJavaPath, DefaultJvmArgs: d.DefaultJvmArgs, WrapperCommand: d.WrapperCommand,
		DiscordPresenceEnabled: d.DiscordPresenceEnabled, DiscordShowInstance: d.DiscordShowInstance,
		DiscordShowVersion: d.DiscordShowVersion, DiscordShowLoader: d.DiscordShowLoader,
		DiscordShowElapsed: d.DiscordShowElapsed, DiscordShowServer: d.DiscordShowServer,
		DiscordShowServerPort: d.DiscordShowServerPort,
	}
}

func (d LauncherDraft) toDefaults(base instances.LauncherDefaults) instances.LauncherDefaults {
	out := base
	out.Theme = d.Theme
	out.WindowMode = d.WindowMode
	out.GPUPreference = d.GPUPreference
	out.DefaultResolutionW = atoiOr(d.DefaultResolutionW, base.DefaultResolutionW)
	out.DefaultResolutionH = atoiOr(d.DefaultResolutionH, base.DefaultResolutionH)
	out.DefaultMinRamMB = atoiOr(d.DefaultMinRamMB, base.DefaultMinRamMB)
	out.DefaultMaxRamMB = atoiOr(d.DefaultMaxRamMB, base.DefaultMaxRamMB)
	out.DefaultJavaPath = d.DefaultJavaPath
	out.DefaultJvmArgs = d.DefaultJvmArgs
	out.WrapperCommand = d.WrapperCommand
	out.DiscordPresenceEnabled = d.DiscordPresenceEnabled
	out.DiscordShowInstance = d.DiscordShowInstance
	out.DiscordShowVersion = d.DiscordShowVersion
	out.DiscordShowLoader = d.DiscordShowLoader
	out.DiscordShowElapsed = d.DiscordShowElapsed
	out.DiscordShowServer = d.DiscordShowServer
	out.DiscordShowServerPort = d.DiscordShowServerPort
	return out
}

func atoiOr(s string, fallback int) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return fallback
	}
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return fallback
		}
		n = n*10 + int(r-'0')
	}
	return n
}

// SettingsDirty reports whether the draft differs from saved values.
func SettingsDirty(s SettingsState) bool {
	return s.Draft != s.Saved || s.DataRoot != s.SavedDataRoot || s.MotionMode != s.SavedMotion
}

// OpenSettings loads the current settings into the sheet.
func (a *App) OpenSettings() {
	base := instances.DefaultLauncherDefaults()
	if a.System != nil {
		base = a.System.GetSettings()
	}
	draft := draftFromDefaults(base)
	root := ""
	if a.System != nil {
		root = a.System.GetDataRoot()
	}
	mode, _ := motion.Load(root)
	a.Settings.Set(SettingsState{
		Open: true, Loaded: true, Draft: draft, Saved: draft,
		DataRoot: root, SavedDataRoot: root,
		MotionMode: string(mode), SavedMotion: string(mode),
	})
	if a.System != nil {
		a.Settings.Update(func(s SettingsState) SettingsState {
			s.Portable = a.System.IsPortableMode()
			return s
		})
	}
	a.refreshPresence()
	a.SettingsOpen.Set(true)
}

func (a *App) refreshPresence() {
	if a.Presence == nil {
		return
	}
	a.Settings.Update(func(s SettingsState) SettingsState {
		s.Presence = a.Presence.GetPresenceStatus()
		return s
	})
}

// CloseSettings hides the sheet.
func (a *App) CloseSettings() {
	a.Settings.Update(func(s SettingsState) SettingsState { s.Open = false; return s })
	a.SettingsOpen.Set(false)
}

// SetSettingsTab selects a settings section.
func (a *App) SetSettingsTab(tab int) {
	a.Settings.Update(func(s SettingsState) SettingsState { s.Tab = tab; return s })
}

// UpdateLauncherDraft mutates the draft.
func (a *App) UpdateLauncherDraft(fn func(*LauncherDraft)) {
	a.Settings.Update(func(s SettingsState) SettingsState { fn(&s.Draft); return s })
}

// SetMotionMode changes the draft motion mode.
func (a *App) SetMotionMode(mode string) {
	a.Settings.Update(func(s SettingsState) SettingsState { s.MotionMode = string(motion.Parse(mode)); return s })
}

// SaveSettings persists launcher settings and the motion mode, applying
// both live through the callbacks wired by main.
func (a *App) SaveSettings() {
	if a.System == nil {
		return
	}
	st := a.Settings.Peek()
	next := st.Draft.toDefaults(a.System.GetSettings())
	mode := motion.Parse(st.MotionMode)
	a.Settings.Update(func(s SettingsState) SettingsState { s.Busy = "save"; s.Error = ""; return s })
	go func() {
		err := a.System.UpdateSettings(next)
		if err == nil {
			err = motion.Save(a.System.GetDataRoot(), mode)
		}
		a.post(func() {
			a.Settings.Update(func(s SettingsState) SettingsState {
				s.Busy = ""
				if err != nil {
					s.Error = err.Error()
					return s
				}
				s.Saved = s.Draft
				s.SavedMotion = s.MotionMode
				return s
			})
			if err == nil {
				if a.ApplyTheme != nil {
					a.ApplyTheme(next.Theme)
				}
				if a.ApplyMotion != nil {
					a.ApplyMotion(string(mode))
				}
				a.refreshPresence()
			}
		})
	}()
}

// SetSettingsDataRoot updates the draft data root path.
func (a *App) SetSettingsDataRoot(path string) {
	a.Settings.Update(func(s SettingsState) SettingsState { s.DataRoot = path; return s })
}

// SaveDataRoot writes bootstrap.json through SystemService.
func (a *App) SaveDataRoot() {
	if a.System == nil {
		return
	}
	root := a.Settings.Peek().DataRoot
	a.Settings.Update(func(s SettingsState) SettingsState { s.Busy = "data-root"; s.Error = ""; s.DataNotice = ""; return s })
	go func() {
		err := a.System.UpdateDataRoot(root)
		a.post(func() {
			a.Settings.Update(func(s SettingsState) SettingsState {
				s.Busy = ""
				if err != nil {
					s.Error = err.Error()
					return s
				}
				s.SavedDataRoot = root
				s.DataNotice = "Data root saved. Restart the launcher to apply. Existing data is not moved."
				return s
			})
		})
	}()
}

// OpenGameRoot opens the data root folder.
func (a *App) OpenGameRoot() {
	if a.System != nil {
		_ = a.System.OpenGameRoot()
	}
}

// OpenLogFolder opens the logs folder.
func (a *App) OpenLogFolder() {
	if a.System != nil {
		_ = a.System.OpenLogFolder()
	}
}

// AskSettingsDiscard / CancelSettingsDiscard / DiscardSettingsClose handle
// closing dirty settings.
func (a *App) AskSettingsDiscard() { a.SettingsDiscardOpen.Set(true) }

func (a *App) CancelSettingsDiscard() { a.SettingsDiscardOpen.Set(false) }

func (a *App) DiscardSettingsClose() {
	a.SettingsDiscardOpen.Set(false)
	a.CloseSettings()
}

// StartSetup enables the wizard when no account exists yet.
func (a *App) StartSetup() {
	a.Setup.Update(func(s SetupState) SetupState {
		s.Active = true
		s.Step = 1
		s.Error = ""
		return s
	})
	a.ScanSetupJava()
}

// SetupNext advances the wizard (steps 1→2→3; step 3 advances only after
// SetupCreateAccount succeeds).
func (a *App) SetupNext() {
	a.Setup.Update(func(s SetupState) SetupState {
		if s.Step < 4 {
			s.Step++
		}
		return s
	})
}

// SetupBack goes one step back.
func (a *App) SetupBack() {
	a.Setup.Update(func(s SetupState) SetupState {
		if s.Step > 1 {
			s.Step--
		}
		return s
	})
}

// ScanSetupJava loads installed Java runtimes for step 2.
func (a *App) ScanSetupJava() {
	if a.System == nil {
		return
	}
	a.Setup.Update(func(s SetupState) SetupState { s.LoadingJava = true; s.Error = ""; return s })
	go func() {
		list, err := a.System.JavaRuntimes()
		a.post(func() {
			a.Setup.Update(func(s SetupState) SetupState {
				s.LoadingJava = false
				if err != nil {
					s.Error = err.Error()
					return s
				}
				s.JavaList = list
				if s.SelectedJava == "" && len(list) > 0 {
					s.SelectedJava = list[0].Path
				}
				return s
			})
		})
	}()
}

// SetupSaveJava stores the chosen default Java path and advances.
func (a *App) SetupSaveJava() {
	st := a.Setup.Peek()
	if a.System != nil && st.SelectedJava != "" {
		cur := a.System.GetSettings()
		cur.DefaultJavaPath = st.SelectedJava
		if err := a.System.UpdateSettings(cur); err != nil {
			a.Setup.Update(func(s SetupState) SetupState {
				s.Error = "Could not save your Java choice. You can set it later in Settings."
				return s
			})
			return
		}
	}
	a.SetupNext()
}

// SetupSetAccountType selects the account kind on step 3.
func (a *App) SetupSetAccountType(kind string) {
	a.Setup.Update(func(s SetupState) SetupState { s.AccountType = kind; s.Error = ""; return s })
}

// SetupSetSelectedJava picks a JS runtime row.
func (a *App) SetupSetSelectedJava(path string) {
	a.Setup.Update(func(s SetupState) SetupState { s.SelectedJava = path; return s })
}

// SetupSetUsername / SetupSetPassword mutate the form.
func (a *App) SetupSetUsername(v string) {
	a.Setup.Update(func(s SetupState) SetupState { s.Username = v; return s })
}

func (a *App) SetupSetPassword(v string) {
	a.Setup.Update(func(s SetupState) SetupState { s.Password = v; return s })
}

// SetupCreateAccount creates the account and advances to Ready on success.
func (a *App) SetupCreateAccount() {
	if a.Accounts == nil {
		return
	}
	st := a.Setup.Peek()
	a.Setup.Update(func(s SetupState) SetupState { s.Saving = true; s.Error = ""; return s })
	go func() {
		var err error
		switch st.AccountType {
		case "ely.by":
			_, err = a.Accounts.LoginElyBy(strings.TrimSpace(st.Username), st.Password)
		case "microsoft":
			_, err = a.Accounts.LoginMicrosoft()
		default:
			_, err = a.Accounts.CreateOffline(strings.TrimSpace(st.Username))
		}
		a.post(func() {
			a.Setup.Update(func(s SetupState) SetupState {
				s.Saving = false
				if err != nil {
					s.Error = err.Error()
					return s
				}
				s.Step = 4
				return s
			})
		})
	}()
}

// SetupComplete finishes the wizard and refreshes instances.
func (a *App) SetupComplete() {
	a.Setup.Update(func(s SetupState) SetupState { s.Active = false; return s })
	a.refresh()
}

var _ = services.Event{}
