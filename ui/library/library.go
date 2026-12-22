// Package library is the Home instance library screen (Fase 4: read-only
// recreation of the Wails layout with Solar Ember tokens).
package library

import (
	"fmt"
	"strings"

	"plumelauncher/assets"
	"plumelauncher/internal/instances"
	"plumelauncher/ui/appmodel"
	"plumelauncher/ui/primitives"
	"plumelauncher/ui/theme"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	page       = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16, 24), s.Gap(16))
	titleRow   = s.Of(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.End), s.Gap(12))
	titleSt    = s.Of(s.FontSize(22), s.FontWeight(s.Bold))
	mono       = s.Of(s.Font(theme.FontMono), s.FontSize(11), s.TextColor(s.Palette.TextMuted))
	toolbarRow = s.Of(s.Width(s.Fill), s.Gap(8), s.Align(s.Center))
	chip       = s.Of(s.Padding(3, 8), s.Radius(10), s.FontSize(11), s.FontWeight(s.Medium))
	chipMuted  = s.Of(chip, s.Background(s.Palette.Surface), s.TextColor(s.Palette.TextMuted))
	cardBox    = s.Of(s.Width(s.Fill), s.Padding(16), s.Gap(12), s.Radius(12), s.Background(theme.Card), s.BorderWidth(1), s.BorderColor(s.Palette.Border), ui.Animate(&ui.Transition{Animation: primitives.AnimPanel, Pose: true, Opacity: true, Position: true}), s.Enter(s.Opacity(0), s.Y(10)), s.Exit(s.Opacity(0), s.Y(6)))
	cardHead   = s.Of(s.Gap(10), s.Align(s.Start))
	cardBody   = s.Of(s.Gap(4), s.Grow(1))
	nameSt     = s.Of(s.FontSize(14), s.FontWeight(s.Bold))
	emptyBox   = s.Of(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Padding(24), s.Gap(8), s.Radius(12), s.BorderWidth(1), s.BorderStyle(s.Dashed), s.BorderColor(s.Palette.Border))
	createBtn  = s.Of(s.Height(36), s.Padding(6, 14), s.Radius(8), s.Gap(6), s.Align(s.Center), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), s.FontSize(13), s.FontWeight(s.Bold), s.Hover(s.Background(s.Palette.AccentHover)))
	selectSt   = s.Of(s.Height(36), s.Padding(6, 10), s.Radius(8), s.FontSize(12), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	allInstSt  = s.Of(s.FontSize(16), s.FontWeight(s.Bold))
	metaSt     = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
	popupSt    = s.Of(s.Padding(4), s.Gap(2), s.Radius(8), s.MaxHeight(280), s.Overflow(s.Scroll), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	itemSt     = s.Of(s.Padding(4, 8), s.Radius(6), s.FontSize(12), s.Hover(s.Background(s.Palette.SurfaceHover)))
)

var loaderChoices = []string{"", "vanilla", "fabric", "quilt"}
var sortChoices = []string{"recent", "newest", "oldest", "name"}

func loaderLabel(v string) string {
	if v == "" {
		return "All loaders"
	}
	return strings.ToUpper(v[:1]) + v[1:]
}

func sortLabel(v string) string {
	if v == "recent" {
		return "Recently played"
	}
	return strings.ToUpper(v[:1]) + v[1:]
}

// View is the library screen content. It assumes the persistent shell
// (TopBar) is already mounted above it.
func View(a *appmodel.App) {
	ui.Column().Style(page).Children(func() {
		header(a)
		featured(a)
		filters(a)
		body(a)
		CreateDialog(a)
		DetailSheet(a)
		DeleteDialog(a)
	})
}

func header(a *appmodel.App) {
	ui.Row().Style(titleRow).Children(func() {
		ui.Row().Style(s.Gap(10), s.Align(s.End)).Children(func() {
			ui.Text("Your Minecraft").Style(titleSt)
			ui.Text(func() string {
				n := a.Count().Get()
				if n == 1 {
					return "1 instance"
				}
				return fmt.Sprintf("%d instances", n)
			}).Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
			ui.Show(func() bool { return appmodel.LiveStatus(a.Store.Get()) != "" }, func() {
				ui.Text(func() string { return appmodel.LiveStatus(a.Store.Get()) }).Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(theme.Info))
			})
		})
		ui.ButtonBase().Label("New Instance").Style(createBtn).OnClick(func() { a.OpenCreate() }).Children(func() {
			ui.Icon(assets.Icon("plus")).Style(s.Width(14), s.Height(14))
			ui.Text("New Instance")
		})
	})
}

