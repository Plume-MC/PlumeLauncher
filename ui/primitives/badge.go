package primitives

import (
	"plumelauncher/ui/theme"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BadgeKind names a semantic badge look.
type BadgeKind int

const (
	BadgeNeutral BadgeKind = iota
	BadgeAccent
	BadgeSuccess
	BadgeWarning
	BadgeDanger
	BadgeInfo
)

var (
	badgeBase    = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.Padding(2, 8), s.Radius(10), s.FontSize(12), s.FontWeight(s.Semibold))
	badgeNeutral = s.Of(
		s.FontWeight(s.Medium), s.Background(theme.MetaStrip), s.TextColor(s.Palette.TextMuted),
	)
	badgeAccent  = s.Of(s.Background(theme.AccentTint), s.TextColor(theme.AccentForeground))
	badgeSuccess = s.Of(s.Background(theme.SuccessTint), s.TextColor(s.Palette.Success))
	badgeWarning = s.Of(s.Background(theme.WarningTint), s.TextColor(s.Palette.Warning))
	badgeDanger  = s.Of(s.Background(theme.DangerTint), s.TextColor(s.Palette.Danger))
	badgeInfo    = s.Of(s.Background(theme.InfoTint), s.TextColor(theme.Info))
)

// BadgeLook returns the semantic color bundle for a kind.
func BadgeLook(kind BadgeKind) s.Attr {
	switch kind {
	case BadgeAccent:
		return badgeAccent
	case BadgeSuccess:
		return badgeSuccess
	case BadgeWarning:
		return badgeWarning
	case BadgeDanger:
		return badgeDanger
	case BadgeInfo:
		return badgeInfo
	default:
		return badgeNeutral
	}
}

// Badge is a short status label; its text always carries the meaning.
func Badge[V ui.StringValue](text V, kind BadgeKind) ui.Element {
	el := ui.Box().BaseStyle(badgeBase, BadgeLook(kind))
	el.Children(func() {
		ui.Text(text).Style(s.NoWrap(true))
	})
	return el
}
