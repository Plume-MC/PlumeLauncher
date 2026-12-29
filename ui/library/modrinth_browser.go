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
					modrinthDetail(a)
				})
			})
		})
	})
}

func modrinthResults(a *appmodel.App) {
	ui.DynamicOn(func() string { return modrinthResultsSignature(a.Modrinth.Get()) }, func(string) {
		snapshot := a.Modrinth.Peek()
		if snapshot.Loading {
			ui.Text("Searching Modrinth...").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
			return
		}
		if len(snapshot.Results) == 0 {
			ui.Text("No results. Try a different search.").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
			return
		}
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
		pageBar(snapshot.Page, snapshot.Total, a.SetModrinthPage)
	})
}

func modrinthResultsSignature(st appmodel.ModrinthState) string {
	var b strings.Builder
	fmt.Fprintf(&b, "loading:%v|page:%d|total:%d;", st.Loading, st.Page, st.Total)
	for _, hit := range st.Results {
		fmt.Fprintf(&b, "%s|%v|%d;", hit.ProjectID, hit.Installed, len(st.Icons))
	}
	return b.String()
}

func modrinthDetail(a *appmodel.App) {
	ui.Show(func() bool { return a.Modrinth.Get().SelectedID == "" }, func() {
		ui.Text("Select a project to see versions.").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	})
	ui.Show(func() bool { return a.Modrinth.Get().SelectedID != "" }, func() {
		ui.DynamicOn(func() string { return modrinthDetailSignature(a.Modrinth.Get()) }, func(string) {
			modrinthDetailBody(a, a.Modrinth.Peek())
		})
	})
}

func modrinthDetailSignature(st appmodel.ModrinthState) string {
	return fmt.Sprintf("%s|%s|%d|%d|%v|%d/%d|%s|%d|%v",
		st.SelectedID, st.SelectedVersionID, len(st.Versions), len(st.Dependencies),
		st.Installing, st.ProgressDone, st.ProgressTotal, st.World, len(st.Worlds), st.LoadingVersions)
}

func unsupportedPackLoader(st appmodel.ModrinthState) bool {
	if st.Kind != "modpack" {
		return false
	}
	for _, v := range st.Versions {
		if v.ID != st.SelectedVersionID {
			continue
		}
		for _, loader := range v.Loaders {
			if loader == "forge" || loader == "neoforge" {
				return true
			}
		}
	}
	return false
}

func modrinthDetailBody(a *appmodel.App, st appmodel.ModrinthState) {
	ui.Column().Style(s.Gap(12), s.Height(s.Fill)).Children(func() {
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			if bmp := st.Icons[st.SelectedID]; bmp != nil {
				ui.Box().Style(s.Width(56), s.Height(56), s.Radius(10), s.Overflow(s.Clip)).Children(func() {
					ui.Image(func() ui.ImageSource { return bmp }).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
				})
			}
			ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Text(st.SelectedTitle).Style(s.FontSize(17), s.FontWeight(s.Bold), s.MaxLines(2))
				if st.SelectedSlug != "" {
					ui.Text(st.SelectedSlug).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
				}
			})
		})
		if st.Kind == "modpack" {
			for _, v := range st.Versions {
				if v.ID == st.SelectedVersionID && (len(v.GameVersions) > 0 || len(v.Loaders) > 0) {
					ui.Text("Minecraft "+strings.Join(v.GameVersions, ", ")+" · "+strings.Join(v.Loaders, ", ")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
				}
			}
			ui.Show(func() bool { return unsupportedPackLoader(a.Modrinth.Get()) }, func() {
				ui.Text("This pack needs Forge or NeoForge, which is not supported yet.").Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
			})
		}

		if st.Kind == "datapack" {
			ui.Text("World").Style(fieldLabel)
			if len(st.Worlds) == 0 {
				ui.Text("No worlds in this instance yet.").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
			} else {
				ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
					for _, w := range st.Worlds {
						world := w
						primitives.ToggleChip(world.Name, func() bool {
							return a.Modrinth.Get().World == world.Name
						}, func() { a.SetModrinthWorld(world.Name) })
					}
				})
			}
		}

		ui.Text("Version").Style(fieldLabel)
		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.Height(0)).Children(func() {
			if st.LoadingVersions {
				ui.Text("Loading versions...").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
			} else if len(st.Versions) == 0 {
				ui.Text("No compatible versions for this instance.").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
			} else {
				ui.Column().Style(s.Gap(6)).Children(func() {
					for _, version := range st.Versions {
						v := version
						variant := primitives.ButtonGhost
						if v.ID == st.SelectedVersionID {
							variant = primitives.ButtonPrimary
						}
						meta := ""
						if len(v.GameVersions) > 0 {
							meta = v.GameVersions[0]
						}
						primitives.ButtonContent(v.VersionNumber, variant, func() {
							ui.Column().Style(s.Gap(2), s.Align(s.Start)).Children(func() {
								ui.Text(v.VersionNumber).Style(s.FontSize(14), s.FontWeight(s.Medium), s.MaxLines(1))
								if meta != "" {
									ui.Text(meta).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
								}
							})
						}).Style(s.Width(s.Fill)).Disabled(func() bool {
							return a.Modrinth.Get().Installing
						}).OnClick(func() { a.SetModrinthVersion(v.ID) })
					}
				})
			}

			if len(st.Dependencies) > 0 {
				ui.Text("Dependencies").Style(fieldLabel)
				ui.Column().Style(s.Gap(4)).Children(func() {
					for _, dep := range st.Dependencies {
						title := dep.ProjectTitle
						if title == "" {
							title = dep.ProjectID
						}
						meta := dep.DependencyType
						if dep.Installed {
							meta += " · Installed"
						}
						ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
							ui.Text(title).Style(s.FontSize(13), s.MaxLines(1))
							ui.Text(meta).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
						})
					}
				})
			}
		})

		ui.Show(func() bool { return a.Modrinth.Get().Installing }, func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Text(func() string {
					c := a.Modrinth.Get()
					if c.ProgressTotal > 0 {
						return fmt.Sprintf("Downloading %s of %s", formatBytes(c.ProgressDone), formatBytes(c.ProgressTotal))
					}
					return "Working..."
				}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
				primitives.ButtonContent("Cancel install", primitives.ButtonSoft, nil).Style(ghostSize).OnClick(func() { a.CancelModrinthInstall() })
			})
		})

		installLabel := "Install"
		installedVersionID := ""
		for _, hit := range st.Results {
			if hit.ProjectID == st.SelectedID {
				installedVersionID = hit.InstalledVersionID
			}
		}
		if installedVersionID != "" && installedVersionID == st.SelectedVersionID {
			installLabel = "Installed"
		} else if installedVersionID != "" {
			installLabel = "Update"
		}
		if st.Kind == "modpack" {
			installLabel = "Install modpack"
		}
		primitives.ButtonContent(installLabel, primitives.ButtonPrimary, nil).Style(saveSize).Disabled(func() bool {
			c := a.Modrinth.Get()
			if c.Installing || c.SelectedVersionID == "" {
				return true
			}
			if c.Kind == "datapack" && c.World == "" {
				return true
			}
			if unsupportedPackLoader(c) {
				return true
			}
			for _, hit := range c.Results {
				if hit.ProjectID == c.SelectedID && hit.InstalledVersionID != "" && hit.InstalledVersionID == c.SelectedVersionID {
					return true
				}
			}
			return false
		}).OnClick(func() { a.InstallSelectedModrinth() })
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
