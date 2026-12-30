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
	// Result rows are left-aligned cards, like the reference content tab.
	rowCard = s.Of(
		s.Direction(s.Horizontal), s.Width(s.Fill), s.Align(s.Start), s.Justify(s.Start), s.NoShrink(false),
		s.Padding(10, 12), s.Gap(10), s.Radius(10), s.Background(theme.Strip),
		primitives.LuxeAnimate,
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Pressed(s.Scale(0.99)),
	)
	rowSelected  = s.Of(s.Background(theme.MetaStrip), s.BorderWidth(1), s.BorderColor(s.Palette.Accent))
	iconSlot     = s.Of(s.Width(40), s.Height(40), s.Radius(8), s.NoShrink(true), s.Overflow(s.Clip), s.Align(s.Center), s.Justify(s.Center), s.Background(theme.MetaStrip))
	detailPane   = s.Of(s.Width(400), s.MinWidth(320), s.NoShrink(true), s.Height(s.Fill), s.Padding(14), s.Radius(12), s.Background(theme.MetaStrip), s.Overflow(s.Clip))
	browserKinds = []struct{ id, label string }{
		{"mod", "Mods"},
		{"resourcepack", "Resource packs"},
		{"shaderpack", "Shader packs"},
		{"datapack", "Datapacks"},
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

			ui.Show(func() bool {
				return a.PackInstall != nil && (a.PackInstall.Get().Active || a.PackInstall.Get().Error != "")
			}, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(0, 20), s.Gap(6)).Children(func() {
					packInstallBanner(a)
					packInstallFailed(a)
				})
			})
			ui.Column().Style(s.Width(s.Fill), s.Gap(6), s.Padding(8, 20)).Children(func() {
				modrinthSearchRow(a)
				ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
					for _, k := range browserKinds {
						kind := k
						primitives.SegmentButton(kind.label, func() bool {
							return a.Modrinth.Get().Kind == kind.id
						}, func() { a.SetModrinthKind(kind.id) })
					}
				})
				modrinthSortRow(a)
				modrinthFilterBar(a)
				modrinthErrorRow(a)
			})

			ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.Height(0), s.Gap(16), s.Padding(8, 20, 16, 20), s.Align(s.Start)).Children(func() {
				ui.Box().Style(s.Grow(1), s.Width(0), s.MinWidth(0), s.Height(s.Fill)).Children(func() {
					modrinthResultsPane(a)
				})
				ui.Box().Style(detailPane).Children(func() {
					modrinthDetail(a)
				})
			})
		})
	})
}

// modrinthSearchRow is the shared search input + Search button.
func modrinthSearchRow(a *appmodel.App) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
		q := ui.NewSignal(a.Modrinth.Peek().Query)
		ui.Watch(func() string { return q.Get() }, func(v string, _ string) { a.SetModrinthQuery(v) })
		ui.Watch(func() string { return a.Modrinth.Get().Query }, func(v string, _ string) {
			if q.Peek() != v {
				q.Set(v)
			}
		})
		ui.Box().Style(s.Grow(1), s.Width(0), s.MinWidth(0)).Children(func() {
			el := primitives.Input(q)
			el.Element.Style(fieldInput)
			el.Label("Search Modrinth").Placeholder("Search Modrinth")
			el.OnSubmit(func() { a.SearchModrinthBrowser() })
		})
		primitives.ButtonContent("Search", primitives.ButtonPrimary, nil).Style(saveSize).OnClick(func() {
			a.SetModrinthQuery(q.Peek())
			a.SearchModrinthBrowser()
		})
	})
}

// modrinthSortRow is the shared sort chip row.
func modrinthSortRow(a *appmodel.App) {
	ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
		for _, sk := range browserSorts {
			sortID := sk
			primitives.ToggleChip(sortID.label, func() bool {
				return a.Modrinth.Get().Sort == sortID.id
			}, func() { a.SetModrinthSort(sortID.id) })
		}
	})
}