// filters renders unconditionally (mounted once with the page):
// recreating the row on the 0->1 count transition raced goroutine
// post flushes in tests. The hero still hides itself when empty.
func filters(a *appmodel.App) {
	ui.Row().Style(toolbarRow).Children(func() {
		ui.Text("All instances").Style(allInstSt)
		ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.SearchField(a.Query).Label("Search instances").Placeholder("Search instances...").Style(s.Width(s.Fill), s.Height(36), s.FontSize(12))
		})
		selectControl(a.LoaderFilter, loaderChoices, loaderLabel, "Filter by loader", 144)
		selectControl(a.Sort, sortChoices, sortLabel, "Sort instances", 176)
	})
}

func selectControl(sel *ui.Signal[string], choices []string, label func(string) string, accessible string, width float32) {
	parts := ui.SelectBase(sel)
	parts.Trigger.Label(accessible).Style(selectSt, s.Width(width)).Children(func() {
		ui.Text(func() string { return label(sel.Get()) })
		ui.Icon(assets.Icon("chevron-down")).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted))
	})
	parts.Popup(func(panel ui.Element) {
		panel.Style(popupSt)
		for _, c := range choices {
			parts.Item(c).Label(label(c)).Style(itemSt).Children(func() {
				ui.Text(label(c))
			})
		}
	})
}

func body(a *appmodel.App) {
	ui.Show(func() bool { return a.Count().Get() == 0 }, func() {
		emptyState()
	}, func() {
		ui.Show(func() bool { return len(a.Filtered.Get()) == 0 }, func() {
			ui.Text("No matching instances.").Style(s.Padding(32), s.TextColor(s.Palette.TextMuted), s.Width(s.Fill), s.TextAlign(s.Center))
		}, func() {
			grid(a)
		})
	})
}

func emptyState() {
	ui.Column().Style(emptyBox).Children(func() {
		ui.Icon(assets.Icon("box")).Style(s.Width(40), s.Height(40), s.TextColor(s.Palette.TextMuted))
		ui.Text("No instances yet").Style(s.FontSize(16), s.FontWeight(s.Bold))
		ui.Text("Create your first instance (Vanilla, Fabric, or Quilt). Files stay isolated under your data root.").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	})
}

func grid(a *appmodel.App) {
	ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.Height(0)).Children(func() {
		ui.GridView(a.Shelf, func(i instances.Instance) string { return i.ID }, func(i instances.Instance, _ ui.ListRow) {
			card(a, i)
		}).CellSize(460, 140).Label("Instances").Style(s.Width(s.Fill), s.Grow(1), s.Height(0), s.Gap(12), s.Padding(0))
	})
}

