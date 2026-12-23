package appmodel

import (
	"errors"
	"maps"
	"slices"
	"strings"
	"time"

	"plumelauncher/internal/instances"
	"plumelauncher/internal/java"
	"plumelauncher/internal/motion"
	"plumelauncher/internal/renderer"
	"plumelauncher/internal/services"

	"github.com/egoist/mygo/ui"
)

// LauncherDraft is the comparable editing form of LauncherDefaults.
type LauncherDraft struct {
	Theme                  string
	CloseAction            string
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

// Settings tabs in nav order.
const (
	SettingsTabGeneral = iota
	SettingsTabPresence
	SettingsTabJava
	SettingsTabData
	SettingsTabAbout
)

// SettingsState is the Settings sheet state (Fase 7).
type SettingsState struct {
	Open              bool
	Tab               int // SettingsTabGeneral/Presence/Java/Data/About
	Draft             LauncherDraft
	Saved             LauncherDraft
	Loaded            bool
	Busy              string
	Error             string
	DataRoot          string
	SavedDataRoot     string
	Portable          bool
	DataNotice        string
	Presence          string
	MotionMode        string // follow-system | reduced | full
	SavedMotion       string
	RendererMode      string // auto | cpu | gpu (draft)
	SavedRendererMode string
	RendererActive    string

	JavaList         []java.JavaInfo
	ManagedInstalled map[int]bool
	JavaScanning     bool
	JavaError        string
	JavaNotice       string
	CustomJavaPath   string
	JavaDeleteMajor  int
	Toast            string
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
	a.Settings = ui.NewSignalFunc(SettingsState{}, func(x, y SettingsState) bool {
		return x.Open == y.Open && x.Tab == y.Tab && x.Draft == y.Draft && x.Saved == y.Saved && x.Loaded == y.Loaded &&
			x.Busy == y.Busy && x.Error == y.Error && x.DataRoot == y.DataRoot && x.SavedDataRoot == y.SavedDataRoot &&
			x.Portable == y.Portable && x.DataNotice == y.DataNotice && x.Presence == y.Presence &&
			x.MotionMode == y.MotionMode && x.SavedMotion == y.SavedMotion && x.RendererMode == y.RendererMode && x.SavedRendererMode == y.SavedRendererMode && x.RendererActive == y.RendererActive && x.JavaScanning == y.JavaScanning &&
			x.JavaError == y.JavaError && x.JavaNotice == y.JavaNotice && x.CustomJavaPath == y.CustomJavaPath &&
			x.Toast == y.Toast && x.JavaDeleteMajor == y.JavaDeleteMajor && slices.Equal(x.JavaList, y.JavaList) && maps.Equal(x.ManagedInstalled, y.ManagedInstalled)
	})
	a.SettingsOpen = ui.NewSignal(false)
	a.SettingsDiscardOpen = ui.NewSignal(false)
	a.JavaDeleteOpen = ui.NewSignal(false)
	a.Setup = ui.NewSignalFunc(SetupState{AccountType: "offline", Username: "Player"}, func(x, y SetupState) bool {
		return x.Active == y.Active && x.Step == y.Step && x.SelectedJava == y.SelectedJava && x.LoadingJava == y.LoadingJava &&
			x.AccountType == y.AccountType && x.Username == y.Username && x.Password == y.Password && x.Error == y.Error &&
			x.Saving == y.Saving && slices.Equal(x.JavaList, y.JavaList)
	})
}

func draftFromDefaults(d instances.LauncherDefaults) LauncherDraft {
	return LauncherDraft{
		Theme: d.Theme, CloseAction: d.CloseAction, WindowMode: d.WindowMode, GPUPreference: d.GPUPreference,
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
	out.CloseAction = d.CloseAction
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
	return s.Draft != s.Saved || s.DataRoot != s.SavedDataRoot || s.MotionMode != s.SavedMotion || s.RendererMode != s.SavedRendererMode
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
	rmode := renderer.Resolve(root)
	a.Settings.Set(SettingsState{
		Open: true, Loaded: true, Draft: draft, Saved: draft,
		DataRoot: root, SavedDataRoot: root,
		MotionMode: string(mode), SavedMotion: string(mode),
		RendererMode: string(rmode), SavedRendererMode: string(rmode), RendererActive: string(rmode),
	})
	if a.System != nil {
		a.Settings.Update(func(s SettingsState) SettingsState {
			s.Portable = a.System.IsPortableMode()
			return s
		})
	}
	a.refreshPresence()
	a.RefreshJava()
	a.SettingsOpen.Set(true)
	a.startPresencePoll()
}

// startPresencePoll refreshes the presence status every 2 seconds while
// the sheet is open (Wails polls the same way).
func (a *App) startPresencePoll() {
	a.afterDelay(2*time.Second, func() {
		if !a.Settings.Peek().Open {
			return
		}
		a.refreshPresence()
		a.startPresencePoll()
	})
}

// RefreshJava rescans Java runtimes and managed runtimes for the Java tab.
func (a *App) RefreshJava() {
	if a.System == nil {
		return
	}
	a.Settings.Update(func(s SettingsState) SettingsState { s.JavaScanning = true; s.JavaError = ""; return s })
	go func() {
		// JavaRuntimes reads the process scan cache; rescan first so a
		// newly installed JDK shows without switching tabs or restarting.
		_, _ = a.System.ScanJava()
		list, err := a.System.JavaRuntimes()
		managed := a.System.ListManagedRuntimes()
		a.post(func() {
			a.Settings.Update(func(s SettingsState) SettingsState {
				s.JavaScanning = false
				if err != nil {
					s.JavaError = err.Error()
					return s
				}
				s.JavaList = list
				m := map[int]bool{}
				for _, rt := range managed {
					m[rt.Major] = rt.Installed
				}
				s.ManagedInstalled = m
				return s
			})
		})
	}()
}

// SetCustomJavaPath updates the custom path input.
func (a *App) SetCustomJavaPath(v string) {
	a.Settings.Update(func(s SettingsState) SettingsState { s.CustomJavaPath = v; return s })
}

// AddCustomJava validates and persists a custom Java path.
func (a *App) AddCustomJava() {
	if a.System == nil {
		return
	}
	path := strings.TrimSpace(a.Settings.Peek().CustomJavaPath)
	if path == "" {
		return
	}
	a.Settings.Update(func(s SettingsState) SettingsState { s.JavaError = ""; s.JavaNotice = ""; return s })
	go func() {
		info, err := a.System.AddCustomJava(path)
		a.post(func() {
			if err != nil {
				a.Settings.Update(func(s SettingsState) SettingsState { s.JavaError = err.Error(); return s })
				return
			}
			a.Settings.Update(func(s SettingsState) SettingsState {
				s.CustomJavaPath = ""
				s.JavaNotice = "Java " + itoa(info.Major) + " added. " + JavaRangeLabel(info.Major) + "."
				if !containsString(a.System.GetSettings().CustomJavaPaths, info.Path) {
					// AddCustomJava already persisted it; refresh via System.GetSettings below.
				}
				return s
			})
			a.RefreshJava()
		})
	}()
}

func containsString(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// DownloadJava starts a managed JDK download for major.
func (a *App) DownloadJava(major int) {
	if a.System == nil {
		return
	}
	a.Store.Update(func(m *Model) {
		if m.JavaDownloads == nil {
			m.JavaDownloads = map[int]services.JavaDownloadProgressEvent{}
		}
		m.JavaDownloads[major] = services.JavaDownloadProgressEvent{Major: major, Status: "downloading"}
	})
	go func() {
		if err := a.System.DownloadJava(major); err != nil {
			a.post(func() {
				a.Store.Update(func(m *Model) {
					m.JavaDownloads[major] = services.JavaDownloadProgressEvent{Major: major, Status: "failed", Error: err.Error()}
				})
			})
		}
	}()
}

// CancelJavaDownload cancels an active JDK download.
func (a *App) CancelJavaDownload(major int) {
	if a.System != nil {
		_ = a.System.CancelJavaDownload(major)
	}
}

// PauseJavaDownload holds a JDK download in place (annex A-5).
func (a *App) PauseJavaDownload(major int) {
	if a.System == nil {
		return
	}
	_ = a.System.PauseJavaDownload(major)
	a.setJavaStatus(major, "paused")
}

// ResumeJavaDownload releases a paused JDK download (annex A-5).
func (a *App) ResumeJavaDownload(major int) {
	if a.System == nil {
		return
	}
	_ = a.System.ResumeJavaDownload(major)
	a.setJavaStatus(major, "downloading")
}

func (a *App) setJavaStatus(major int, status string) {
	a.Store.Update(func(m *Model) {
		if m.JavaDownloads == nil {
			m.JavaDownloads = map[int]services.JavaDownloadProgressEvent{}
		}
		ev := m.JavaDownloads[major]
		ev.Major = major
		ev.Status = status
		m.JavaDownloads[major] = ev
	})
}

// RequestDeleteManagedJava opens the confirmation for a managed runtime.
func (a *App) RequestDeleteManagedJava(major int) {
	a.Settings.Update(func(s SettingsState) SettingsState { s.JavaDeleteMajor = major; return s })
	a.JavaDeleteOpen.Set(true)
}

// CancelDeleteManagedJava closes the confirmation without deleting.
func (a *App) CancelDeleteManagedJava() {
	a.Settings.Update(func(s SettingsState) SettingsState { s.JavaDeleteMajor = 0; return s })
	a.JavaDeleteOpen.Set(false)
}

// ConfirmDeleteManagedJava deletes the pending managed runtime.
func (a *App) ConfirmDeleteManagedJava() {
	major := a.Settings.Peek().JavaDeleteMajor
	a.Settings.Update(func(s SettingsState) SettingsState { s.JavaDeleteMajor = 0; return s })
	a.JavaDeleteOpen.Set(false)
	if major != 0 {
		a.DeleteManagedJava(major)
	}
}

// DeleteManagedJava removes a managed JDK runtime.
func (a *App) DeleteManagedJava(major int) {
	if a.System == nil {
		return
	}
	go func() {
		err := a.System.DeleteManagedRuntime(major)
		a.post(func() {
			if err != nil {
				a.Settings.Update(func(s SettingsState) SettingsState { s.JavaError = err.Error(); return s })
				return
			}
			a.Store.Update(func(m *Model) {
				if m.JavaDownloads != nil {
					delete(m.JavaDownloads, major)
				}
			})
			a.RefreshJava()
		})
	}()
}

// JavaRangeLabel mirrors javaRanges.ts: the Minecraft range a major serves.
func JavaRangeLabel(major int) string {
	switch major {
	case 25:
		return "For Minecraft 26 and newer"
	case 21:
		return "For Minecraft 1.20.5 and newer"
	case 17:
		return "For Minecraft 1.17 to 1.20.4"
	case 8:
		return "For Minecraft 1.16 and older"
	}
	return "Java " + itoa(major)
}

// SaveSettings toast after a successful save.
func (a *App) saveSettingsDoneToast() {
	a.Settings.Update(func(s SettingsState) SettingsState { s.Toast = "Settings saved"; return s })
	a.afterDelay(3*time.Second, func() {
		a.Settings.Update(func(s SettingsState) SettingsState { s.Toast = ""; return s })
	})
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

// SetRendererMode changes the draft renderer mode. It is persisted by
// SaveSettings and applied at the next startup (restart required).
func (a *App) SetRendererMode(mode string) {
	a.Settings.Update(func(s SettingsState) SettingsState { s.RendererMode = string(renderer.Parse(mode)); return s })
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
		if err == nil {
			err = renderer.Save(a.System.GetDataRoot(), renderer.Parse(st.RendererMode))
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
				s.SavedRendererMode = s.RendererMode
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
				a.saveSettingsDoneToast()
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
		// JavaRuntimes reads the process scan cache; rescan first so a
		// newly installed JDK shows without switching tabs or restarting.
		_, _ = a.System.ScanJava()
		list, err := a.System.JavaRuntimes()
		a.post(func() {
			a.Setup.Update(func(s SetupState) SetupState {
				s.LoadingJava = false
				if err != nil {
					s.Error = setupErrorMessage(err)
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
					s.Error = setupErrorMessage(err)
					return s
				}
				s.Step = 4
				return s
			})
		})
	}()
}

// setupErrorMessage turns a service error into concise, human copy for the
// wizard, without leaking error codes.
func setupErrorMessage(err error) string {
	if err == nil {
		return ""
	}
	var se *services.ServiceError
	if errors.As(err, &se) && se.Message != "" {
		switch se.Code {
		case services.ErrCodeConflict:
			return "Minecraft is asking us to slow down a little. Wait a moment, then try again."
		case services.ErrCodeUpstream:
			return "Minecraft could not complete that just now. Check your connection and try again."
		case services.ErrCodeValidation:
			return se.Message
		}
		return se.Message
	}
	return "Something went wrong. Check your details and try again."
}

// SetupComplete finishes the wizard and refreshes instances.
func (a *App) SetupComplete() {
	a.Setup.Update(func(s SetupState) SetupState { s.Active = false; return s })
	a.refresh()
}

var _ = services.Event{}

// afterDelay runs fn after d through the UI hook (Context.After) when
// wired; without it the callback is skipped so tests stay hermetic.
func (a *App) afterDelay(d time.Duration, fn func()) {
	if a.After != nil {
		a.After(d, fn)
	}
}