func modrinthErrorRow(a *appmodel.App) {
	ui.Show(func() bool { return a.Modrinth.Get().Error != "" }, func() {
		ui.Text(func() string { return a.Modrinth.Get().Error }).Style(errText)
	})
}

// modrinthResultsPane is the scrollable results list plus its pager.
func modrinthResultsPane(a *appmodel.App) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(8)).Children(func() {
		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.Height(0)).Children(func() {
			modrinthResults(a)
		})
		modrinthPager(a)
	})
}

// modrinthFilterBar renders the Minecraft version + loader filters. The
// loader filter only applies to mods and modpacks (Modrinth tags shaders
// by renderer, and resource packs/datapacks carry no loader tag).
func modrinthFilterBar(a *appmodel.App) {
	ui.Row().Style(s.Gap(8), s.Wrap(true), s.Align(s.Center)).Children(func() {
		ui.Text("Filter").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))

		vSig := ui.NewSignal(a.Modrinth.Peek().FilterVersion)
		ui.Watch(func() string { return vSig.Get() }, func(v string, _ string) {
			cur := a.Modrinth.Peek()
			if cur.FilterVersion != v {
				a.SetModrinthFilter(v, cur.FilterLoader)
			}
		})
		ui.Watch(func() string { return a.Modrinth.Get().FilterVersion }, func(v string, _ string) {
			if vSig.Peek() != v {
				vSig.Set(v)
			}
		})
		primitives.Select(vSig, "Minecraft version filter", primitives.SelectSmall,
			func() string {
				if v := vSig.Get(); v != "" {
					return v
				}
				return "Any version"
			},
			func() []primitives.SelectOption[string] {
				st := a.Modrinth.Peek()
				opts := []primitives.SelectOption[string]{{Value: "", Label: "Any version"}}
				seen := map[string]bool{"": true}
				add := func(v string) {
					if v != "" && !seen[v] {
						seen[v] = true
						opts = append(opts, primitives.SelectOption[string]{Value: v, Label: v})
					}
				}
				add(st.FilterVersion)
				for _, v := range st.VersionOptions {
					add(v)
				}
				return opts
			})

		ui.Show(func() bool {
			k := a.Modrinth.Get().Kind
			return k == "mod" || k == "modpack"
		}, func() {
			loaderOptions := []struct{ value, label string }{
				{"", "Any loader"},
				{"fabric", "Fabric"},
				{"quilt", "Quilt"},
				{"forge", "Forge"},
				{"neoforge", "NeoForge"},
			}
			loaderLabel := func(v string) string {
				for _, o := range loaderOptions {
					if o.value == v {
						return o.label
					}
				}
				return v
			}
			lSig := ui.NewSignal(a.Modrinth.Peek().FilterLoader)
			ui.Watch(func() string { return lSig.Get() }, func(v string, _ string) {
				cur := a.Modrinth.Peek()
				if cur.FilterLoader != v {
					a.SetModrinthFilter(cur.FilterVersion, v)
				}
			})
			ui.Watch(func() string { return a.Modrinth.Get().FilterLoader }, func(v string, _ string) {
				if lSig.Peek() != v {
					lSig.Set(v)
				}
			})
			primitives.Select(lSig, "Loader filter", primitives.SelectSmall,
				func() string { return loaderLabel(lSig.Get()) },
				func() []primitives.SelectOption[string] {
					opts := make([]primitives.SelectOption[string], 0, len(loaderOptions))
					for _, o := range loaderOptions {
						opts = append(opts, primitives.SelectOption[string]{Value: o.value, Label: o.label})
					}
					return opts
				})
		})
	})
}

