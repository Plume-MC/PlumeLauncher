package appmodel

import (
	"os"
	"slices"
	"strings"

	"plumelauncher/internal/instances"
	"plumelauncher/internal/services"

	"github.com/egoist/mygo/ui"
)

// CreateState is the Create instance dialog state (Fase 6).
type CreateState struct {
	Open            bool
	Name            string
	Loader          string
	Version         string
	LoaderVersion   string
	Versions        []string
	LoaderVersions  []string
	LoadingVersions bool
	LoadingLoaders  bool
	Error           string
	Creating        bool
}

// DetailState is the instance detail sheet state (Fase 6): draft and
// saved settings, rename draft, icon state.
type DetailState struct {
	Open         bool
	ID           string
	Name         string
	RenameDraft  string
	MCVersion    string
	Loader       string
	State        string
	Draft        SettingsDraft
	Saved        SettingsDraft
	Error        string
	Busy         string
	IconBusy     bool
	RenameError  string
	RenameBusy   bool
	RequiredJava int
}

// SettingsDraft mirrors instances.Settings as strings for editing.
type SettingsDraft struct {
	MinRamMB       string
	MaxRamMB       string
	ResolutionW    string
	ResolutionH    string
	JavaPath       string
	JVMArgs        string
	WindowMode     string
	GPUPreference  string
	WrapperCommand string
}

// DeleteState is the delete confirmation AlertDialog state.
type DeleteState struct {
	Open  bool
	ID    string
	Name  string
	Error string
	Busy  bool
}

// InitDialogs creates the dialog signals. Call in NewApp.
func (a *App) InitDialogs() {
	a.CreateOpen = ui.NewSignal(false)
	a.DetailOpen = ui.NewSignal(false)
	a.DeleteOpen = ui.NewSignal(false)
	a.DiscardOpen = ui.NewSignal(false)
	a.Create = ui.NewSignalFunc(CreateState{Loader: "vanilla"}, func(x, y CreateState) bool {
		return x.Open == y.Open && x.Name == y.Name && x.Loader == y.Loader && x.Version == y.Version &&
			x.LoaderVersion == y.LoaderVersion && x.LoadingVersions == y.LoadingVersions && x.LoadingLoaders == y.LoadingLoaders &&
			x.Error == y.Error && x.Creating == y.Creating && slices.Equal(x.Versions, y.Versions) && slices.Equal(x.LoaderVersions, y.LoaderVersions)
	})
	a.Detail = ui.NewSignal(DetailState{})
	a.Delete = ui.NewSignal(DeleteState{})
}

func (a *App) post(fn func()) {
	if a.Post != nil {
		a.Post(fn)
		return
	}
	fn()
}

// OpenCreate resets the form and loads the Minecraft versions for the
// current loader.
func (a *App) OpenCreate() {
	a.Create.Set(CreateState{Open: true, Loader: "vanilla"})
	a.CreateOpen.Set(true)
	a.loadCreateVersions()
}

// CloseCreate hides the dialog.
func (a *App) CloseCreate() {
	a.Create.Update(func(v CreateState) CreateState { v.Open = false; return v })
	a.CreateOpen.Set(false)
}

// SetCreateLoader switches loader and reloads the version list.
func (a *App) SetCreateLoader(loader string) {
	a.Create.Update(func(v CreateState) CreateState {
		v.Loader = loader
		v.Version = ""
		v.Versions = nil
		v.LoaderVersion = ""
		v.LoaderVersions = nil
		v.Error = ""
		return v
	})
	a.loadCreateVersions()
}

// SetCreateVersion selects a game version and, for modded loaders, loads
// the loader versions for it.
func (a *App) SetCreateVersion(version string) {
	a.Create.Update(func(v CreateState) CreateState {
		v.Version = version
		v.LoaderVersion = ""
		v.LoaderVersions = nil
		v.Error = ""
		return v
	})
	a.loadCreateLoaderVersions()
}

