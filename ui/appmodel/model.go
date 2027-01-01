package appmodel

import (
	"slices"
	"strings"
	"sync"
	"time"

	"plumelauncher/internal/instances"
	"plumelauncher/internal/services"

	"github.com/egoist/mygo/ui"
)

// Model owns shared state outside views: instance list, per-instance
// state/download maps, and the redacted log buffer.
type Model struct {
	Instances     []instances.Instance
	States        map[string]string
	Downloads     map[string]services.DownloadProgressEvent
	Logs          []services.LogLineEvent
	LogSeq        int
	Icons         map[string]*ui.Bitmap
	JavaProgress  *services.JavaDownloadProgressEvent
	JavaDownloads map[int]services.JavaDownloadProgressEvent
	Accounts      []services.Account
}

// App owns the store and the backend services the shell composes.
type App struct {
	Store                 *ui.Store[Model]
	Home                  *services.HomeService
	Instances             *instances.Manager
	Selected              *ui.Signal[string]
	View                  *ui.Signal[ViewState]
	Query                 *ui.Signal[string]
	LoaderFilter          *ui.Signal[string]
	Sort                  *ui.Signal[string]
	Filtered              *ui.Memo[[]instances.Instance]
	FeaturedID            *ui.Memo[string]
	Shelf                 *ui.Memo[[]instances.Instance]
	Activity              *ui.Signal[Activity]
	Create                *ui.Signal[CreateState]
	Detail                *ui.Signal[DetailState]
	Delete                *ui.Signal[DeleteState]
	CreateOpen            *ui.Signal[bool]
	DetailOpen            *ui.Signal[bool]
	DeleteOpen            *ui.Signal[bool]
	DiscardOpen           *ui.Signal[bool]
	System                *services.SystemService
	Presence              *services.PresenceService
	Accounts              *services.AccountService
	Skins                 *services.SkinService
	Skin                  *ui.Signal[SkinState]
	SkinOpen              *ui.Signal[bool]
	InstancesSvc          *services.InstanceService
	ContentSvc            *services.ContentService
	Content               *ui.Signal[ContentState]
	ContentConfirmOpen    *ui.Signal[bool]
	ScreenshotPreviewOpen *ui.Signal[bool]
	Modrinth              *ui.Signal[ModrinthState]
	ModrinthOpen          *ui.Signal[bool]
	PackInstall           *ui.Signal[PackInstallState]
	Import                *ui.Signal[ImportState]
	ImportOpen            *ui.Signal[bool]
	ImportJob             *ui.Signal[ImportJobState]
	Export                *ui.Signal[ExportState]
	ExportOpen            *ui.Signal[bool]
	modrinthIcons         map[string]*ui.Bitmap
	modrinthIconsMu       sync.Mutex
	Post                  func(func())
	WriteClipboardImage   func([]byte) error
	ApplyTheme            func(setting string)
	ApplyMotion           func(mode string)
	Maximized             *ui.Signal[bool]
	MinimizeWindow        func()
	ToggleMaximizeWindow  func()
	CloseWindow           func()
	RendererActive        string
	After                 func(d time.Duration, fn func()) func()
	Settings              *ui.Signal[SettingsState]
	SettingsOpen          *ui.Signal[bool]
	SettingsDiscardOpen   *ui.Signal[bool]
	JavaDeleteOpen        *ui.Signal[bool]
	Setup                 *ui.Signal[SetupState]
	AccountsState         *ui.Signal[AccountState]
	AccountsOpen          *ui.Signal[bool]
	RemoveOpen            *ui.Signal[bool]
	deviceGen             int
	deviceGenCancel       func()
	contentCancel         func()
	transferCancel        func()
	transferBusy          bool
	browserLoginGen       int
	browserLoginCancel    func()
}

// NewApp builds the model empty; callers fill it from services.
func NewApp() *App {
	a := &App{
		Store: ui.NewStore(Model{
			States:    map[string]string{},
			Downloads: map[string]services.DownloadProgressEvent{},
		}),
		Selected:  ui.NewSignal(""),
		Maximized: ui.NewSignal(true),
	}
	a.InitLibrary()
	a.InitActivity()
	a.InitDialogs()
	a.InitContent()
	a.InitTransfer()
	a.InitSettings()
	a.InitAccounts()
	a.InitSkin()
	return a
}

