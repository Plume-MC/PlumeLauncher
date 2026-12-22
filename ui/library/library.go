// Package library is the Home instance library screen (Solar Ember,
// app-rust home shell parity).
package library

import (
	"fmt"
	"strings"
	"time"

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
	titleRow   = s.Of(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center), s.Gap(12))
	titleSt    = s.Of(s.FontSize(26), s.FontWeight(s.Bold))
	mono       = s.Of(s.Font(theme.FontMono), s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	toolbarRow = s.Of(s.Width(s.Fill), s.Gap(10), s.Align(s.Center))
	chip       = s.Of(s.Padding(4, 10), s.Radius(12), s.FontSize(12), s.FontWeight(s.Semibold), primitives.LuxeAnimate)
	chipMuted  = s.Of(chip, s.Background(s.Palette.Surface), s.TextColor(s.Palette.TextMuted))
	cardBox    = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(8), s.Radius(14), s.Background(theme.Card), primitives.LuxeAnimate,
		s.Hover(s.Background(theme.CardHover), s.Y(-2), s.Scale(1.01), s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Color: s.RGBA(0, 0, 0, 0.28)})))
	cardHead    = s.Of(s.Width(s.Fill), s.Gap(12), s.Align(s.Center))
	cardBody    = s.Of(s.Gap(6), s.Grow(1), s.MinWidth(0))
	nameSt      = s.Of(s.FontSize(16), s.FontWeight(s.Bold), s.MaxLines(1))
	metaStripSt = s.Of(s.Width(s.Fill), s.Padding(8, 12), s.Gap(14), s.Radius(8), s.Background(theme.MetaStrip))
	metaIconSt  = s.Of(s.Width(15), s.Height(15), s.TextColor(s.Palette.TextMuted))
	metaTextSt  = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.MaxLines(1))
	emptyBox    = s.Of(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Padding(24), s.Gap(10), s.Radius(14), s.Background(theme.Card))
	createBtn   = s.Of(s.Height(40), s.Padding(8, 16), s.Radius(10), s.Gap(8), s.Align(s.Center), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), s.FontSize(14), s.FontWeight(s.Bold), primitives.LuxeAnimate,
		s.Hover(s.Background(s.Palette.AccentHover), s.Y(-1), s.Scale(1.02), s.Shadow(s.BoxShadow{Y: 6, Blur: 18, Color: s.Palette.Accent.Alpha(0.30)})),
		s.Pressed(s.Y(0), s.Scale(0.97)))
	selectSt  = s.Of(s.Height(40), s.Padding(8, 12), s.Radius(10), s.FontSize(13), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Background(theme.Strip), primitives.LuxeAnimate, s.Hover(s.Background(s.Palette.SurfaceHover)))
	allInstSt = s.Of(s.FontSize(18), s.FontWeight(s.Bold))
	searchSt  = s.Of(s.Width(s.Fill), s.Height(40), s.FontSize(13))
	popupSt   = s.Of(s.Padding(6), s.Gap(2), s.Radius(10), s.MaxHeight(300), s.Overflow(s.Scroll), s.Background(theme.Popover))
	itemSt    = s.Of(s.Padding(8, 10), s.Radius(8), s.FontSize(13), primitives.LuxeAnimate, s.Hover(s.Background(s.Palette.SurfaceHover)))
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
		ui.Row().Style(s.Gap(12), s.Align(s.End)).Children(func() {
			ui.Text("Your Minecraft").Style(titleSt)
			ui.Text(func() string {
				n := a.Count().Get()
				if n == 1 {
					return "1 instance"
				}
				return fmt.Sprintf("%d instances", n)
			}).Style(s.FontSize(14), s.TextColor(s.Palette.TextMuted))
			ui.Show(func() bool { return appmodel.LiveStatus(a.Store.Get()) != "" }, func() {
				ui.Text(func() string { return appmodel.LiveStatus(a.Store.Get()) }).Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(theme.Info))
			})
		})
		ui.ButtonBase().Label("New Instance").Style(createBtn).OnClick(func() { a.OpenCreate() }).Children(func() {
			ui.Icon(assets.Icon("plus")).Style(s.Width(16), s.Height(16))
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
			ui.SearchField(a.Query).Label("Search instances").Placeholder("Search instances...").Style(searchSt)
		})
		selectControl(a.LoaderFilter, loaderChoices, loaderLabel, "Filter by loader", 164)
		selectControl(a.Sort, sortChoices, sortLabel, "Sort instances", 196)
	})
}

