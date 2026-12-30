package appmodel

import (
	"context"
	"path/filepath"
	"slices"
	"strings"

	"plumelauncher/internal/content"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// Content tab identifiers used by the instance detail content manager.
const (
	ContentTabSettings      = "settings"
	ContentTabMods          = "mods"
	ContentTabResourcePacks = "resourcepacks"
	ContentTabShaderPacks   = "shaderpacks"
	ContentTabDatapacks     = "datapacks"
	ContentTabWorlds        = "worlds"
	ContentTabServers       = "servers"
	ContentTabScreenshots   = "screenshots"
)

// ContentPageSize is the fixed number of rows per page in content lists
// and in the Modrinth browser.
const ContentPageSize = 25

// PageCount returns the number of pages for total items (at least 1).
func PageCount(total int) int {
	if total <= 0 {
		return 1
	}
	return (total + ContentPageSize - 1) / ContentPageSize
}

// ClampPage returns page constrained to [1, PageCount(total)].
func ClampPage(page, total int) int {
	pages := PageCount(total)
	if page < 1 {
		return 1
	}
	if page > pages {
		return pages
	}
	return page
}

// PageSlice returns page (1-based) of items and the clamped page number.
func PageSlice[T any](items []T, page int) ([]T, int) {
	page = ClampPage(page, len(items))
	start := (page - 1) * ContentPageSize
	end := start + ContentPageSize
	if start >= len(items) {
		return nil, page
	}
	if end > len(items) {
		end = len(items)
	}
	return items[start:end], page
}

// ContentState is the local content manager state for one instance detail.
type ContentState struct {
	InstanceID string
	Tab        string
	// Page is the 1-based page of the current tab's list.
	Page        int
	Loading     bool
	Busy        bool
	Error       string
	Entries     []content.Entry
	Datapacks   []content.Entry
	Worlds      []content.World
	Backups     []string
	Servers     []content.ServerEntry
	Screenshots []content.Screenshot
	// ScreenshotImages holds decoded thumbnails by screenshot name.
	ScreenshotImages map[string]*ui.Bitmap
	// ScreenshotPreview is the screenshot open in the full preview dialog.
	ScreenshotPreview        string
	ScreenshotPreviewImage   *ui.Bitmap
	ScreenshotPreviewLoading bool
	ScreenshotPreviewError   string
	ScreenshotPreviewBusy    bool
	ScreenshotPreviewNotice  string
	ScreenshotPreviewSeq     int
	// ServerNameDraft and ServerAddressDraft are the server form fields;
	// EditingServer is the list index being edited, or -1 for none.
	ServerNameDraft    string
	ServerAddressDraft string
	EditingServer      int
	// Pending confirmation for a destructive content action.
	PendingAction  string
	PendingKind    string
	PendingName    string
	PendingWorld   string
	PendingTitle   string
	PendingMessage string
	PendingIndex   int
}

func bitmapsEqual(x, y map[string]*ui.Bitmap) bool {
	if len(x) != len(y) {
		return false
	}
	for k, v := range x {
		if y[k] != v {
			return false
		}
	}
	return true
}

func contentStatesEqual(x, y ContentState) bool {
	return x.InstanceID == y.InstanceID && x.Tab == y.Tab && x.Page == y.Page && x.Loading == y.Loading &&
		x.Busy == y.Busy && x.Error == y.Error &&
		x.ScreenshotPreview == y.ScreenshotPreview && x.ScreenshotPreviewImage == y.ScreenshotPreviewImage &&
		x.ScreenshotPreviewLoading == y.ScreenshotPreviewLoading && x.ScreenshotPreviewError == y.ScreenshotPreviewError &&
		x.ScreenshotPreviewBusy == y.ScreenshotPreviewBusy && x.ScreenshotPreviewNotice == y.ScreenshotPreviewNotice &&
		x.ScreenshotPreviewSeq == y.ScreenshotPreviewSeq &&
		slices.Equal(x.Entries, y.Entries) && slices.Equal(x.Datapacks, y.Datapacks) &&
		slices.Equal(x.Worlds, y.Worlds) && slices.Equal(x.Backups, y.Backups) &&
		slices.Equal(x.Servers, y.Servers) && slices.Equal(x.Screenshots, y.Screenshots) &&
		bitmapsEqual(x.ScreenshotImages, y.ScreenshotImages) &&
		x.ServerNameDraft == y.ServerNameDraft &&
		x.ServerAddressDraft == y.ServerAddressDraft && x.EditingServer == y.EditingServer &&
		x.PendingIndex == y.PendingIndex &&
		x.PendingAction == y.PendingAction && x.PendingKind == y.PendingKind &&
		x.PendingName == y.PendingName && x.PendingWorld == y.PendingWorld &&
		x.PendingTitle == y.PendingTitle && x.PendingMessage == y.PendingMessage
}

// InitContent creates the content signals. Call in NewApp.
func (a *App) InitContent() {
	a.Content = ui.NewSignalFunc(ContentState{Tab: ContentTabSettings, Page: 1, EditingServer: -1, PendingIndex: -1}, contentStatesEqual)
	a.ContentConfirmOpen = ui.NewSignal(false)
	a.ScreenshotPreviewOpen = ui.NewSignal(false)
	a.InitModrinth()
}

func validContentTab(tab string) bool {
	switch tab {
	case ContentTabSettings, ContentTabMods, ContentTabResourcePacks, ContentTabShaderPacks,
		ContentTabDatapacks, ContentTabWorlds, ContentTabServers, ContentTabScreenshots:
		return true
	}
	return false
}

// SetContentTab switches the visible content category and returns to
// the first page.
func (a *App) SetContentTab(tab string) {
	if a.Content == nil || !validContentTab(tab) {
		return
	}
	a.Content.Update(func(v ContentState) ContentState { v.Tab = tab; v.Page = 1; return v })
}

// SetContentPage jumps to a 1-based page of the current tab's list.
// Pages below 1 are ignored; the UI clamps pages above the last one.
func (a *App) SetContentPage(page int) {
	if a.Content == nil || page < 1 {
		return
	}
	a.Content.Update(func(v ContentState) ContentState { v.Page = page; return v })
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
		tab = ContentTabSettings
	}
	if a.ContentSvc == nil {
		page := prev.Page
		if prev.InstanceID != instanceID || page < 1 {
			page = 1
		}
		if prev.InstanceID == instanceID {
			a.Content.Update(func(v ContentState) ContentState { v.Loading = false; v.Page = page; return v })
		} else {
			a.Content.Set(ContentState{InstanceID: instanceID, Tab: tab, Page: 1, EditingServer: -1, PendingIndex: -1})
		}
		return
	}
	page := prev.Page
	if prev.InstanceID != instanceID || page < 1 {
		page = 1
	}
	seed := ContentState{InstanceID: instanceID, Tab: tab, Page: page, Loading: true, EditingServer: -1, PendingIndex: -1}
	if prev.InstanceID == instanceID {
		seed.ScreenshotPreview = prev.ScreenshotPreview
		seed.ScreenshotPreviewImage = prev.ScreenshotPreviewImage
		seed.ScreenshotPreviewLoading = prev.ScreenshotPreviewLoading
		seed.ScreenshotPreviewError = prev.ScreenshotPreviewError
		seed.ScreenshotPreviewNotice = prev.ScreenshotPreviewNotice
		seed.ScreenshotPreviewSeq = prev.ScreenshotPreviewSeq
	}
	a.Content.Set(seed)
	svc := a.ContentSvc
	go func() {
		mods, errMods := svc.ListContent(instanceID, "mod")
		packs, errPacks := svc.ListContent(instanceID, "resourcepack")
		shaders, errShaders := svc.ListContent(instanceID, "shaderpack")
		datapacks, errDatapacks := svc.ListDatapacks(instanceID)
		worlds, errWorlds := svc.ListWorlds(instanceID)
		backups, errBackups := svc.ListWorldBackups(instanceID)
		servers, errServers := svc.ListServers(instanceID)
		screenshots, errScreenshots := svc.ListScreenshots(instanceID)
		images := map[string]*ui.Bitmap{}
		if errScreenshots == nil {
			for i, shot := range screenshots {
				if i >= 60 {
					break
				}
				data, err := svc.ScreenshotBytes(instanceID, shot.Name)
				if err != nil {
					continue
				}
				if bmp, err := ui.DecodeBitmap(data); err == nil {
					images[shot.Name] = bmp
				}
			}
		}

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
		if servers == nil {
			servers = []content.ServerEntry{}
		}
		errText := ""
		for _, err := range []error{errMods, errPacks, errShaders, errDatapacks, errWorlds, errBackups, errServers, errScreenshots} {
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
					v.Servers = servers
					v.Screenshots = screenshots
					v.ScreenshotImages = images
				}
				return v
			})
			a.reconcileScreenshotPreview()
		})
	}()
}