func card(a *appmodel.App, i instances.Instance) {
	state := a.Store.SelectFunc(func(m *appmodel.Model) string { return m.States[i.ID] }, func(x, y string) bool { return x == y })
	ui.Column().Style(s.Of(cardBox, s.Dynamic(func() s.Attr {
		if state.Get() == "running" {
			return s.Background(s.Palette.SurfaceHover)
		}
		return s.Background(theme.Card)
	}))).Children(func() {
		ui.Row().Style(cardHead).Children(func() {
			icon := a.Store.SelectFunc(func(m *appmodel.Model) *ui.Bitmap {
				if m.Icons == nil {
					return nil
				}
				return m.Icons[i.ID]
			}, func(x, y *ui.Bitmap) bool { return x == y })
			ui.DynamicOn(func() bool { return icon.Get() != nil }, func(has bool) {
				if has {
					ui.Image(icon.Peek()).Style(s.Width(48), s.Height(48), s.Radius(10))
				} else {
					ui.Image(assets.LoaderIcon(string(i.Loader))).Style(s.Width(48), s.Height(48), s.Radius(10))
				}
			})
			ui.Column().Style(cardBody).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
					ui.Text(i.Name).Style(s.Of(nameSt, s.Grow(1), s.MinWidth(0), s.MaxLines(1)))
					ui.Text(loaderLabel(string(i.Loader))).Style(chipLoader(i.Loader))
					ui.ButtonBase().Label("Open details for "+i.Name).Style(s.Width(28), s.Height(28), s.Radius(6), s.Align(s.Center), s.Justify(s.Center), s.Hover(s.Background(s.Palette.SurfaceHover))).OnClick(func() {
						a.OpenDetail(i)
					}).Children(func() {
						ui.Icon(assets.Icon("settings")).Style(s.Width(15), s.Height(15))
					})
				})
				ui.Text(metaLine(i)).Style(metaSt)
			})
		})
		cardProgress(a, i)
		cardActions(a, i)
	})
}

// metaLine is one stable meta line (app-rust meta_segments):
// version, playtime (0m when never played), last played.
func metaLine(i instances.Instance) string {
	played := "0m"
	if i.PlaytimeSeconds > 0 {
		played = formatPlaytime(i.PlaytimeSeconds)
	}
	last := "Never played"
	if i.LastPlayedAt != nil {
		last = i.LastPlayedAt.Format("2 Jan 2006, 15:04")
	}
	return i.MCVersion + " \u00b7 " + played + " \u00b7 " + last
}

func formatPlaytime(seconds int64) string {
	totalMin := seconds / 60
	if totalMin < 1 {
		return "under a minute"
	}
	h, m := totalMin/60, totalMin%60
	switch {
	case h == 0:
		return fmt.Sprintf("%dm", m)
	case m == 0:
		return fmt.Sprintf("%dh", h)
	default:
		return fmt.Sprintf("%dh %dm", h, m)
	}
}

func stateLabel(st instances.InstanceState) string {
	switch st {
	case instances.StateNotInstalled:
		return "Not installed"
	case instances.StatePlanning:
		return "Planning"
	case instances.StateDownloading:
		return "Downloading"
	case instances.StateVerifying:
		return "Verifying"
	case instances.StateReady:
		return "Ready"
	case instances.StateRunning:
		return "Running"
	case instances.StateStopped:
		return "Stopped"
	case instances.StateCrashed:
		return "Crashed"
	case instances.StateFailed:
		return "Failed"
	}
	return "Unknown"
}

func chipLoader(l instances.LoaderType) s.Attr {
	switch l {
	case instances.LoaderFabric:
		return s.Of(chip, s.Background(s.Palette.Warning.Alpha(0.15)), s.TextColor(s.Palette.Warning))
	case instances.LoaderQuilt:
		return s.Of(chip, s.Background(theme.Link.Alpha(0.15)), s.TextColor(theme.Link))
	default:
		return s.Of(chip, s.Background(s.Palette.Success.Alpha(0.15)), s.TextColor(s.Palette.Success))
	}
}

func chipState(st instances.InstanceState) s.Attr {
	switch st {
	case instances.StateReady, instances.StateRunning:
		return s.Of(chip, s.Background(s.Palette.Success.Alpha(0.15)), s.TextColor(s.Palette.Success))
	case instances.StateDownloading, instances.StatePlanning, instances.StateVerifying:
		return s.Of(chip, s.Background(theme.Info.Alpha(0.15)), s.TextColor(theme.Info))
	case instances.StateFailed, instances.StateCrashed:
		return s.Of(chip, s.Background(s.Palette.Danger.Alpha(0.15)), s.TextColor(s.Palette.Danger))
	default:
		return chipMuted
	}
}
