package appmodel

import (
	"context"
	"path/filepath"
	"slices"
	"strings"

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
	Worlds     []content.World
	Backups    []string
	// Pending confirmation for a destructive content action.
	PendingAction  string
	PendingKind    string
	PendingName    string
	PendingWorld   string
	PendingTitle   string
	PendingMessage string
}

func contentStatesEqual(x, y ContentState) bool {
	return x.InstanceID == y.InstanceID && x.Tab == y.Tab && x.Loading == y.Loading &&
		x.Busy == y.Busy && x.Error == y.Error &&
		slices.Equal(x.Entries, y.Entries) && slices.Equal(x.Datapacks, y.Datapacks) &&
		slices.Equal(x.Worlds, y.Worlds) && slices.Equal(x.Backups, y.Backups) &&
		x.PendingAction == y.PendingAction && x.PendingKind == y.PendingKind &&
		x.PendingName == y.PendingName && x.PendingWorld == y.PendingWorld &&
		x.PendingTitle == y.PendingTitle && x.PendingMessage == y.PendingMessage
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
		worlds, errWorlds := svc.ListWorlds(instanceID)
		backups, errBackups := svc.ListWorldBackups(instanceID)

		entries := append(append(mods, packs...), shaders...)
		if entries == nil {
			entries = []content.Entry{}
		}
		if datapacks == nil {
			datapacks = []content.Entry{}
		}
		if worlds == nil {
			worlds = []content.World{}
		}
		if backups == nil {
			backups = []string{}
		}
		errText := ""
		for _, err := range []error{errMods, errPacks, errShaders, errDatapacks, errWorlds, errBackups} {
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
					v.Worlds = worlds
					v.Backups = backups
				}
				return v
			})
		})
	}()
}

func (a *App) runContentOp(op func() error) {
	a.runContentOpCtx(func(context.Context) error { return op() })
}

func (a *App) runContentOpCtx(op func(ctx context.Context) error) {
	if a.Content == nil || a.ContentSvc == nil {
		return
	}
	id := a.Content.Peek().InstanceID
	a.Content.Update(func(v ContentState) ContentState { v.Busy = true; v.Error = ""; return v })
	ctx, cancel := context.WithCancel(context.Background())
	a.contentCancel = cancel
	go func() {
		err := op(ctx)
		cancel()
		a.post(func() {
			a.contentCancel = nil
			if err != nil {
				a.Content.Update(func(v ContentState) ContentState {
					v.Busy = false
					v.Error = err.Error()
					return v
				})
				return
			}
			a.LoadContent(id)
		})
	}()
}

// CancelContentOp cancels the running content operation, if any.
func (a *App) CancelContentOp() {
	if a.contentCancel != nil {
		a.contentCancel()
	}
}

func entryByFileName(entries []content.Entry, kind, name string) (content.Entry, bool) {
	for _, e := range entries {
		if string(e.Kind) == kind && (e.FileName == name || e.Name == name) {
			return e, true
		}
	}
	return content.Entry{}, false
}

// ToggleContent enables or disables one mod/resource pack/shader pack.
func (a *App) ToggleContent(kind, name string) {
	if a.Content == nil {
		return
	}
	st := a.Content.Peek()
	entry, ok := entryByFileName(st.Entries, kind, name)
	if !ok {
		return
	}
	id := st.InstanceID
	target := !entry.Enabled
	a.runContentOp(func() error {
		return a.ContentSvc.SetContentEnabled(id, kind, entry.FileName, target)
	})
}

// ToggleDatapack enables or disables one datapack.
func (a *App) ToggleDatapack(world, name string) {
	if a.Content == nil {
		return
	}
	st := a.Content.Peek()
	var found *content.Entry
	for i := range st.Datapacks {
		e := st.Datapacks[i]
		if e.World == world && (e.FileName == name || e.Name == name) {
			found = &e
			break
		}
	}
	if found == nil {
		return
	}
	id := st.InstanceID
	target := !found.Enabled
	fileName := found.FileName
	a.runContentOp(func() error {
		return a.ContentSvc.SetDatapackEnabled(id, world, fileName, target)
	})
}