// reconcileScreenshotPreview keeps the open preview on a valid screenshot
// after the list reloads (for example after deleting the current image).
func (a *App) reconcileScreenshotPreview() {
	if a.Content == nil || a.ScreenshotPreviewOpen == nil || !a.ScreenshotPreviewOpen.Peek() {
		return
	}
	st := a.Content.Peek()
	if st.ScreenshotPreview == "" {
		return
	}
	for _, shot := range st.Screenshots {
		if shot.Name == st.ScreenshotPreview {
			return
		}
	}
	if len(st.Screenshots) == 0 {
		a.CloseScreenshotPreview()
		return
	}
	a.SelectScreenshotPreview(st.Screenshots[0].Name)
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
	case "remove-server":
		index := st.PendingIndex
		a.runContentOp(func() error { return a.ContentSvc.RemoveServer(id, index) })
	case "remove-screenshot":
		a.runContentOp(func() error { return a.ContentSvc.RemoveScreenshot(id, name) })
	}
}

// SetServerNameDraft updates the server form's name field.
func (a *App) SetServerNameDraft(v string) {
	if a.Content == nil {
		return
	}
	a.Content.Update(func(s ContentState) ContentState { s.ServerNameDraft = v; return s })
}

// SetServerAddressDraft updates the server form's address field.
func (a *App) SetServerAddressDraft(v string) {
	if a.Content == nil {
		return
	}
	a.Content.Update(func(s ContentState) ContentState { s.ServerAddressDraft = v; return s })
}

