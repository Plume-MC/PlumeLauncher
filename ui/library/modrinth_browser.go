package library

import (
	"fmt"
	"strings"

	"plumelauncher/assets"
	"plumelauncher/ui/appmodel"
	"plumelauncher/ui/primitives"
	"plumelauncher/ui/theme"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	browserPanel = s.Of(s.Width(s.Percent(94)), s.MaxWidth(1200), s.Height(s.Percent(90)), s.Radius(16), s.Overflow(s.Clip), s.Background(theme.Card), s.Shadow(s.BoxShadow{Y: 16, Blur: 40, Color: s.RGBA(0, 0, 0, 0.45)}))
	browserKinds = []struct{ id, label string }{
		{"mod", "Mods"},
		{"resourcepack", "Resource packs"},
		{"shaderpack", "Shader packs"},
		{"datapack", "Datapacks"},
		{"world", "Worlds"},
		{"modpack", "Modpacks"},
	}
	browserSorts = []struct{ id, label string }{
		{appmodel.ModrinthSortRelevance, "Relevance"},
		{appmodel.ModrinthSortDownloads, "Most downloads"},
		{appmodel.ModrinthSortNewest, "Newest"},
		{appmodel.ModrinthSortUpdated, "Recently updated"},
	}
)

// ModrinthBrowserDialog is the full-window Modrinth search dialog.
func ModrinthBrowserDialog(a *appmodel.App) {
	if a.ModrinthOpen == nil || a.Modrinth == nil {
		return
	}
	primitives.Modal(a.ModrinthOpen, browserPanel, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Padding(16, 20, 8, 20)).Children(func() {
				ui.Column().Style(s.Gap(2)).Children(func() {
					ui.Text("Modrinth").Style(s.FontSize(22), s.FontWeight(s.Bold))
					ui.Text(func() string {
						kind := a.Modrinth.Get().Kind
						label := kind
						for _, k := range browserKinds {
							if k.id == kind {
								label = k.label
							}
						}
						return "Browsing " + label
					}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
				})
				primitives.IconButton("Close Modrinth browser", func() {
					ui.Icon(assets.Icon("x")).Style(s.Width(18), s.Height(18))
				}).Style(ghostSize).OnClick(func() { a.CloseModrinthBrowser() })
			})

			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Padding(8, 20)).Children(func() {
				q := ui.NewSignal(a.Modrinth.Peek().Query)
				ui.Watch(func() string { return q.Get() }, func(v string, _ string) { a.SetModrinthQuery(v) })
				ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					el := primitives.Input(q)
					el.Element.Style(fieldInput)
					el.Label("Search Modrinth").Placeholder("Search Modrinth")
				})
				primitives.ButtonContent("Search", primitives.ButtonPrimary, nil).Style(saveSize).OnClick(func() {
					a.SetModrinthQuery(q.Peek())
					a.SearchModrinthBrowser()
				})
			})

			ui.Row().Style(s.Gap(8), s.Wrap(true), s.Padding(4, 20)).Children(func() {
				for _, k := range browserKinds {
					kind := k
					primitives.SegmentButton(kind.label, func() bool {
						return a.Modrinth.Get().Kind == kind.id
					}, func() { a.SetModrinthKind(kind.id) })
				}
			})
			ui.Row().Style(s.Gap(8), s.Wrap(true), s.Padding(4, 20)).Children(func() {
				for _, sk := range browserSorts {
					sortID := sk
					primitives.ToggleChip(sortID.label, func() bool {
						return a.Modrinth.Get().Sort == sortID.id
					}, func() { a.SetModrinthSort(sortID.id) })
				}
			})

			ui.Show(func() bool { return a.Modrinth.Get().Error != "" }, func() {
				ui.Text(func() string { return a.Modrinth.Get().Error }).Style(errText, s.Padding(4, 20))
			})

			ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.Height(0), s.Gap(16), s.Padding(8, 20, 16, 20), s.Align(s.Start)).Children(func() {
				ui.Box().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill)).Children(func() {
					ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
						modrinthResults(a)
					})
				})
				ui.Box().Style(s.Width(380), s.MinWidth(280), s.Height(s.Fill)).Children(func() {
					modrinthDetailPlaceholder(a)
				})
			})
		})
	})
}

func modrinthResults(a *appmodel.App) {
	st := a.Modrinth.Peek()
	if st.Loading {
		ui.Text("Searching Modrinth...").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		return
	}
	if len(st.Results) == 0 {
		ui.Text("No results. Try a different search.").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
		return
	}
	ui.DynamicOn(func() string { return modrinthResultsSignature(a.Modrinth.Get()) }, func(string) {
		snapshot := a.Modrinth.Peek()
		ui.Column().Style(s.Gap(6)).Children(func() {
			for _, hit := range snapshot.Results {
				current := hit
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
					if bmp := snapshot.Icons[current.ProjectID]; bmp != nil {
						ui.Box().Style(s.Width(40), s.Height(40), s.Radius(8), s.Overflow(s.Clip)).Children(func() {
							ui.Image(func() ui.ImageSource { return bmp }).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
						})
					}
					ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						primitives.ButtonContent(current.Title, primitives.ButtonGhost, func() {
							ui.Column().Style(s.Gap(2), s.Align(s.Start)).Children(func() {
								ui.Text(current.Title).Style(s.FontSize(15), s.FontWeight(s.Medium), s.MaxLines(1))
								meta := formatDownloads(current.Downloads)
								if current.Description != "" {
									meta += " · " + current.Description
								}
								ui.Text(meta).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
							})
						}).Style(s.Width(s.Fill)).OnClick(func() { a.SelectModrinthProject(current.ProjectID) })
					})
					if current.Installed {
						ui.Text("Installed").Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent))
					}
				})
			}
		})
	})
}

func modrinthResultsSignature(st appmodel.ModrinthState) string {
	var b strings.Builder
	for _, hit := range st.Results {
		fmt.Fprintf(&b, "%s|%v|%d;", hit.ProjectID, hit.Installed, len(st.Icons))
	}
	return b.String()
}

func modrinthDetailPlaceholder(a *appmodel.App) {
	ui.Show(func() bool { return a.Modrinth.Get().SelectedID == "" }, func() {
		ui.Text("Select a project to see versions.").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	})
	ui.Show(func() bool { return a.Modrinth.Get().SelectedID != "" }, func() {
		ui.Text(func() string { return a.Modrinth.Get().SelectedTitle }).Style(s.FontSize(17), s.FontWeight(s.Bold))
		ui.Text("Versions and install options appear here.").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	})
}

func formatDownloads(n int64) string {
	switch {
	case n >= 1000000:
		return fmt.Sprintf("%.1fM downloads", float64(n)/1000000)
	case n >= 1000:
		return fmt.Sprintf("%.1fk downloads", float64(n)/1000)
	default:
		return fmt.Sprintf("%d downloads", n)
	}
}