func (a *App) loadCreateVersions() {
	if a.Home == nil {
		return
	}
	loader := a.Create.Peek().Loader
	a.Create.Update(func(v CreateState) CreateState { v.LoadingVersions = true; return v })
	go func() {
		versions, err := a.Home.SupportedVersions(loader)
		a.post(func() {
			a.Create.Update(func(v CreateState) CreateState {
				if v.Loader != loader {
					return v
				}
				v.LoadingVersions = false
				if err != nil {
					v.Versions = nil
					v.Version = ""
					v.Error = err.Error()
					return v
				}
				v.Versions = versions
				if len(versions) > 0 {
					v.Version = versions[0]
				}
				return v
			})
			if err == nil {
				a.loadCreateLoaderVersions()
			}
		})
	}()
}

func (a *App) loadCreateLoaderVersions() {
	if a.Home == nil {
		return
	}
	st := a.Create.Peek()
	loader, version := st.Loader, st.Version
	if loader == "vanilla" || version == "" {
		a.Create.Update(func(v CreateState) CreateState { v.LoadingLoaders = false; v.LoaderVersions = nil; return v })
		return
	}
	a.Create.Update(func(v CreateState) CreateState { v.LoadingLoaders = true; return v })
	go func() {
		versions, err := a.Home.LoaderVersions(loader, version)
		a.post(func() {
			a.Create.Update(func(v CreateState) CreateState {
				if v.Loader != loader || v.Version != version {
					return v
				}
				v.LoadingLoaders = false
				if err != nil {
					v.LoaderVersions = nil
					v.LoaderVersion = ""
					v.Error = err.Error()
					return v
				}
				v.LoaderVersions = versions
				if len(versions) > 0 {
					v.LoaderVersion = versions[0]
				} else {
					v.Error = "No " + loader + " loader versions for " + version
				}
				return v
			})
		})
	}()
}

// CreateCanSubmit reports whether the create form is valid.
func CreateCanSubmit(s CreateState) bool {
	return strings.TrimSpace(s.Name) != "" && s.Version != "" && !s.Creating && !s.LoadingVersions &&
		(s.Loader == "vanilla" || (s.LoaderVersion != "" && !s.LoadingLoaders))
}

// SubmitCreate creates the instance and refreshes the list.
func (a *App) SubmitCreate() {
	if a.Home == nil || !CreateCanSubmit(a.Create.Peek()) {
		return
	}
	st := a.Create.Peek()
	a.Create.Update(func(v CreateState) CreateState { v.Creating = true; v.Error = ""; return v })
	go func() {
		_, err := a.Home.CreateInstance(strings.TrimSpace(st.Name), st.Version, st.Loader, st.LoaderVersion)
		a.post(func() {
			a.Create.Update(func(v CreateState) CreateState { v.Creating = false; return v })
			if err != nil {
				a.Create.Update(func(v CreateState) CreateState { v.Error = err.Error(); return v })
				return
			}
			a.CloseCreate()
			a.refresh()
		})
	}()
}

// OpenDetail loads one instance into the detail sheet.
func (a *App) OpenDetail(inst instances.Instance) {
	d := DetailState{
		Open: true, ID: inst.ID, Name: inst.Name, RenameDraft: inst.Name,
		MCVersion: inst.MCVersion, Loader: string(inst.Loader), State: string(inst.State),
		Draft: settingsToDraft(inst.Settings), Saved: settingsToDraft(inst.Settings),
	}
	a.Detail.Set(d)
	a.DetailOpen.Set(true)
	a.ReloadIcon(inst.ID)
	if a.System != nil {
		go func() {
			major := a.System.RequiredJavaMajor(inst.MCVersion)
			a.post(func() {
				a.Detail.Update(func(v DetailState) DetailState {
					if v.ID == inst.ID {
						v.RequiredJava = major
					}
					return v
				})
			})
		}()
	}
}

// AskDiscard opens the discard-unsaved-changes confirmation.
func (a *App) AskDiscard() {
	a.DiscardOpen.Set(true)
}

// CancelDiscard closes the discard confirmation.
func (a *App) CancelDiscard() {
	a.DiscardOpen.Set(false)
}

// DiscardAndClose closes the detail sheet, dropping the draft.
func (a *App) DiscardAndClose() {
	a.DiscardOpen.Set(false)
	a.CloseDetail()
}

// PostUI runs fn on the UI thread via the configured Post hook.
func (a *App) PostUI(fn func()) {
	a.post(fn)
}

