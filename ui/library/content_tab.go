package library

import (
	"fmt"
	"strings"

	mygo "github.com/egoist/mygo"

	"plumelauncher/internal/content"
	"plumelauncher/ui/appmodel"
	"plumelauncher/ui/primitives"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type contentTabDef struct {
	id    string
	label string
}

var contentTabs = []contentTabDef{
	{appmodel.ContentTabSettings, "Settings"},
	{appmodel.ContentTabMods, "Mods"},
	{appmodel.ContentTabResourcePacks, "Resource packs"},
	{appmodel.ContentTabShaderPacks, "Shader packs"},
	{appmodel.ContentTabDatapacks, "Datapacks"},
	{appmodel.ContentTabWorlds, "Worlds"},
	{appmodel.ContentTabServers, "Servers"},
	{appmodel.ContentTabScreenshots, "Screenshots"},
}

func contentSection(a *appmodel.App) {
	if a.Content == nil {
		return
	}
	ui.Column().Style(s.Gap(12)).Children(func() {
		ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
			for _, tab := range contentTabs {
				t := tab
				primitives.SegmentButton(t.label, func() bool {
					return a.Content.Get().Tab == t.id
				}, func() { a.SetContentTab(t.id) })
			}
		})
		ui.Show(func() bool {
			_, ok := modrinthKindForTab(a.Content.Get().Tab)
			return ok
		}, func() {
			primitives.ButtonContent("Browse Modrinth", primitives.ButtonSoft, nil).Style(ghostSize).OnClick(func() {
				if kind, ok := modrinthKindForTab(a.Content.Peek().Tab); ok {
					a.OpenModrinthBrowser(kind)
				}
			})
		})
		ui.Show(func() bool {
			c := a.Content.Get()
			return c.Tab != appmodel.ContentTabSettings && c.Loading
		}, func() {
			ui.Text("Loading content...").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		})
		ui.Show(func() bool {
			c := a.Content.Get()
			return c.Tab != appmodel.ContentTabSettings && c.Error != ""
		}, func() {
			ui.Text(func() string { return a.Content.Get().Error }).Style(errText)
		})
		contentTabBody(a)
	})
}

func contentTabBody(a *appmodel.App) {
	ui.Show(func() bool { return a.Content.Get().Tab == appmodel.ContentTabSettings }, func() {
		settingsSections(a)
	})
	ui.Show(func() bool { return a.Content.Get().Tab == appmodel.ContentTabMods }, func() {
		ui.DynamicOn(func() string { return entriesSignature(a.Content.Get(), content.KindMod) }, func(string) {
			simpleContentList(a, a.Content.Peek(), content.KindMod)
		})
	})
	ui.Show(func() bool { return a.Content.Get().Tab == appmodel.ContentTabResourcePacks }, func() {
		ui.DynamicOn(func() string { return entriesSignature(a.Content.Get(), content.KindResourcePack) }, func(string) {
			simpleContentList(a, a.Content.Peek(), content.KindResourcePack)
		})
	})
	ui.Show(func() bool { return a.Content.Get().Tab == appmodel.ContentTabShaderPacks }, func() {
		ui.DynamicOn(func() string { return entriesSignature(a.Content.Get(), content.KindShaderPack) }, func(string) {
			simpleContentList(a, a.Content.Peek(), content.KindShaderPack)
		})
	})
	ui.Show(func() bool { return a.Content.Get().Tab == appmodel.ContentTabDatapacks }, func() {
		ui.DynamicOn(func() string { return datapacksSignature(a.Content.Get()) }, func(string) {
			datapackList(a, a.Content.Peek())
		})
	})
	ui.Show(func() bool { return a.Content.Get().Tab == appmodel.ContentTabWorlds }, func() {
		ui.DynamicOn(func() string { return worldsSignature(a.Content.Get()) }, func(string) {
			worldsBody(a, a.Content.Peek())
		})
	})
	ui.Show(func() bool { return a.Content.Get().Tab == appmodel.ContentTabServers }, func() {
		ui.DynamicOn(func() string { return serversListSignature(a.Content.Get()) }, func(string) {
			serversBody(a, a.Content.Peek())
		})
	})
	ui.Show(func() bool { return a.Content.Get().Tab == appmodel.ContentTabScreenshots }, func() {
		ui.DynamicOn(func() string { return screenshotsSignature(a.Content.Get()) }, func(string) {
			screenshotsBody(a, a.Content.Peek())
		})
	})
}

