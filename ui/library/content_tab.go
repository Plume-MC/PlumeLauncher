package library

import (
	"fmt"
	"strings"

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
		ui.Text("Content").Style(sectionTitle)
		ui.Row().Style(s.Gap(8)).Children(func() {
			for _, tab := range contentTabs {
				t := tab
				primitives.SegmentButton(t.label, func() bool {
					return a.Content.Get().Tab == t.id
				}, func() { a.SetContentTab(t.id) }).Style(chipPreset)
			}
		})
		ui.Show(func() bool { return a.Content.Get().Loading }, func() {
			ui.Text("Loading content...").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		})
		ui.Show(func() bool { return a.Content.Get().Error != "" }, func() {
			ui.Text(func() string { return a.Content.Get().Error }).Style(errText)
		})
		contentTabBody(a)
	})
}

func contentTabBody(a *appmodel.App) {
	st := a.Content.Peek()
	switch st.Tab {
	case appmodel.ContentTabDatapacks:
		datapackList(a, st)
	case appmodel.ContentTabWorlds:
		worldsBody(a, st)
	case appmodel.ContentTabServers:
		serversBody(a, st)
	case appmodel.ContentTabScreenshots:
		screenshotsBody(a, st)
	default:
		simpleContentList(a, st)
	}
}

func kindForTab(tab string) content.Kind {
	switch tab {
	case appmodel.ContentTabResourcePacks:
		return content.KindResourcePack
	case appmodel.ContentTabShaderPacks:
		return content.KindShaderPack
	default:
		return content.KindMod
	}
}

func simpleContentList(a *appmodel.App, st appmodel.ContentState) {
	kind := kindForTab(st.Tab)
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
	ui.Column().Style(s.Gap(6)).Children(func() {
		for _, e := range rows {
			contentRow(entryTitle(e), entryMeta(e), e)
		}
	})
}

func datapackList(a *appmodel.App, st appmodel.ContentState) {
	if len(st.Datapacks) == 0 {
		ui.Text("No datapacks installed.").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		return
	}
	ui.Column().Style(s.Gap(6)).Children(func() {
		for _, e := range st.Datapacks {
			contentRow(e.World+" · "+e.Name, entryMeta(e), e)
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

func contentRow(title, meta string, e content.Entry) {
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
	})
}

func worldsBody(a *appmodel.App, st appmodel.ContentState) {
	ui.Text("No worlds listed yet.").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
}

func serversBody(a *appmodel.App, st appmodel.ContentState) {
	ui.Text("No servers listed yet.").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
}

func screenshotsBody(a *appmodel.App, st appmodel.ContentState) {
	ui.Text("No screenshots yet.").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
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