// Featured returns the spotlight instance: the rail pick (Selected)
// when it is in the filtered list, else the auto spot by
// featuredBand, mirroring app-rust shelf().
func (a *App) Featured() (instances.Instance, bool) {
	id := a.FeaturedID.Get()
	if id == "" {
		return instances.Instance{}, false
	}
	for _, inst := range a.Filtered.Get() {
		if inst.ID == id {
			return inst, true
		}
	}
	return instances.Instance{}, false
}

func featuredBand(st string, inst instances.Instance) int {
	switch st {
	case "running":
		return 4
	case "planning", "downloading", "verifying":
		return 3
	}
	if inst.LastPlayedAt != nil {
		return 2
	}
	switch st {
	case "ready", "stopped", "crashed":
		return 1
	}
	return 0
}

// InstancesMemo is the list as a memo, for GridView (a ListValue).
func (a *App) InstancesMemo() *ui.Memo[[]instances.Instance] {
	return a.Store.SelectFunc(func(m *Model) []instances.Instance { return m.Instances }, slices.Equal)
}

// Count is a memo of the instance count for bindings.
func (a *App) Count() *ui.Memo[int] {
	return a.Store.SelectFunc(func(m *Model) int { return len(m.Instances) }, func(x, y int) bool { return x == y })
}

// SetInstances replaces the list (sorted by name, like the shell shows).
func (a *App) SetInstances(list []instances.Instance) {
	sorted := slices.Clone(list)
	slices.SortFunc(sorted, func(x, y instances.Instance) int {
		if x.Name < y.Name {
			return -1
		}
		if x.Name > y.Name {
			return 1
		}
		return 0
	})
	withIcons := make([]instances.Instance, len(sorted))
	copy(withIcons, sorted)
	a.Store.Update(func(m *Model) {
		m.Instances = withIcons
		for _, inst := range withIcons {
			if _, ok := m.States[inst.ID]; !ok {
				m.States[inst.ID] = string(inst.State)
			}
		}
	})
	a.loadStoredIcons(withIcons)
	a.RefreshPackIcons(withIcons)
}

// StateOf reads one instance state from the store snapshot.
func (a *App) StateOf(id string) string {
	return a.Store.Peek().States[id]
}

// Apply folds one seam event into the store. Unknown names are ignored.
func (a *App) Apply(ev services.Event) {
	a.Store.Update(func(m *Model) {
		switch ev.Name {
		case services.EventInstanceState:
			if p, ok := ev.Data.(services.InstanceStateEvent); ok {
				m.States[p.InstanceID] = p.NewState
				for i := range m.Instances {
					if m.Instances[i].ID == p.InstanceID {
						m.Instances[i].State = instances.InstanceState(p.NewState)
					}
				}
			}
		case services.EventDownloadProgress:
			if p, ok := ev.Data.(services.DownloadProgressEvent); ok {
				m.Downloads[p.InstanceID] = p
				cp := p
				a.Activity.Update(func(v Activity) Activity {
					// Terminal events (completed/cancelled) clear the card so
					// a stale Cancel button never lingers.
					if activeDownload(p.Status) || p.Status == "failed" {
						v.Download = &cp
					} else if v.Download != nil && v.Download.InstanceID == p.InstanceID {
						v.Download = nil
					}
					nudgeActivity(&v, p.Status == "failed")
					return v
				})
			}
		case services.EventLaunchState:
			if p, ok := ev.Data.(services.LaunchStateEvent); ok {
				if p.State != "" {
					m.States[p.InstanceID] = p.State
				}
				cp := p
				a.Activity.Update(func(v Activity) Activity {
					if activeLaunch(p.State) || p.State == "failed" || p.State == "crashed" {
						v.Launch = &cp
					} else if v.Launch != nil && v.Launch.InstanceID == p.InstanceID {
						v.Launch = nil
					}
					nudgeActivity(&v, p.State == "failed" || p.State == "crashed")
					return v
				})
			}
		case services.EventLogLine:
			if p, ok := ev.Data.(services.LogLineEvent); ok {
				m.LogSeq++
				m.Logs = append(m.Logs, p)
				if len(m.Logs) > 500 {
					m.Logs = m.Logs[len(m.Logs)-500:]
				}
			}
		case services.EventJavaDownloadProgress:
			if p, ok := ev.Data.(services.JavaDownloadProgressEvent); ok {
				cp := p
				m.JavaProgress = &cp
				if m.JavaDownloads == nil {
					m.JavaDownloads = map[int]services.JavaDownloadProgressEvent{}
				}
				m.JavaDownloads[p.Major] = p
				a.Activity.Update(func(v Activity) Activity {
					nudgeActivity(&v, p.Status == "failed")
					return v
				})
			}
		}
	})
}