func entriesSignature(st appmodel.ContentState, kind content.Kind) string {
	var b strings.Builder
	for _, e := range st.Entries {
		if e.Kind == kind {
			fmt.Fprintf(&b, "%s|%v|%s|%s;", e.FileName, e.Enabled, e.ModID, e.Issue)
		}
	}
	fmt.Fprintf(&b, "|page:%d", st.Page)
	return b.String()
}

func datapacksSignature(st appmodel.ContentState) string {
	var b strings.Builder
	for _, e := range st.Datapacks {
		fmt.Fprintf(&b, "%s/%s|%v|%d|%s;", e.World, e.FileName, e.Enabled, e.PackFormat, e.Issue)
	}
	fmt.Fprintf(&b, "|page:%d", st.Page)
	return b.String()
}

// modrinthKindForTab maps a content tab to the Modrinth project type
// browsed from it.
func modrinthKindForTab(tab string) (string, bool) {
	switch tab {
	case appmodel.ContentTabMods:
		return "mod", true
	case appmodel.ContentTabResourcePacks:
		return "resourcepack", true
	case appmodel.ContentTabShaderPacks:
		return "shaderpack", true
	case appmodel.ContentTabDatapacks:
		return "datapack", true
	}
	return "", false
}

// pageNumbers returns the compact 1 … current … last page list.
func pageNumbers(page, pages int) []int {
	if pages <= 7 {
		out := make([]int, 0, pages)
		for i := 1; i <= pages; i++ {
			out = append(out, i)
		}
		return out
	}
	seen := map[int]bool{}
	add := func(n int) {
		if n >= 1 && n <= pages {
			seen[n] = true
		}
	}
	add(1)
	add(page - 1)
	add(page)
	add(page + 1)
	add(pages)
	nums := make([]int, 0, len(seen))
	for i := 1; i <= pages; i++ {
		if seen[i] {
			nums = append(nums, i)
		}
	}
	return nums
}

// pageBar renders page navigation for a list of total items. The pager
// stays hidden when everything fits on one page.
func pageBar(page, total int, onGo func(int)) {
	page = appmodel.ClampPage(page, total)
	pages := appmodel.PageCount(total)
	if pages <= 1 {
		return
	}
	ui.Row().Style(s.Gap(6), s.Align(s.Center), s.Wrap(true)).Children(func() {
		if page > 1 {
			primitives.ButtonContent("Previous page", primitives.ButtonSoft, func() {
				ui.Text("Previous")
			}).Style(ghostSize).OnClick(func() { onGo(page - 1) })
		}
		nums := pageNumbers(page, pages)
		prev := 0
		for _, n := range nums {
			if prev != 0 && n-prev > 1 {
				ui.Text("…").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
			}
			num := n
			variant := primitives.ButtonGhost
			if num == page {
				variant = primitives.ButtonPrimary
			}
			primitives.ButtonContent(fmt.Sprintf("Page %d", num), variant, func() {
				ui.Text(fmt.Sprint(num))
			}).Style(ghostSize).Disabled(func() bool {
				return page == num
			}).OnClick(func() { onGo(num) })
			prev = num
		}
		if page < pages {
			primitives.ButtonContent("Next page", primitives.ButtonSoft, func() {
				ui.Text("Next")
			}).Style(ghostSize).OnClick(func() { onGo(page + 1) })
			primitives.ButtonContent("Last page", primitives.ButtonSoft, func() {
				ui.Text("Last")
			}).Style(ghostSize).OnClick(func() { onGo(pages) })
		}
		ui.Text(fmt.Sprintf("Page %d of %d", page, pages)).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	})
}

// pager renders page navigation for the current content tab list.
func pager(a *appmodel.App, total int) {
	pageBar(a.Content.Peek().Page, total, a.SetContentPage)
}