func modrinthPager(a *appmodel.App) {
	ui.DynamicOn(func() string {
		st := a.Modrinth.Get()
		return fmt.Sprintf("pager:%d|%d", st.Page, st.Total)
	}, func(string) {
		st := a.Modrinth.Peek()
		pageBar(st.Page, st.Total, a.SetModrinthPage)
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
		ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
			for _, hit := range snapshot.Results {
				current := hit
				row := ui.ButtonBase().Label(current.Title).BaseStyle(rowCard)
				if snapshot.SelectedID == current.ProjectID {
					row.Style(rowSelected)
				}
				row.Children(func() {
					ui.Box().Style(iconSlot).Children(func() {
						if bmp := snapshot.Icons[current.ProjectID]; bmp != nil {
							ui.Image(func() ui.ImageSource { return bmp }).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
						} else {
							initial := ""
							if r := []rune(current.Title); len(r) > 0 {
								initial = strings.ToUpper(string(r[0]))
							}
							ui.Text(initial).Style(s.FontSize(16), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted))
						}
					})
					ui.Box().Style(s.Grow(1), s.Width(0), s.MinWidth(0)).Children(func() {
						ui.Column().Style(s.Gap(2)).Children(func() {
							ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
								ui.Text(current.Title).Style(s.FontSize(14), s.FontWeight(s.Semibold), s.MaxLines(1))
								if current.Author != "" {
									ui.Text("by "+current.Author).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
								}
								primitives.Badge(formatDownloads(current.Downloads), primitives.BadgeNeutral)
								if current.Installed {
									primitives.Badge("Installed", primitives.BadgeSuccess)
								}
							})
							if current.Description != "" {
								ui.Text(current.Description).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
							}
						})
					})
				})
				row.OnClick(func() { a.SelectModrinthProject(current.ProjectID) })
			}
		})
	})
}