// RequestRemoveContent asks for confirmation before removing a content file.
func (a *App) RequestRemoveContent(kind, name string) {
	if a.Content == nil || a.ContentConfirmOpen == nil {
		return
	}
	title := name
	if e, ok := entryByFileName(a.Content.Peek().Entries, kind, name); ok {
		title = e.Name
	}
	a.Content.Update(func(v ContentState) ContentState {
		v.PendingAction = "remove-content"
		v.PendingKind = kind
		v.PendingName = name
		v.PendingWorld = ""
		v.PendingTitle = "Remove content?"
		v.PendingMessage = "This permanently removes " + title + " from this instance."
		return v
	})
	a.ContentConfirmOpen.Set(true)
}

// RequestRemoveDatapack asks for confirmation before removing a datapack.
func (a *App) RequestRemoveDatapack(world, name string) {
	if a.Content == nil || a.ContentConfirmOpen == nil {
		return
	}
	a.Content.Update(func(v ContentState) ContentState {
		v.PendingAction = "remove-datapack"
		v.PendingKind = "datapack"
		v.PendingName = name
		v.PendingWorld = world
		v.PendingTitle = "Remove datapack?"
		v.PendingMessage = "This permanently removes " + name + " from world " + world + "."
		return v
	})
	a.ContentConfirmOpen.Set(true)
}

// CancelContentConfirm closes the confirmation without changing anything.
func (a *App) CancelContentConfirm() {
	if a.ContentConfirmOpen != nil {
		a.ContentConfirmOpen.Set(false)
	}
	if a.Content != nil {
		a.Content.Update(func(v ContentState) ContentState {
			v.PendingAction = ""
			v.PendingKind = ""
			v.PendingName = ""
			v.PendingWorld = ""
			return v
		})
	}
}

// ConfirmContentAction runs the pending destructive action, if any.
func (a *App) ConfirmContentAction() {
	if a.Content == nil {
		return
	}
	st := a.Content.Peek()
	if a.ContentConfirmOpen != nil {
		a.ContentConfirmOpen.Set(false)
	}
	action, kind, name, world := st.PendingAction, st.PendingKind, st.PendingName, st.PendingWorld
	a.Content.Update(func(v ContentState) ContentState {
		v.PendingAction = ""
		v.PendingKind = ""
		v.PendingName = ""
		v.PendingWorld = ""
		return v
	})
	id := st.InstanceID
	switch action {
	case "remove-content":
		a.runContentOp(func() error { return a.ContentSvc.RemoveContent(id, kind, name) })
	case "remove-datapack":
		a.runContentOp(func() error { return a.ContentSvc.RemoveDatapack(id, world, name) })
	case "delete-world":
		a.runContentOpCtx(func(ctx context.Context) error {
			_, err := a.ContentSvc.DeleteWorld(ctx, id, name)
			return err
		})
	}
}

// BackupWorld backs up one world in the background.
func (a *App) BackupWorld(name string) {
	if a.Content == nil {
		return
	}
	id := a.Content.Peek().InstanceID
	a.runContentOpCtx(func(ctx context.Context) error {
		_, err := a.ContentSvc.BackupWorld(ctx, id, name)
		return err
	})
}

// RestoreWorld restores one backup archive as a world.
func (a *App) RestoreWorld(archive string) {
	if a.Content == nil {
		return
	}
	id := a.Content.Peek().InstanceID
	a.runContentOpCtx(func(ctx context.Context) error {
		_, err := a.ContentSvc.RestoreWorld(ctx, id, archive)
		return err
	})
}

// ImportWorld imports a world from a picked zip file or folder path.
func (a *App) ImportWorld(sourcePath string) {
	if a.Content == nil {
		return
	}
	id := a.Content.Peek().InstanceID
	target := filepath.Base(sourcePath)
	target = strings.TrimSuffix(target, filepath.Ext(target))
	a.runContentOpCtx(func(ctx context.Context) error {
		_, err := a.ContentSvc.ImportWorld(ctx, id, sourcePath, target)
		return err
	})
}

// RequestDeleteWorld asks for confirmation before deleting a world. The
// delete itself backs the world up first (see ContentService.DeleteWorld).
func (a *App) RequestDeleteWorld(name string) {
	if a.Content == nil || a.ContentConfirmOpen == nil {
		return
	}
	a.Content.Update(func(v ContentState) ContentState {
		v.PendingAction = "delete-world"
		v.PendingKind = "world"
		v.PendingName = name
		v.PendingWorld = ""
		v.PendingTitle = "Delete world?"
		v.PendingMessage = "This backs up " + name + " and then permanently removes it from this instance."
		return v
	})
	a.ContentConfirmOpen.Set(true)
}