func simpleContentList(a *appmodel.App, st appmodel.ContentState, kind content.Kind) {
	emptyText := map[content.Kind]string{
		content.KindMod:          "No mods installed.",
		content.KindResourcePack: "No resource packs installed.",
		content.KindShaderPack:   "No shader packs installed.",
	}[kind]
	var rows []content.Entry
	for _, e := range st.Entries {
		if e.Kind == kind {
			rows = append(rows, e)
		}
	}
	if len(rows) == 0 {
		ui.Text(emptyText).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		return
	}
	shown, _ := appmodel.PageSlice(rows, st.Page)
	pager(a, len(rows))
	ui.Column().Style(s.Gap(6)).Children(func() {
		for _, e := range shown {
			contentRow(entryTitle(e), entryMeta(e), e, func() {
				toggleLabel := "Disable"
				if !e.Enabled {
					toggleLabel = "Enable"
				}
				primitives.ButtonContent(toggleLabel+" "+e.FileName, primitives.ButtonSoft, func() {
					ui.Text(toggleLabel)
				}).Style(ghostSize).Disabled(func() bool {
					return a.Content.Get().Busy
				}).OnClick(func() { a.ToggleContent(string(e.Kind), e.FileName) })
				primitives.ButtonContent("Remove "+e.FileName, primitives.ButtonDangerGhost, func() {
					ui.Text("Remove")
				}).Style(ghostSize).Disabled(func() bool {
					return a.Content.Get().Busy
				}).OnClick(func() { a.RequestRemoveContent(string(e.Kind), e.FileName) })
			})
		}
	})
}

func datapackList(a *appmodel.App, st appmodel.ContentState) {
	if len(st.Datapacks) == 0 {
		ui.Text("No datapacks installed.").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		return
	}
	shown, _ := appmodel.PageSlice(st.Datapacks, st.Page)
	pager(a, len(st.Datapacks))
	ui.Column().Style(s.Gap(6)).Children(func() {
		for _, e := range shown {
			contentRow(e.World+" · "+e.Name, entryMeta(e), e, func() {
				toggleLabel := "Disable"
				if !e.Enabled {
					toggleLabel = "Enable"
				}
				primitives.ButtonContent(toggleLabel+" "+e.FileName, primitives.ButtonSoft, func() {
					ui.Text(toggleLabel)
				}).Style(ghostSize).Disabled(func() bool {
					return a.Content.Get().Busy
				}).OnClick(func() { a.ToggleDatapack(e.World, e.FileName) })
				primitives.ButtonContent("Remove "+e.FileName, primitives.ButtonDangerGhost, func() {
					ui.Text("Remove")
				}).Style(ghostSize).Disabled(func() bool {
					return a.Content.Get().Busy
				}).OnClick(func() { a.RequestRemoveDatapack(e.World, e.FileName) })
			})
		}
	})
}

func entryTitle(e content.Entry) string {
	if e.ModName != "" {
		return e.ModName
	}
	return e.Name
}

func entryMeta(e content.Entry) string {
	parts := []string{formatBytes(e.Size)}
	if e.ModID != "" {
		parts = append(parts, e.ModID)
	}
	if e.Version != "" {
		parts = append(parts, e.Version)
	}
	if e.PackFormat != 0 {
		parts = append(parts, fmt.Sprintf("pack_format %d", e.PackFormat))
	}
	if e.Issue != "" {
		parts = append(parts, e.Issue)
	}
	return strings.Join(parts, " · ")
}

func contentRow(title, meta string, e content.Entry, actions func()) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12)).Children(func() {
		ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(title).Style(s.FontSize(14), s.FontWeight(s.Medium), s.MaxLines(1))
			if meta != "" {
				ui.Text(meta).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
			}
		})
		if !e.Enabled {
			ui.Text("Disabled").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		}
		if actions != nil {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(actions)
		}
	})
}

// ContentConfirmDialog confirms a pending destructive content action.
func ContentConfirmDialog(a *appmodel.App) {
	ui.AlertDialog(a.ContentConfirmOpen, "Remove content?",
		func() string { return a.Content.Peek().PendingMessage },
		ui.AlertButton{Label: "Cancel", OnClick: func() { a.CancelContentConfirm() }},
		ui.AlertButton{Label: "Remove", Destructive: true, OnClick: func() { a.ConfirmContentAction() }},
	)
}

func worldsSignature(st appmodel.ContentState) string {
	var b strings.Builder
	for _, w := range st.Worlds {
		fmt.Fprintf(&b, "%s|%d|%v;", w.Name, w.SizeBytes, w.HasLevelDat)
	}
	b.WriteString("|backups:")
	for _, name := range st.Backups {
		b.WriteString(name + ";")
	}
	fmt.Fprintf(&b, "|busy:%v|page:%d", st.Busy, st.Page)
	return b.String()
}