func selectControl(sel *ui.Signal[string], choices []string, label func(string) string, accessible string, width float32) {
	parts := ui.SelectBase(sel)
	parts.Trigger.Label(accessible).Style(selectSt, s.Width(width)).Children(func() {
		ui.Text(func() string { return label(sel.Get()) })
		ui.Icon(assets.Icon("chevron-down")).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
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
			ui.Text("No matching instances.").Style(s.Padding(32), s.FontSize(14), s.TextColor(s.Palette.TextMuted), s.Width(s.Fill), s.TextAlign(s.Center))
		}, func() {
			grid(a)
		})
	})
}

func emptyState() {
	ui.Column().Style(emptyBox).Children(func() {
		ui.Icon(assets.Icon("box")).Style(s.Width(48), s.Height(48), s.TextColor(s.Palette.TextMuted))
		ui.Text("No instances yet").Style(s.FontSize(18), s.FontWeight(s.Bold))
		ui.Text("Create your first instance (Vanilla, Fabric, or Quilt). Files stay isolated under your data root.").Style(s.FontSize(14), s.TextColor(s.Palette.TextMuted))
	})
}

// gridColumns is the home shelf grid: 4 equal columns at 1920
// (3 at the 1280 floor). RepeatAutoFill keeps the empty trailing
// tracks, so a partial last row uses the same column widths as full
// rows; a fixed Repeat would widen them.
var gridColumns = s.Of(s.Columns(s.RepeatAutoFill(s.Fr(1).Min(360))), s.Gap(12), s.Align(s.Stretch))

func grid(a *appmodel.App) {
	ui.ScrollView().Style(s.Grow(1), s.Height(0), s.Width(s.Fill)).Children(func() {
		ui.Box().Style(gridColumns).Children(func() {
			ui.For(a.Shelf, func(i instances.Instance) string { return i.ID }, func(i instances.Instance) {
				cardItem(a, i)
			})
		})
	})
}

// cardItem wraps a card with a staggered entrance so the shelf
// settles in with a soft rise. Enter delay comes from the card's
// reactive index (capped at 8): the transition is built inside a
// style binding so the index read is tracked and the delay recomputes
// when rows move. Hover feedback lives on cardBox.
func cardItem(a *appmodel.App, i instances.Instance) {
	pos := a.Store.SelectFunc(func(m *appmodel.Model) int {
		for idx, inst := range m.Instances {
			if inst.ID == i.ID {
				return idx
			}
		}
		return 0
	}, func(x, y int) bool { return x == y })
	enter := s.Of(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Dynamic(func() s.Attr {
			delay := time.Duration(min(pos.Get(), 8)) * 30 * time.Millisecond
			return s.Of(
				ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 320 * time.Millisecond, Ease: ui.CubicBezier(0.16, 1, 0.3, 1), Delay: delay}, Pose: true, Opacity: true}),
				s.Enter(s.Opacity(0), s.Y(18), s.Scale(0.97)),
				s.Exit(s.Opacity(0), s.Y(8), s.Scale(0.98)),
			)
		}),
	)
	ui.Box().Style(enter).Children(func() { card(a, i) })
}