// StartEditServer loads one server entry into the form for editing.
func (a *App) StartEditServer(index int) {
	if a.Content == nil {
		return
	}
	st := a.Content.Peek()
	if index < 0 || index >= len(st.Servers) {
		return
	}
	a.Content.Update(func(s ContentState) ContentState {
		s.EditingServer = index
		s.ServerNameDraft = st.Servers[index].Name
		s.ServerAddressDraft = st.Servers[index].Address
		return s
	})
}

// CancelEditServer clears the server form.
func (a *App) CancelEditServer() {
	if a.Content == nil {
		return
	}
	a.Content.Update(func(s ContentState) ContentState {
		s.EditingServer = -1
		s.ServerNameDraft = ""
		s.ServerAddressDraft = ""
		return s
	})
}

// SaveServer adds or updates the server entry from the form drafts.
func (a *App) SaveServer() {
	if a.Content == nil || a.ContentSvc == nil {
		return
	}
	st := a.Content.Peek()
	id := st.InstanceID
	name, address, editing := st.ServerNameDraft, st.ServerAddressDraft, st.EditingServer
	a.runContentOp(func() error {
		if editing >= 0 {
			return a.ContentSvc.UpdateServer(id, editing, name, address)
		}
		return a.ContentSvc.AddServer(id, name, address)
	})
}

// RequestRemoveServer asks for confirmation before removing a server entry.
func (a *App) RequestRemoveServer(index int) {
	if a.Content == nil || a.ContentConfirmOpen == nil {
		return
	}
	st := a.Content.Peek()
	if index < 0 || index >= len(st.Servers) {
		return
	}
	a.Content.Update(func(v ContentState) ContentState {
		v.PendingAction = "remove-server"
		v.PendingKind = "server"
		v.PendingName = st.Servers[index].Name
		v.PendingWorld = ""
		v.PendingIndex = index
		v.PendingTitle = "Remove server?"
		v.PendingMessage = "This removes " + st.Servers[index].Name + " from the server list."
		return v
	})
	a.ContentConfirmOpen.Set(true)
}

// OpenScreenshot opens one screenshot in the OS image viewer.
func (a *App) OpenScreenshot(name string) {
	if a.Content == nil || a.ContentSvc == nil {
		return
	}
	id := a.Content.Peek().InstanceID
	if err := a.ContentSvc.OpenScreenshot(id, name); err != nil {
		a.Content.Update(func(v ContentState) ContentState { v.Error = err.Error(); return v })
	}
}

