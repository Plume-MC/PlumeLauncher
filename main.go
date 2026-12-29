package main

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"time"

	"plumelauncher/assets"
	"plumelauncher/internal/auth"
	"plumelauncher/internal/bootstrap"
	"plumelauncher/internal/cleanup"
	"plumelauncher/internal/instances"
	"plumelauncher/internal/java"
	"plumelauncher/internal/logging"
	"plumelauncher/internal/motion"
	"plumelauncher/internal/presence"
	"plumelauncher/internal/renderer"
	"plumelauncher/internal/runtimes"
	"plumelauncher/internal/services"
	"plumelauncher/ui/appmodel"
	"plumelauncher/ui/primitives"
	"plumelauncher/ui/shell"
	"plumelauncher/ui/theme"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// presenceAppID is the Discord application ID for Rich Presence. It is a
// public identifier (visible on every profile showing the activity), not a
// secret, so it lives in source rather than a build-time injection.
const presenceAppID = "1562665058754895872"

func initialWindowSize(workW, workH int) (width, height, minW, minH int) {
	width, height = 1920, 1080
	minW, minH = 1280, 720
	if workW > 0 {
		width = min(width, workW)
		minW = min(minW, workW)
	}
	if workH > 0 {
		height = min(height, workH)
		minH = min(minH, workH)
	}
	return width, height, minW, minH
}

func motionSetting(mode string) ui.MotionSetting {
	switch mode {
	case "reduced":
		return ui.MotionReduced
	case "full":
		return ui.MotionFull
	}
	return ui.MotionSystem
}