func pickWorld(a *appmodel.App) {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:   "Pick world zip",
			Filters: []mygo.FileFilter{{Name: "World zip", Extensions: []string{"zip"}}},
		})
		if err != nil || len(paths) == 0 {
			return
		}
		a.PostUI(func() { a.ImportWorld(paths[0]) })
	}()
}

func worldsBody(a *appmodel.App, st appmodel.ContentState) {
	ui.Column().Style(s.Gap(10)).Children(func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			primitives.ButtonContent("Import world", primitives.ButtonSoft, nil).Style(ghostSize).Disabled(func() bool {
				return a.Content.Get().Busy
			}).OnClick(func() { pickWorld(a) })
			ui.Show(func() bool { return a.Content.Get().Busy }, func() {
				ui.Text("Working...").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
				primitives.ButtonContent("Cancel", primitives.ButtonSoft, nil).Style(ghostSize).OnClick(func() { a.CancelContentOp() })
			})
		})
		if len(st.Worlds) == 0 && len(st.Backups) == 0 {
			ui.Text("No worlds listed yet.").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		}
		pager(a, len(st.Worlds))
		if len(st.Backups) > len(st.Worlds) {
			pager(a, len(st.Backups))
		}
		shownWorlds, _ := appmodel.PageSlice(st.Worlds, st.Page)
		for _, w := range shownWorlds {
			world := w
			meta := formatBytes(world.SizeBytes)
			if !world.ModTime.IsZero() {
				meta += " · " + world.ModTime.Format("2006-01-02")
			}
			if !world.HasLevelDat {
				meta += " · not a world folder"
			}
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12)).Children(func() {
				ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
					ui.Text(world.Name).Style(s.FontSize(14), s.FontWeight(s.Medium), s.MaxLines(1))
					ui.Text(meta).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
				})
				primitives.ButtonContent("Backup", primitives.ButtonSoft, nil).Style(ghostSize).Disabled(func() bool {
					return a.Content.Get().Busy
				}).OnClick(func() { a.BackupWorld(world.Name) })
				primitives.ButtonContent("Delete", primitives.ButtonDangerGhost, nil).Style(ghostSize).Disabled(func() bool {
					return a.Content.Get().Busy
				}).OnClick(func() { a.RequestDeleteWorld(world.Name) })
			})
		}
		if len(st.Backups) > 0 {
			ui.Text("Backups").Style(s.FontSize(13), s.FontWeight(s.Semibold))
			shownBackups, _ := appmodel.PageSlice(st.Backups, st.Page)
			for _, backup := range shownBackups {
				name := backup
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12)).Children(func() {
					ui.Text(name).Style(s.FontSize(13), s.MaxLines(1))
					primitives.ButtonContent("Restore", primitives.ButtonSoft, nil).Style(ghostSize).Disabled(func() bool {
						return a.Content.Get().Busy
					}).OnClick(func() { a.RestoreWorld(name) })
				})
			}
		}
	})
}

func serversListSignature(st appmodel.ContentState) string {
	var b strings.Builder
	for _, srv := range st.Servers {
		fmt.Fprintf(&b, "%s|%s;", srv.Name, srv.Address)
	}
	fmt.Fprintf(&b, "|busy:%v|page:%d", st.Busy, st.Page)
	return b.String()
}

func serverDraftField(label, initial string, set func(string), external func() string) *ui.TextInputElement {
	sig := ui.NewSignal(initial)
	ui.Watch(func() string { return sig.Get() }, func(v string, _ string) { set(v) })
	ui.Watch(external, func(v string, _ string) {
		if sig.Peek() != v {
			sig.Set(v)
		}
	})
	el := primitives.Input(sig)
	el.Element.Style(fieldInput)
	el.Label(label).Placeholder(label)
	return el
}