// CloseDetail hides the detail sheet.
func (a *App) CloseDetail() {
	a.Detail.Update(func(v DetailState) DetailState { v.Open = false; return v })
	a.DetailOpen.Set(false)
}

// DetailDirty reports whether draft settings differ from saved.
func DetailDirty(d DetailState) bool {
	return d.Draft != d.Saved
}

// UpdateDetailDraft mutates the draft settings.
func (a *App) UpdateDetailDraft(fn func(*SettingsDraft)) {
	a.Detail.Update(func(v DetailState) DetailState { fn(&v.Draft); return v })
}

// SaveDetail persists the draft settings via InstanceService.
func (a *App) SaveDetail() {
	if a.InstancesSvc == nil {
		return
	}
	st := a.Detail.Peek()
	if !DetailDirty(st) {
		return
	}
	id := st.ID
	settings := draftToSettings(st.Draft)
	a.Detail.Update(func(v DetailState) DetailState { v.Busy = "save"; v.Error = ""; return v })
	go func() {
		err := a.InstancesSvc.UpdateInstanceSettings(id, settings)
		a.post(func() {
			a.Detail.Update(func(v DetailState) DetailState {
				v.Busy = ""
				if err != nil {
					v.Error = err.Error()
					return v
				}
				v.Saved = v.Draft
				return v
			})
			if err == nil {
				a.refresh()
			}
		})
	}()
}

// OpenInstanceFolder opens the instance folder in the OS file manager.
func (a *App) OpenInstanceFolder(id string) {
	if a.InstancesSvc == nil {
		return
	}
	go func() {
		err := a.InstancesSvc.OpenInstanceFolder(id)
		a.post(func() {
			if err != nil {
				a.Detail.Update(func(v DetailState) DetailState { v.Error = err.Error(); return v })
			}
		})
	}()
}

// RenameDetail renames the instance from the detail sheet (annex A-3).
func (a *App) RenameDetail() {
	if a.InstancesSvc == nil {
		return
	}
	st := a.Detail.Peek()
	name := strings.TrimSpace(st.RenameDraft)
	if name == "" {
		a.Detail.Update(func(v DetailState) DetailState { v.RenameError = "Enter an instance name."; return v })
		return
	}
	id := st.ID
	a.Detail.Update(func(v DetailState) DetailState { v.RenameBusy = true; v.RenameError = ""; return v })
	go func() {
		err := a.InstancesSvc.RenameInstance(id, name)
		a.post(func() {
			a.Detail.Update(func(v DetailState) DetailState {
				v.RenameBusy = false
				if err != nil {
					v.RenameError = err.Error()
					return v
				}
				v.Name = name
				return v
			})
			if err == nil {
				a.refresh()
			}
		})
	}()
}

// SetIconFromFile loads an image file, stores the square icon and
// refreshes the decoded bitmap (annex A-4).
func (a *App) SetIconFromFile(id, path string) {
	if a.InstancesSvc == nil {
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		a.Detail.Update(func(v DetailState) DetailState {
			v.Error = "The image could not be read. Pick a PNG or JPEG."
			return v
		})
		return
	}
	a.Detail.Update(func(v DetailState) DetailState { v.IconBusy = true; v.Error = ""; return v })
	go func() {
		err := a.InstancesSvc.SetInstanceIcon(id, data)
		a.post(func() {
			a.Detail.Update(func(v DetailState) DetailState { v.IconBusy = false; return v })
			if err != nil {
				a.Detail.Update(func(v DetailState) DetailState { v.Error = err.Error(); return v })
				return
			}
			a.ReloadIcon(id)
			a.refresh()
		})
	}()
}

// ClearIcon removes the custom icon (annex A-4).
func (a *App) ClearIcon(id string) {
	if a.InstancesSvc == nil {
		return
	}
	a.Detail.Update(func(v DetailState) DetailState { v.IconBusy = true; return v })
	go func() {
		err := a.InstancesSvc.ClearInstanceIcon(id)
		a.post(func() {
			a.Detail.Update(func(v DetailState) DetailState { v.IconBusy = false; return v })
			if err != nil {
				a.Detail.Update(func(v DetailState) DetailState { v.Error = err.Error(); return v })
				return
			}
			a.ReloadIcon(id)
			a.refresh()
		})
	}()
}