// ViewState is the library's read-only presentation state (Fase 4):
// search, loader filter, sort. Kept in the model so the view only binds it.
type ViewState struct {
	Search       string
	LoaderFilter string // "" = all
	Sort         string // "newest" | "oldest" | "name" | "recent"
}

// InitLibrary wires the derived filtered list. Call once from NewApp.
func (a *App) InitLibrary() {
	a.View = ui.NewSignal(ViewState{Sort: "recent"})
	a.Query = ui.NewSignal("")
	a.LoaderFilter = ui.NewSignal("")
	a.Sort = ui.NewSignal("recent")
	a.Filtered = ui.NewMemoFunc(func() []instances.Instance {
		m := a.Store.Get()
		v := ViewState{Search: a.Query.Get(), LoaderFilter: a.LoaderFilter.Get(), Sort: a.Sort.Get()}
		out := make([]instances.Instance, 0, len(m.Instances))
		for _, inst := range m.Instances {
			if v.LoaderFilter != "" && string(inst.Loader) != v.LoaderFilter {
				continue
			}
			if v.Search != "" && !strings.Contains(strings.ToLower(inst.Name), strings.ToLower(v.Search)) {
				continue
			}
			out = append(out, inst)
		}
		slices.SortFunc(out, func(x, y instances.Instance) int {
			switch v.Sort {
			case "recent":
				// Recently played first (A-2); never-played last, ties
				// break on the newer CreatedAt.
				switch {
				case x.LastPlayedAt == nil && y.LastPlayedAt == nil:
					return y.CreatedAt.Compare(x.CreatedAt)
				case x.LastPlayedAt == nil:
					return 1
				case y.LastPlayedAt == nil:
					return -1
				}
				if c := y.LastPlayedAt.Compare(*x.LastPlayedAt); c != 0 {
					return c
				}
				return y.CreatedAt.Compare(x.CreatedAt)
			case "oldest":
				return x.CreatedAt.Compare(y.CreatedAt)
			case "name":
				return strings.Compare(strings.ToLower(x.Name), strings.ToLower(y.Name))
			default:
				return y.CreatedAt.Compare(x.CreatedAt)
			}
		})
		return out
	}, slices.Equal)
	// FeaturedID: rail pick when visible, else auto spotlight by
	// band then last-played (ties go to the later entry, like Rust
	// max_by_key).
	a.FeaturedID = ui.NewMemoFunc(func() string {
		list := a.Filtered.Get()
		if len(list) == 0 {
			return ""
		}
		pick := a.Selected.Get()
		for _, inst := range list {
			if inst.ID == pick {
				return pick
			}
		}
		m := a.Store.Get()
		best, bestBand := "", -1
		var bestLast time.Time
		for _, inst := range list {
			st := m.States[inst.ID]
			if st == "" {
				st = string(inst.State)
			}
			band := featuredBand(st, inst)
			var last time.Time
			if inst.LastPlayedAt != nil {
				last = *inst.LastPlayedAt
			}
			if band > bestBand || (band == bestBand && !last.Before(bestLast)) {
				best, bestBand, bestLast = inst.ID, band, last
			}
		}
		return best
	}, func(x, y string) bool { return x == y })
	// Shelf is the grid list: filtered minus the featured instance.
	a.Shelf = ui.NewMemoFunc(func() []instances.Instance {
		list := a.Filtered.Get()
		fid := a.FeaturedID.Get()
		out := make([]instances.Instance, 0, len(list))
		for _, inst := range list {
			if inst.ID != fid {
				out = append(out, inst)
			}
		}
		return out
	}, slices.Equal)
}

// SetView applies a change to the library view state.
func (a *App) SetView(fn func(*ViewState)) {
	a.View.Update(func(v ViewState) ViewState { fn(&v); return v })
	v := a.View.Peek()
	a.Query.Set(v.Search)
	a.LoaderFilter.Set(v.LoaderFilter)
	a.Sort.Set(v.Sort)
}

