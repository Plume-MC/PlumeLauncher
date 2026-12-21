package appmodel

import (
	"slices"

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
	Store     *ui.Store[Model]
	Home      *services.HomeService
	Instances *instances.Manager
	Selected  *ui.Signal[string]
}

// NewApp builds the model empty; callers fill it from services.
func NewApp() *App {
	return &App{
		Store: ui.NewStore(Model{
			States:    map[string]string{},
			Downloads: map[string]services.DownloadProgressEvent{},
		}),
		Selected: ui.NewSignal(""),
	}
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