func main() {
	config, err := bootstrap.Initialize("")
	if err != nil {
		log.Fatal(err)
	}
	logger, err := logging.New(config.DataRoot)
	if err != nil {
		log.Fatal(err)
	}
	defer logger.Close()
	logger.Info("launcher_started", "dataRoot", config.DataRoot)
	if removed := cleanup.CleanupOrphanedPartFiles(config.DataRoot); removed > 0 {
		logger.Info("cleanup", "removed_part_files", removed)
	}
	dataRootLock, err := bootstrap.AcquireDataRootLock(config.DataRoot)
	if err != nil {
		if errors.Is(err, bootstrap.ErrDataRootLocked) {
			log.Fatalf("another Plume Launcher is already using this data folder:\n\n%s", config.DataRoot)
		}
		log.Fatal(err)
	}
	defer dataRootLock.Release()
	defaults, err := instances.LoadConfig(config.DataRoot)
	if err != nil {
		log.Fatal(err)
	}
	if !defaults.JavaDefaultInitialized {
		defaults.JavaDefaultInitialized = true
		if systemJava, err := java.SystemDefault(); err == nil && systemJava != nil {
			defaults.DefaultJavaPath = systemJava.Path
		}
		if err := instances.SaveConfig(config.DataRoot, defaults); err != nil {
			log.Fatal(err)
		}
	}
	registry := instances.NewRegistry()
	presenceClient := presence.NewClient(presenceAppID)
	if defaults.DiscordPresenceEnabled {
		presenceClient.Enable()
	}
	accountService := &services.AccountService{DataRoot: config.DataRoot, Keyring: auth.OSKeyring{}}
	instanceManager := instances.NewManager(config.DataRoot, defaults)
	launchService := &services.LaunchService{DataRoot: config.DataRoot, Registry: registry, Instances: instanceManager, Logger: logger, Presence: presenceClient}
	instanceService := &services.InstanceService{DataRoot: config.DataRoot, Manager: instanceManager}
	javaDL := runtimes.NewJavaDownloader(config.DataRoot)
	runtimeM := runtimes.NewRuntimeManager(config.DataRoot)

	assets.RegisterFonts()

	a := appmodel.NewApp()
	a.Home = &services.HomeService{
		DataRoot:  config.DataRoot,
		Defaults:  defaults,
		Instances: instanceManager,
		Registry:  registry,
		Launch:    launchService,
		Accounts:  accountService,
		Logger:    logger,
	}
	a.Instances = instanceManager
	if list, err := a.Home.ListInstances(); err == nil {
		a.SetInstances(list)
	}

	// Subscribe once at the shell: backend goroutines hand events here,
	// and the window context posts them to the UI thread.
	var winCtx *ui.Context
	sink := services.SinkFunc(func(ev services.Event) {
		if winCtx == nil {
			a.Apply(ev)
			return
		}
		winCtx.Post(func() { a.Apply(ev) })
	})
	launchService.Events = sink
	a.Home.Events = sink
	systemSvc := &services.SystemService{
		DataRoot: config.DataRoot,
		Defaults: defaults,
		JavaDL:   javaDL,
		RuntimeM: runtimeM,
		Presence: presenceClient,
		Emit:     func(name string, data any) { sink.Emit(services.Event{Name: name, Data: data}) },
	}
	skinSvc := services.NewSkinService(config.DataRoot)
	skinSvc.Keyring = accountService.Keyring
	skinSvc.Logger = logger
	a.Skins = skinSvc
	a.InstancesSvc = instanceService
	a.ContentSvc = services.NewContentService(config.DataRoot, instanceManager)
	a.System = systemSvc
	a.Accounts = accountService
	presenceSvc := &services.PresenceService{Presence: presenceClient}
	a.Presence = presenceSvc
	if accounts, err := accountService.ListAccounts(); err == nil {
		a.SetAccountsCache(accounts)
		if len(accounts) == 0 {
			a.StartSetup()
		}
	}
	motionMode, _ := motion.Load(config.DataRoot)
	rendererMode := renderer.Resolve(config.DataRoot)
	renderer.Apply(rendererMode)
	// CPU/software renderers skip the offscreen blur pass on modal backdrops.
	primitives.SetBackdropBlur(os.Getenv("MYGO_GPU") != "0")
	a.RendererActive = string(rendererMode)
	a.ApplyMotion = func(mode string) {
		if winCtx == nil {
			return
		}
		winCtx.Post(func() { winCtx.SetMotion(motionSetting(mode)) })
	}
	a.ApplyTheme = func(setting string) {
		if winCtx == nil {
			return
		}
		winCtx.Post(func() { winCtx.SetTheme(theme.ForSetting(setting)) })
	}
	a.Post = func(fn func()) {
		if winCtx != nil {
			winCtx.Post(fn)
			return
		}
		fn()
	}
	a.After = func(d time.Duration, fn func()) func() {
		if winCtx != nil {
			return winCtx.After(d, fn)
		}
		return func() {}
	}

	a.LoadAccountSkins()

	askClose := ui.NewSignal(false)
	allowClose := false

	busy := func() bool { return launchService.HasRunning() || a.HasBusyWork() }
	// Quit paths (Cmd+Q, dock Quit, SIGTERM) fire OnBeforeQuit before any
	// window close; intercept there. A window kept open by preventing its
	// close also cancels the quit, so OnClose below guards without any
	// Quitting bypass: every path reaches the confirmation exactly once.
	mygo.App.OnBeforeQuit(func(e *mygo.QuitEvent) {
		if e.SessionEnding {
			// The OS is ending the session: the quit cannot be canceled.
			// Stop work synchronously, then let the process end.
			stopAllWork(launchService, a)
			return
		}
		if shouldAskBeforeClose(allowClose, busy()) {
			e.PreventDefault()
			askClose.Set(true)
		}
	})

	var win *mygo.Window
	a.MinimizeWindow = func() {
		if win != nil {
			win.Minimize()
		}
	}
	a.ToggleMaximizeWindow = func() {
		if win != nil {
			win.ToggleMaximize()
		}
	}
	a.CloseWindow = func() {
		if win != nil {
			win.Close()
		}
	}
	mygo.App.WhenReady(func() {
		display := mygo.Screen.PrimaryDisplay()
		width, height, minWidth, minHeight := initialWindowSize(display.WorkArea.Width, display.WorkArea.Height)
		win = mygo.NewWindow(mygo.WindowOptions{
			Title: "Plume Launcher",
			// Home shell is designed at 1920x1080; clamp the first
			// frame to the primary display so the title bar stays on screen.
			Width:     width,
			Height:    height,
			MinWidth:  minWidth,
			MinHeight: minHeight,
			Maximized: true,
			StateKey:  "main",
			// Hidden title bar keeps the shadow and resize edges. The view
			// draws its own caption buttons.
			TitleBarStyle:     mygo.TitleBarHidden,
			HideWindowButtons: true,
			TitleBarHeight:    60,
			Content: ui.View(func() {
				winCtx = ui.Current()
				winCtx.SetTheme(theme.ForSetting(defaults.Theme))
				winCtx.SetMotion(motionSetting(string(motionMode)))
				shell.View(a)
				ui.AlertDialog(askClose,
					func() string {
						if launchService.HasRunning() {
							return "Minecraft is still running"
						}
						return "Work is still running"
					},
					func() string {
						if launchService.HasRunning() {
							return "Stop Minecraft and close Plume Launcher?"
						}
						return "Cancel the running downloads and close Plume Launcher? Unfinished downloads can be resumed next time."
					},
					ui.AlertButton{Label: "Keep open"},
					ui.AlertButton{Label: "Stop and close", Destructive: true, OnClick: func() {
						allowClose = true
						stopAllWork(launchService, a)
						win.Close()
					}},
				)
			}),
		})
		win.OnMaximize(func() { a.Post(func() { a.Maximized.Set(true) }) })
		win.OnUnmaximize(func() { a.Post(func() { a.Maximized.Set(false) }) })
		win.OnClose(func(e *mygo.CloseEvent) {
			if !shouldAskBeforeClose(allowClose, busy()) {
				return
			}
			e.PreventDefault()
			askClose.Set(true)
		})
	})
	// StateKey would reopen the last restored size. Force maximized on load;
	// the saved bounds are what unmaximize returns to.
	mygo.App.SetWindowStateStore(openMaximizedStore{})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
	launchService.KillAll()
}

// shouldAskBeforeClose reports whether a close or quit attempt must be
// confirmed first. allowClose is set only by the confirmation dialog's
// destructive button, after work has been stopped.
func shouldAskBeforeClose(allowClose, busy bool) bool {
	return busy && !allowClose
}

const windowStateFile = "window-state.json"

// openMaximizedStore is the StateKey file with maximized forced on load.
type openMaximizedStore struct{}

func (openMaximizedStore) LoadWindowStates() (map[string]mygo.WindowState, error) {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(dir, windowStateFile))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var states map[string]mygo.WindowState
	if err := json.Unmarshal(data, &states); err != nil {
		return nil, nil
	}
	forceMaximized(states)
	return states, nil
}

func (openMaximizedStore) SaveWindowStates(states map[string]mygo.WindowState) error {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(states, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, windowStateFile), data, 0o644)
}

func forceMaximized(states map[string]mygo.WindowState) {
	for key, st := range states {
		st.Maximized = true
		st.FullScreen = false
		states[key] = st
	}
}

// stopAllWork synchronously stops the game, running operations and JDK
// downloads. Used by the confirmation dialog and by session-ending quits
// that cannot be canceled.
func stopAllWork(launch *services.LaunchService, a *appmodel.App) {
	launch.KillAll()
	if a.Home != nil && a.Home.Registry != nil {
		a.Home.Registry.CancelAll()
	}
	if a.System != nil {
		a.System.CancelAllJavaDownloads()
	}
}