// LiveStatus mirrors the React context strip wording for the current
// download/launch event (empty when idle).
func LiveStatus(m Model) string {
	for _, d := range m.Downloads {
		switch d.Status {
		case "downloading":
			return "Downloading " + itoa(d.FileProgress) + "/" + itoa(d.TotalFiles)
		case "repairing":
			return "Repairing instance"
		case "verifying":
			return "Finalizing install"
		case "cancelled":
			return "Download cancelled"
		case "failed":
			return "Download failed"
		}
	}
	return ""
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

// Activity is the actions panel state: busy instance id, download and
// launch event snapshots, active panel/tab. Owned by the model so the
// panel and cards bind it (Fase 5).
type Activity struct {
	BusyID    string
	Download  *services.DownloadProgressEvent
	Launch    *services.LaunchStateEvent
	PanelOpen bool
	Dismissed bool // user closed the panel; quiet events must not reopen it
	Tab       int  // 0 console, 1 downloads
	Following bool
}

// InitActivity adds the activity state to the model. Call in NewApp.
func (a *App) InitActivity() {
	a.Activity = ui.NewSignal(Activity{Following: true})
}

// SetActivity mutates the activity state.
func (a *App) SetActivity(fn func(*Activity)) {
	a.Activity.Update(func(v Activity) Activity { fn(&v); return v })
}

// nudgeActivity opens the panel for quiet progress only when the user has
// not dismissed it. Errors always bring the panel back.
func nudgeActivity(v *Activity, important bool) {
	if important || !v.Dismissed {
		v.PanelOpen = true
		if important {
			v.Dismissed = false
		}
	}
}

// CloseActivityPanel hides the panel and remembers the user's choice.
func (a *App) CloseActivityPanel() {
	a.SetActivity(func(v *Activity) { v.PanelOpen = false; v.Dismissed = true })
}

// ToggleActivityPanel opens or closes the panel from the top bar.
func (a *App) ToggleActivityPanel() {
	a.SetActivity(func(v *Activity) {
		v.PanelOpen = !v.PanelOpen
		v.Dismissed = !v.PanelOpen
	})
}

// ClearLogs empties the console and resets key sequencing so the next run
// starts from a clean, stable list.
func (a *App) ClearLogs() {
	a.Store.Update(func(m *Model) {
		m.Logs = nil
		m.LogSeq = 0
	})
}

// ActivityCount counts instance downloads, launches, and active Java
// downloads for the top-bar badge.
func (a *App) ActivityCount() int {
	act := a.Activity.Get()
	n := 0
	if d := act.Download; d != nil && activeDownload(d.Status) {
		n++
	}
	if l := act.Launch; l != nil && activeLaunch(l.State) {
		n++
	}
	for _, jp := range a.Store.Get().JavaDownloads {
		if activeJavaDownload(jp.Status) {
			n++
		}
	}
	if a.PackInstall != nil && a.PackInstall.Get().Active {
		n++
	}
	if a.ImportJob != nil && a.ImportJob.Get().Active {
		n++
	}
	return n
}

// activeJavaDownload reports whether a JDK download is still in flight.
func activeJavaDownload(status string) bool {
	return status == "downloading" || status == "extracting" || status == "verifying"
}

// activeDownload reports whether a download is in a running state.
func activeDownload(status string) bool {
	return status == "downloading" || status == "repairing" || status == "verifying"
}

// activeLaunch reports whether a launch is in a running state.
func activeLaunch(state string) bool {
	return state == "preparing" || state == "running" || state == "stopping"
}

// LogsMemo returns the console log lines with stable keys for ui.List.
func (a *App) LogsMemo() *ui.Memo[[]LogLine] {
	return a.Store.SelectFunc(func(m *Model) []LogLine {
		out := make([]LogLine, len(m.Logs))
		base := m.LogSeq - len(m.Logs)
		for i, l := range m.Logs {
			out[i] = LogLine{ID: base + i, Message: l.Message, Level: l.Level}
		}
		return out
	}, func(x, y []LogLine) bool { return slices.Equal(x, y) })
}

// LogLine is a keyed console line for the virtualized list.
type LogLine struct {
	ID      int
	Message string
	Level   string
}