func card(a *appmodel.App, i instances.Instance) {
	state := a.Store.SelectFunc(func(m *appmodel.Model) string { return m.States[i.ID] }, func(x, y string) bool { return x == y })
	ui.Column().Style(s.Of(cardBox, s.Dynamic(func() s.Attr {
		if state.Get() == "running" {
			return s.Background(theme.Strip)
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
				ui.Text(i.Name).Style(nameSt)
				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Text(loaderLabel(string(i.Loader))).Style(chipLoader(i.Loader))
				})
			})
		})
		ui.Row().Style(metaStripSt).Children(func() {
			metaItems(func() instances.Instance { return i })
		})
		// Progress strip in flow: downloading cards grow slightly
		// taller than the rest; row stretch keeps them uniform per row.
		cardProgress(a, i)
		cardActions(a, i)
	})
}

// metaSeg is one icon + text segment of the instance meta row.
type metaSeg struct{ icon, text string }

// metaSegments splits the stable meta line (app-rust meta_segments)
// into icon-bearing parts: Minecraft version, playtime, last played.
func metaSegments(i instances.Instance) []metaSeg {
	played := "0m"
	if i.PlaytimeSeconds > 0 {
		played = formatPlaytime(i.PlaytimeSeconds)
	}
	last := "Never played"
	if i.LastPlayedAt != nil {
		last = i.LastPlayedAt.Format("2 Jan 2006, 15:04")
	}
	return []metaSeg{
		{icon: "world", text: i.MCVersion},
		{icon: "clock", text: played},
		{icon: "calendar", text: last},
	}
}

// metaItems renders the three meta segments; the last one takes the
// remaining room and truncates with an ellipsis.
func metaItems(get func() instances.Instance) {
	segs := []metaSeg{{icon: "world"}, {icon: "clock"}, {icon: "calendar"}}
	for k, seg := range segs {
		idx, last := k, k == len(segs)-1
		rowSt := s.Of(s.Gap(6), s.Align(s.Center))
		textSt := metaTextSt
		if last {
			rowSt = s.Of(rowSt, s.Grow(1), s.MinWidth(0))
			textSt = s.Of(metaTextSt, s.Grow(1), s.MinWidth(0))
		}
		ui.Row().Style(rowSt).Children(func() {
			ui.Icon(assets.Icon(seg.icon)).Style(metaIconSt)
			ui.Text(func() string { return metaSegments(get())[idx].text }).Style(textSt)
		})
	}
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
		return s.Of(chip, s.Background(theme.Quilt.Alpha(0.18)), s.TextColor(theme.Quilt))
	default:
		return s.Of(chip, s.Background(s.Palette.Success.Alpha(0.15)), s.TextColor(s.Palette.Success))
	}
}

// Banner chips sit on scene art, so they use deep fills with warm
// paper text in both themes instead of tinted fills.
func chipLoaderBanner(l instances.LoaderType) s.Attr {
	switch l {
	case instances.LoaderFabric:
		return s.Of(chip, s.Background(theme.BannerFabric), s.TextColor(theme.OnBanner))
	case instances.LoaderQuilt:
		return s.Of(chip, s.Background(theme.BannerQuilt), s.TextColor(theme.OnBanner))
	default:
		return s.Of(chip, s.Background(theme.BannerVanilla), s.TextColor(theme.OnBanner))
	}
}

func chipStateBanner(st instances.InstanceState) s.Attr {
	switch st {
	case instances.StateReady, instances.StateRunning:
		return s.Of(chip, s.Background(theme.BannerVanilla), s.TextColor(theme.OnBanner))
	case instances.StateDownloading, instances.StatePlanning, instances.StateVerifying:
		return s.Of(chip, s.Background(theme.BannerInfo), s.TextColor(theme.OnBanner))
	case instances.StateFailed, instances.StateCrashed:
		return s.Of(chip, s.Background(theme.BannerDanger), s.TextColor(theme.OnBanner))
	default:
		return s.Of(chip, s.Background(theme.BannerNeutralBg), s.TextColor(theme.OnBanner))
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
