package appmodel

import (
	"slices"
	"strings"

	"plumelauncher/internal/instances"
	"plumelauncher/internal/services"

	"github.com/egoist/mygo/ui"
)

// Model owns shared state outside views: instance list, per-instance
// state/download maps, and the redacted log buffer.
type Model struct {
	Instances    []instances.Instance
	States       map[string]string
	Downloads    map[string]services.DownloadProgressEvent
	Logs         []services.LogLineEvent
	JavaProgress *services.JavaDownloadProgressEvent
}

// App owns the store and the backend services the shell composes.
type App struct {
	Store        *ui.Store[Model]
	Home         *services.HomeService
	Instances    *instances.Manager
	Selected     *ui.Signal[string]
	View         *ui.Signal[ViewState]
	Query        *ui.Signal[string]
	LoaderFilter *ui.Signal[string]
	Sort         *ui.Signal[string]
	Filtered     *ui.Memo[[]instances.Instance]
}

// NewApp builds the model empty; callers fill it from services.
func NewApp() *App {
	a := &App{
		Store: ui.NewStore(Model{
			States:    map[string]string{},
			Downloads: map[string]services.DownloadProgressEvent{},
		}),
		Selected: ui.NewSignal(""),
	}
	a.InitLibrary()
	return a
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
	a.Store.Update(func(m *Model) {
		m.Instances = sorted
		for _, inst := range sorted {
			if _, ok := m.States[inst.ID]; !ok {
				m.States[inst.ID] = string(inst.State)
			}
		}
	})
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
			}
		case services.EventLaunchState:
			if p, ok := ev.Data.(services.LaunchStateEvent); ok {
				if p.State != "" {
					m.States[p.InstanceID] = p.State
				}
			}
		case services.EventLogLine:
			if p, ok := ev.Data.(services.LogLineEvent); ok {
				m.Logs = append(m.Logs, p)
				if len(m.Logs) > 500 {
					m.Logs = m.Logs[len(m.Logs)-500:]
				}
			}
		case services.EventJavaDownloadProgress:
			if p, ok := ev.Data.(services.JavaDownloadProgressEvent); ok {
				cp := p
				m.JavaProgress = &cp
			}
		}
	})
}

// ViewState is the library's read-only presentation state (Fase 4):
// search, loader filter, sort. Kept in the model so the view only binds it.
type ViewState struct {
	Search       string
	LoaderFilter string // "" = all
	Sort         string // "newest" | "oldest" | "name"
}

// InitLibrary wires the derived filtered list. Call once from NewApp.
func (a *App) InitLibrary() {
	a.View = ui.NewSignal(ViewState{Sort: "newest"})
	a.Query = ui.NewSignal("")
	a.LoaderFilter = ui.NewSignal("")
	a.Sort = ui.NewSignal("newest")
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
