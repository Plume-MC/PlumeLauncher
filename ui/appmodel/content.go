package appmodel

import (
	"slices"

	"plumelauncher/internal/content"

	"github.com/egoist/mygo/ui"
)

// Content tab identifiers used by the instance detail content manager.
const (
	ContentTabMods          = "mods"
	ContentTabResourcePacks = "resourcepacks"
	ContentTabShaderPacks   = "shaderpacks"
	ContentTabDatapacks     = "datapacks"
	ContentTabWorlds        = "worlds"
	ContentTabServers       = "servers"
	ContentTabScreenshots   = "screenshots"
)

// ContentState is the local content manager state for one instance detail.
type ContentState struct {
	InstanceID string
	Tab        string
	Loading    bool
	Busy       bool
	Error      string
	Entries    []content.Entry
	Datapacks  []content.Entry
}

func contentStatesEqual(x, y ContentState) bool {
	return x.InstanceID == y.InstanceID && x.Tab == y.Tab && x.Loading == y.Loading &&
		x.Busy == y.Busy && x.Error == y.Error &&
		slices.Equal(x.Entries, y.Entries) && slices.Equal(x.Datapacks, y.Datapacks)
}

// InitContent creates the content signals. Call in NewApp.
func (a *App) InitContent() {
	a.Content = ui.NewSignalFunc(ContentState{Tab: ContentTabMods}, contentStatesEqual)
	a.ContentConfirmOpen = ui.NewSignal(false)
}

func validContentTab(tab string) bool {
	switch tab {
	case ContentTabMods, ContentTabResourcePacks, ContentTabShaderPacks,
		ContentTabDatapacks, ContentTabWorlds, ContentTabServers, ContentTabScreenshots:
		return true
	}
	return false
}

// SetContentTab switches the visible content category.
func (a *App) SetContentTab(tab string) {
	if a.Content == nil || !validContentTab(tab) {
		return
	}
	a.Content.Update(func(v ContentState) ContentState { v.Tab = tab; return v })
}

// LoadContent (re)loads the local content lists for one instance. It is a
// no-op when no content service is wired (headless tests, early startup).
func (a *App) LoadContent(instanceID string) {
	if a.Content == nil || instanceID == "" {
		return
	}
	prev := a.Content.Peek()
	tab := prev.Tab
	if prev.InstanceID != instanceID || !validContentTab(tab) {
		tab = ContentTabMods
	}
	if a.ContentSvc == nil {
		if prev.InstanceID == instanceID {
			a.Content.Update(func(v ContentState) ContentState { v.Loading = false; return v })
		} else {
			a.Content.Set(ContentState{InstanceID: instanceID, Tab: tab})
		}
		return
	}
	a.Content.Set(ContentState{InstanceID: instanceID, Tab: tab, Loading: true})
	svc := a.ContentSvc
	go func() {
		mods, errMods := svc.ListContent(instanceID, "mod")
		packs, errPacks := svc.ListContent(instanceID, "resourcepack")
		shaders, errShaders := svc.ListContent(instanceID, "shaderpack")
		datapacks, errDatapacks := svc.ListDatapacks(instanceID)

		entries := append(append(mods, packs...), shaders...)
		if entries == nil {
			entries = []content.Entry{}
		}
		if datapacks == nil {
			datapacks = []content.Entry{}
		}
		errText := ""
		for _, err := range []error{errMods, errPacks, errShaders, errDatapacks} {
			if err != nil {
				errText = err.Error()
				break
			}
		}
		a.post(func() {
			a.Content.Update(func(v ContentState) ContentState {
				if v.InstanceID == instanceID {
					v.Loading = false
					v.Error = errText
					v.Entries = entries
					v.Datapacks = datapacks
				}
				return v
			})
		})
	}()
}