// RequestRemoveScreenshot asks for confirmation before deleting a screenshot.
func (a *App) RequestRemoveScreenshot(name string) {
	if a.Content == nil || a.ContentConfirmOpen == nil {
		return
	}
	a.Content.Update(func(v ContentState) ContentState {
		v.PendingAction = "remove-screenshot"
		v.PendingKind = "screenshot"
		v.PendingName = name
		v.PendingWorld = ""
		v.PendingTitle = "Remove screenshot?"
		v.PendingMessage = "This permanently removes " + name + " from this instance."
		return v
	})
	a.ContentConfirmOpen.Set(true)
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

// ScreenshotPreview returns the screenshot currently open in the preview
// dialog, if any.
func (a *App) ScreenshotPreview() (content.Screenshot, bool) {
	if a.Content == nil {
		return content.Screenshot{}, false
	}
	st := a.Content.Peek()
	if st.ScreenshotPreview == "" {
		return content.Screenshot{}, false
	}
	for _, shot := range st.Screenshots {
		if shot.Name == st.ScreenshotPreview {
			return shot, true
		}
	}
	return content.Screenshot{Name: st.ScreenshotPreview}, true
}

// OpenScreenshotPreview opens the in-app preview at one screenshot, or at
// the first screenshot when name is empty.
func (a *App) OpenScreenshotPreview(name string) {
	if a.Content == nil || a.ContentSvc == nil {
		return
	}
	st := a.Content.Peek()
	if st.InstanceID == "" || len(st.Screenshots) == 0 {
		return
	}
	target := name
	found := false
	for _, shot := range st.Screenshots {
		if shot.Name == target {
			found = true
			break
		}
	}
	if !found {
		target = st.Screenshots[0].Name
	}
	a.Content.Update(func(v ContentState) ContentState {
		v.ScreenshotPreview = target
		v.ScreenshotPreviewError = ""
		v.ScreenshotPreviewNotice = ""
		return v
	})
	if a.ScreenshotPreviewOpen != nil {
		a.ScreenshotPreviewOpen.Set(true)
	}
	a.loadScreenshotPreview()
}

// CloseScreenshotPreview hides the preview dialog.
func (a *App) CloseScreenshotPreview() {
	if a.Content == nil {
		return
	}
	if a.ScreenshotPreviewOpen != nil {
		a.ScreenshotPreviewOpen.Set(false)
	}
	a.Content.Update(func(v ContentState) ContentState {
		v.ScreenshotPreview = ""
		v.ScreenshotPreviewImage = nil
		v.ScreenshotPreviewLoading = false
		v.ScreenshotPreviewError = ""
		v.ScreenshotPreviewBusy = false
		v.ScreenshotPreviewNotice = ""
		return v
	})
}

// StepScreenshotPreview moves to the previous or next screenshot in the
// current list, wrapping around.
func (a *App) StepScreenshotPreview(delta int) {
	if a.Content == nil || delta == 0 {
		return
	}
	st := a.Content.Peek()
	if len(st.Screenshots) == 0 || st.ScreenshotPreview == "" {
		return
	}
	idx := 0
	for i, shot := range st.Screenshots {
		if shot.Name == st.ScreenshotPreview {
			idx = i
			break
		}
	}
	next := (idx + delta) % len(st.Screenshots)
	if next < 0 {
		next += len(st.Screenshots)
	}
	a.SelectScreenshotPreview(st.Screenshots[next].Name)
}

// SelectScreenshotPreview switches the preview to the named screenshot.
func (a *App) SelectScreenshotPreview(name string) {
	if a.Content == nil {
		return
	}
	st := a.Content.Peek()
	found := false
	for _, shot := range st.Screenshots {
		if shot.Name == name {
			found = true
			break
		}
	}
	if !found {
		return
	}
	if st.ScreenshotPreview == name && st.ScreenshotPreviewImage != nil && st.ScreenshotPreviewError == "" {
		return
	}
	a.Content.Update(func(v ContentState) ContentState {
		v.ScreenshotPreview = name
		v.ScreenshotPreviewError = ""
		v.ScreenshotPreviewNotice = ""
		return v
	})
	a.loadScreenshotPreview()
}

// loadScreenshotPreview decodes the selected screenshot in the background.
// Full-size screenshots are read separately from the thumbnail cache so the
// preview stays sharp.
func (a *App) loadScreenshotPreview() {
	if a.Content == nil || a.ContentSvc == nil {
		return
	}
	st := a.Content.Peek()
	id, name := st.InstanceID, st.ScreenshotPreview
	if id == "" || name == "" {
		return
	}
	seq := st.ScreenshotPreviewSeq + 1
	if cached := st.ScreenshotImages[name]; cached != nil {
		a.Content.Update(func(v ContentState) ContentState {
			v.ScreenshotPreviewSeq = seq
			v.ScreenshotPreviewImage = cached
			v.ScreenshotPreviewLoading = false
			v.ScreenshotPreviewError = ""
			return v
		})
		return
	}
	a.Content.Update(func(v ContentState) ContentState {
		v.ScreenshotPreviewSeq = seq
		v.ScreenshotPreviewImage = nil
		v.ScreenshotPreviewLoading = true
		v.ScreenshotPreviewError = ""
		return v
	})
	svc := a.ContentSvc
	go func() {
		data, err := svc.ScreenshotBytes(id, name)
		var bmp *ui.Bitmap
		if err == nil {
			bmp, err = ui.DecodeBitmap(data)
		}
		a.post(func() {
			a.Content.Update(func(v ContentState) ContentState {
				if v.InstanceID != id || v.ScreenshotPreview != name || v.ScreenshotPreviewSeq != seq {
					return v
				}
				v.ScreenshotPreviewLoading = false
				if err != nil {
					v.ScreenshotPreviewError = err.Error()
					v.ScreenshotPreviewImage = nil
					return v
				}
				v.ScreenshotPreviewImage = bmp
				return v
			})
		})
	}()
}

// CopyScreenshotToClipboard copies the selected preview screenshot to the
// OS clipboard as a PNG image.
func (a *App) CopyScreenshotToClipboard() {
	if a.Content == nil || a.ContentSvc == nil {
		return
	}
	st := a.Content.Peek()
	id, name := st.InstanceID, st.ScreenshotPreview
	if id == "" || name == "" || st.ScreenshotPreviewBusy {
		return
	}
	svc := a.ContentSvc
	a.Content.Update(func(v ContentState) ContentState {
		v.ScreenshotPreviewBusy = true
		v.ScreenshotPreviewError = ""
		return v
	})
	go func() {
		data, err := svc.ScreenshotPNGBytes(id, name)
		a.post(func() {
			notice := ""
			errText := ""
			if err != nil {
				errText = err.Error()
			} else {
				write := a.WriteClipboardImage
				if write == nil {
					write = mygo.Clipboard.WriteImage
				}
				if writeErr := write(data); writeErr != nil {
					errText = "Unable to copy the image to the clipboard."
				} else {
					notice = "Image copied to clipboard"
				}
			}
			a.Content.Update(func(v ContentState) ContentState {
				v.ScreenshotPreviewBusy = false
				if errText != "" {
					v.ScreenshotPreviewError = errText
				}
				v.ScreenshotPreviewNotice = notice
				return v
			})
		})
	}()
}

// OpenScreenshotFromPreview opens the previewed screenshot in the OS viewer.
func (a *App) OpenScreenshotFromPreview() {
	if a.Content == nil || a.ContentSvc == nil {
		return
	}
	st := a.Content.Peek()
	if st.InstanceID == "" || st.ScreenshotPreview == "" {
		return
	}
	if err := a.ContentSvc.OpenScreenshot(st.InstanceID, st.ScreenshotPreview); err != nil {
		a.Content.Update(func(v ContentState) ContentState { v.ScreenshotPreviewError = err.Error(); return v })
	}
}

// RevealScreenshotFromPreview opens the screenshots folder in the OS file
// manager.
func (a *App) RevealScreenshotFromPreview() {
	if a.Content == nil || a.ContentSvc == nil {
		return
	}
	st := a.Content.Peek()
	if st.InstanceID == "" || st.ScreenshotPreview == "" {
		return
	}
	if err := a.ContentSvc.RevealScreenshot(st.InstanceID, st.ScreenshotPreview); err != nil {
		a.Content.Update(func(v ContentState) ContentState { v.ScreenshotPreviewError = err.Error(); return v })
	}
}

// RequestRemovePreviewScreenshot asks for confirmation before deleting the
// previewed screenshot.
func (a *App) RequestRemovePreviewScreenshot() {
	if a.Content == nil {
		return
	}
	st := a.Content.Peek()
	if st.ScreenshotPreview != "" {
		a.RequestRemoveScreenshot(st.ScreenshotPreview)
	}
}