// ReloadIcon decodes the stored icon into the model's bitmap map.
func (a *App) ReloadIcon(id string) {
	if a.InstancesSvc == nil {
		return
	}
	go func() {
		data, err := a.InstancesSvc.InstanceIconBytes(id)
		a.post(func() {
			var bmp *ui.Bitmap
			if err == nil && len(data) > 0 {
				if b, derr := ui.DecodeBitmap(data); derr == nil {
					bmp = b
				}
			}
			a.Store.Update(func(m *Model) {
				if m.Icons == nil {
					m.Icons = map[string]*ui.Bitmap{}
				}
				if bmp == nil {
					delete(m.Icons, id)
				} else {
					m.Icons[id] = bmp
				}
			})
		})
	}()
}

// RequestDelete opens the delete confirmation for an instance.
func (a *App) RequestDelete(id, name string) {
	a.Delete.Set(DeleteState{Open: true, ID: id, Name: name})
	a.DeleteOpen.Set(true)
}

// CancelDelete closes the delete confirmation.
func (a *App) CancelDelete() {
	a.Delete.Update(func(v DeleteState) DeleteState { v.Open = false; return v })
	a.DeleteOpen.Set(false)
}

// ConfirmDelete deletes the instance and refreshes.
func (a *App) ConfirmDelete() {
	if a.Home == nil {
		return
	}
	st := a.Delete.Peek()
	a.Delete.Update(func(v DeleteState) DeleteState { v.Busy = true; v.Error = ""; return v })
	go func() {
		err := a.Home.DeleteInstance(st.ID)
		a.post(func() {
			a.Delete.Update(func(v DeleteState) DeleteState {
				v.Busy = false
				if err != nil {
					v.Error = err.Error()
					return v
				}
				v.Open = false
				return v
			})
			if err == nil {
				a.DeleteOpen.Set(false)
				a.Detail.Update(func(v DetailState) DetailState { v.Open = false; return v })
				a.DetailOpen.Set(false)
				a.refresh()
				return
			}
			a.DeleteOpen.Set(false)
			a.DeleteOpen.Set(true)
		})
	}()
}

func (a *App) refresh() {
	if a.Home == nil {
		return
	}
	if list, err := a.Home.ListInstances(); err == nil {
		a.SetInstances(list)
	}
}

func settingsToDraft(s instances.Settings) SettingsDraft {
	str := func(p *string) string {
		if p == nil {
			return ""
		}
		return *p
	}
	num := func(p *int) string {
		if p == nil {
			return ""
		}
		return itoa(*p)
	}
	return SettingsDraft{
		MinRamMB: num(s.MinRamMB), MaxRamMB: num(s.MaxRamMB),
		ResolutionW: num(s.ResolutionW), ResolutionH: num(s.ResolutionH),
		JavaPath: str(s.JavaPath), JVMArgs: str(s.JVMArgs),
		WindowMode: str(s.WindowMode), GPUPreference: str(s.GPUPreference),
		WrapperCommand: str(s.WrapperCommand),
	}
}

func draftToSettings(d SettingsDraft) instances.Settings {
	intp := func(v string) *int {
		v = strings.TrimSpace(v)
		if v == "" {
			return nil
		}
		n := 0
		for _, r := range v {
			if r < '0' || r > '9' {
				return nil
			}
			n = n*10 + int(r-'0')
		}
		return &n
	}
	strp := func(v string) *string {
		v = strings.TrimSpace(v)
		if v == "" {
			return nil
		}
		return &v
	}
	return instances.Settings{
		MinRamMB: intp(d.MinRamMB), MaxRamMB: intp(d.MaxRamMB),
		ResolutionW: intp(d.ResolutionW), ResolutionH: intp(d.ResolutionH),
		JavaPath: strp(d.JavaPath), JVMArgs: strp(d.JVMArgs),
		WindowMode: strp(d.WindowMode), GPUPreference: strp(d.GPUPreference),
		WrapperCommand: strp(d.WrapperCommand),
	}
}

var _ = services.Event{}