func serversBody(a *appmodel.App, st appmodel.ContentState) {
	ui.Column().Style(s.Gap(10)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Start)).Children(func() {
			ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				serverDraftField("Server name", st.ServerNameDraft, a.SetServerNameDraft, func() string {
					return a.Content.Get().ServerNameDraft
				})
			})
			ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				serverDraftField("Server address", st.ServerAddressDraft, a.SetServerAddressDraft, func() string {
					return a.Content.Get().ServerAddressDraft
				})
			})
			primitives.ButtonContent("Save server", primitives.ButtonPrimary, func() {
				ui.Text(func() string {
					if a.Content.Get().EditingServer >= 0 {
						return "Save server"
					}
					return "Add server"
				})
			}).Style(saveSize).Disabled(func() bool {
				c := a.Content.Get()
				return c.Busy || c.ServerNameDraft == "" || c.ServerAddressDraft == ""
			}).OnClick(func() { a.SaveServer() })
			ui.Show(func() bool { return a.Content.Get().EditingServer >= 0 }, func() {
				primitives.ButtonContent("Cancel edit", primitives.ButtonSoft, nil).Style(ghostSize).OnClick(func() { a.CancelEditServer() })
			})
		})
		if len(st.Servers) == 0 {
			ui.Text("No servers listed yet.").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		}
		pager(a, len(st.Servers))
		shownServers, _ := appmodel.PageSlice(st.Servers, st.Page)
		for i, srv := range shownServers {
			index := i
			entry := srv
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12)).Children(func() {
				ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
					ui.Text(entry.Name).Style(s.FontSize(14), s.FontWeight(s.Medium), s.MaxLines(1))
					ui.Text(entry.Address).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
				})
				primitives.ButtonContent("Edit", primitives.ButtonSoft, nil).Style(ghostSize).Disabled(func() bool {
					return a.Content.Get().Busy
				}).OnClick(func() { a.StartEditServer(index) })
				primitives.ButtonContent("Remove", primitives.ButtonDangerGhost, nil).Style(ghostSize).Disabled(func() bool {
					return a.Content.Get().Busy
				}).OnClick(func() { a.RequestRemoveServer(index) })
			})
		}
	})
}

func screenshotsSignature(st appmodel.ContentState) string {
	var b strings.Builder
	for _, shot := range st.Screenshots {
		fmt.Fprintf(&b, "%s|%d|%dx%d;", shot.Name, shot.Size, shot.Width, shot.Height)
	}
	fmt.Fprintf(&b, "|images:%d|busy:%v|page:%d|open:%s|seq:%d|loading:%v|err:%s|pbusy:%v|note:%s",
		len(st.ScreenshotImages), st.Busy, st.Page, st.ScreenshotPreview, st.ScreenshotPreviewSeq,
		st.ScreenshotPreviewLoading, st.ScreenshotPreviewError, st.ScreenshotPreviewBusy, st.ScreenshotPreviewNotice)
	return b.String()
}

func screenshotsBody(a *appmodel.App, st appmodel.ContentState) {
	if len(st.Screenshots) == 0 {
		ui.Text("No screenshots yet.").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		return
	}
	pager(a, len(st.Screenshots))
	ui.Column().Style(s.Gap(6)).Children(func() {
		shownShots, _ := appmodel.PageSlice(st.Screenshots, st.Page)
		for _, shot := range shownShots {
			current := shot
			meta := formatBytes(current.Size)
			if current.Width > 0 && current.Height > 0 {
				meta = fmt.Sprintf("%dx%d · %s", current.Width, current.Height, meta)
			}
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
				if bmp := st.ScreenshotImages[current.Name]; bmp != nil {
					ui.Box().Style(s.Width(84), s.Height(56), s.Radius(8), s.Overflow(s.Clip)).Children(func() {
						ui.Image(func() ui.ImageSource { return bmp }).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
					})
				}
				ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
					ui.Text(current.Name).Style(s.FontSize(14), s.FontWeight(s.Medium), s.MaxLines(1))
					ui.Text(meta).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
				})
				primitives.ButtonContent("Preview "+current.Name, primitives.ButtonSoft, func() {
					ui.Text("Preview")
				}).Style(ghostSize).OnClick(func() { a.OpenScreenshotPreview(current.Name) })
				primitives.ButtonContent("Open "+current.Name, primitives.ButtonSoft, func() {
					ui.Text("Open")
				}).Style(ghostSize).OnClick(func() { a.OpenScreenshot(current.Name) })
				primitives.ButtonContent("Remove "+current.Name, primitives.ButtonDangerGhost, func() {
					ui.Text("Remove")
				}).Style(ghostSize).Disabled(func() bool {
					return a.Content.Get().Busy
				}).OnClick(func() { a.RequestRemoveScreenshot(current.Name) })
			})
		}
	})
}

func formatBytes(n int64) string {
	switch {
	case n >= 1024*1024:
		return fmt.Sprintf("%.1f MB", float64(n)/(1024*1024))
	case n >= 1024:
		return fmt.Sprintf("%.1f KB", float64(n)/1024)
	default:
		return fmt.Sprintf("%d B", n)
	}
}