func modrinthResultsSignature(st appmodel.ModrinthState) string {
	var b strings.Builder
	fmt.Fprintf(&b, "loading:%v|page:%d|total:%d|sel:%s;", st.Loading, st.Page, st.Total, st.SelectedID)
	for _, hit := range st.Results {
		fmt.Fprintf(&b, "%s|%v|%s|%d;", hit.ProjectID, hit.Installed, hit.InstalledVersionID, len(st.Icons))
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
	installedVersionID := ""
	for _, hit := range st.Results {
		if hit.ProjectID == st.SelectedID {
			installedVersionID = hit.InstalledVersionID
			break
		}
	}
	return fmt.Sprintf("%s|%s|%d|%d|%v|%d/%d|%s|%d|%v|inst:%s",
		st.SelectedID, st.SelectedVersionID, len(st.Versions), len(st.Dependencies),
		st.Installing, st.ProgressDone, st.ProgressTotal, st.World, len(st.Worlds), st.LoadingVersions, installedVersionID)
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
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(10)).Children(func() {
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Box().Style(s.Width(56), s.Height(56), s.Radius(10), s.NoShrink(true), s.Overflow(s.Clip), s.Background(theme.Card), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				if bmp := st.Icons[st.SelectedID]; bmp != nil {
					ui.Image(func() ui.ImageSource { return bmp }).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
				} else {
					ui.Text("").Style(s.Width(8), s.Height(8))
				}
			})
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
				ui.Text("No worlds in this instance yet. Create a world in Minecraft or import one from Content → Worlds first.").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
			} else {
				ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
					for _, w := range st.Worlds {
						world := w
						primitives.ToggleChip(world.Name, func() bool {
							return a.Modrinth.Get().World == world.Name
						}, func() { a.SetModrinthWorld(world.Name) })
					}
				})
				ui.Text("Installs only into the selected world; switching world changes the Installed status.").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			}
		}

		ui.Text("Version").Style(fieldLabel)
		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.Height(0)).Children(func() {
			if st.LoadingVersions {
				ui.Text("Loading versions...").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
			} else if len(st.Versions) == 0 {
				ui.Text("No compatible versions for this instance.").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
			} else {
				shown := st.Versions
				if len(shown) > 8 {
					shown = shown[:8]
				}
				ui.Column().Style(s.Gap(10)).Children(func() {
					ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
						for _, version := range shown {
							v := version
							label := v.VersionNumber
							if label == "" {
								label = v.Name
							}
							if label == "" {
								label = v.ID
							}
							primitives.ToggleChip(label, func() bool {
								return a.Modrinth.Get().SelectedVersionID == v.ID
							}, func() { a.SetModrinthVersion(v.ID) })
						}
					})
					if len(st.Versions) > len(shown) {
						ui.Text(fmt.Sprintf("%d more versions hidden", len(st.Versions)-len(shown))).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
					}
					for _, v := range st.Versions {
						if v.ID != st.SelectedVersionID {
							continue
						}
						if len(v.GameVersions) > 0 || len(v.Loaders) > 0 {
							ui.Text("Minecraft "+strings.Join(v.GameVersions, ", ")+" · "+strings.Join(v.Loaders, ", ")).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(2))
						}
					}
					if len(st.Dependencies) > 0 {
						ui.Text("Dependencies").Style(fieldLabel)
						ui.Column().Style(s.Gap(4)).Children(func() {
							for _, dep := range st.Dependencies {
								title := dep.ProjectTitle
								if title == "" {
									title = dep.ProjectID
								}
								ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
									ui.Text(title).Style(s.FontSize(13), s.MaxLines(1))
									primitives.Badge(dep.DependencyType, primitives.BadgeNeutral)
									if dep.Installed {
										primitives.Badge("Installed", primitives.BadgeSuccess)
									}
								})
							}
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
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
			primitives.ButtonContent(installLabel, primitives.ButtonPrimary, nil).Style(saveSize).Disabled(func() bool {
				c := a.Modrinth.Get()
				if c.Installing || c.SelectedVersionID == "" {
					return true
				}
				if a.PackInstall != nil && a.PackInstall.Get().Active {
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
	})
}

// packInstallBanner shows the background modpack install progress when
// one is running, regardless of which modal is open.
func packInstallBanner(a *appmodel.App) {
	if a.PackInstall == nil {
		return
	}
	ui.Show(func() bool { return a.PackInstall.Get().Active }, func() {
		ui.DynamicOn(func() string {
			p := a.PackInstall.Get()
			return fmt.Sprintf("%v|%d|%d", p.Active, p.Done, p.Total)
		}, func(string) {
			p := a.PackInstall.Peek()
			ui.Column().Style(s.Width(s.Fill), s.Padding(10, 12), s.Gap(8), s.Radius(10), s.Background(theme.MetaStrip)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(10)).Children(func() {
					ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
						ui.Text("Installing modpack").Style(s.FontSize(13), s.FontWeight(s.Semibold))
						ui.Text(p.PackTitle+packVersionSuffix(p.Version)).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
					})
					primitives.ButtonContent("Cancel install", primitives.ButtonSoft, nil).Style(ghostSize).OnClick(func() { a.CancelModrinthInstall() })
				})
				ui.ProgressBar(func() float64 {
					if p.Total > 0 {
						return float64(p.Done) / float64(p.Total)
					}
					return 0
				}).Label("Modpack download progress").Style(s.Height(8), s.Radius(4))
				ui.Text(func() string {
					if p.Total > 0 {
						return fmt.Sprintf("Downloading %s of %s", formatBytes(p.Done), formatBytes(p.Total))
					}
					return "Working..."
				}).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
		})
	})
}

// packInstallFailed shows the error of a finished modpack install when
// there is no other modal open to carry it.
func packInstallFailed(a *appmodel.App) {
	if a.PackInstall == nil {
		return
	}
	ui.Show(func() bool {
		p := a.PackInstall.Get()
		return !p.Active && p.Error != ""
	}, func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(10), s.Padding(8, 12), s.Radius(10), s.Background(theme.DangerTint)).Children(func() {
			ui.Text(func() string { return a.PackInstall.Get().Error }).Style(errText, s.Grow(1), s.MinWidth(0))
			primitives.ButtonContent("Dismiss install error", primitives.ButtonSoft, nil).Style(ghostSize).OnClick(func() { a.ClearPackInstallError() })
		})
	})
}

func packVersionSuffix(v string) string {
	if v == "" {
		return ""
	}
	return " · " + v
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
