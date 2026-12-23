package primitives

import (
	"plumelauncher/assets"
	"plumelauncher/ui/theme"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SelectSize picks the trigger/popup scale.
type SelectSize int

const (
	SelectSmall SelectSize = iota
	SelectMedium
	SelectLarge
)

// SelectOption is one choice in a Select.
type SelectOption[T comparable] struct {
	Value T
	Label string
}

var (
	selectTriggerSM = s.Of(
		s.Direction(s.Horizontal), s.Height(40), s.Padding(8, 12), s.Radius(10), s.Gap(6), s.FontSize(13),
		s.Align(s.Center), s.Justify(s.SpaceBetween), s.NoShrink(true),
		s.Background(theme.Strip), LuxeAnimate,
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
	selectTriggerMD = s.Of(
		s.Direction(s.Horizontal), s.Width(s.Fill), s.Height(42), s.Padding(8, 12), s.Radius(10), s.Gap(6), s.FontSize(14),
		s.Align(s.Center), s.Justify(s.SpaceBetween), s.NoShrink(true),
		s.Background(theme.MetaStrip), LuxeAnimate,
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
	selectTriggerLG = s.Of(
		s.Direction(s.Horizontal), s.Width(s.Fill), s.Height(48), s.Padding(10, 14), s.Radius(12), s.FontSize(15),
		s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8), s.NoShrink(true),
		s.Background(theme.MetaStrip), LuxeAnimate,
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
	selectTextLG = s.Of(s.FontSize(15), s.Grow(1), s.TextAlign(s.Start))

	selectPopupSM = s.Of(
		s.Direction(s.Vertical), s.Padding(6), s.Gap(2), s.Radius(10), s.MaxHeight(300), s.Overflow(s.Scroll),
		s.Background(theme.Popover), PanelAnimate, s.Enter(s.Opacity(0), s.Y(6)), s.Exit(s.Opacity(0), s.Y(4)),
	)
	selectPopupMD = s.Of(
		s.Direction(s.Vertical), s.Padding(6), s.Gap(2), s.Radius(12), s.MaxHeight(320), s.Overflow(s.Scroll),
		s.Background(theme.Popover), PanelAnimate, s.Enter(s.Opacity(0), s.Y(6)), s.Exit(s.Opacity(0), s.Y(4)),
	)
	selectPopupLG = s.Of(
		s.Direction(s.Vertical), s.Padding(8), s.Gap(4), s.Radius(14), s.MaxHeight(340), s.Overflow(s.Scroll),
		s.Background(theme.Popover), PanelAnimate, s.Enter(s.Opacity(0), s.Y(6)), s.Exit(s.Opacity(0), s.Y(4)),
	)

	selectItemSM = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Start), s.Padding(8, 10), s.Radius(8), s.FontSize(13),
		LuxeAnimate, s.Hover(s.Background(s.Palette.SurfaceHover)))
	selectItemMD = selectItemSM
	selectItemLG = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Start), s.Padding(10, 12), s.Radius(9), s.FontSize(14),
		LuxeAnimate, s.Hover(s.Background(s.Palette.SurfaceHover)))
)

// Select wraps SelectBase with Plume's trigger, popup and option look.
// trigger gives the text shown on the trigger; options is read when the popup
// opens, so lists that load later show their current choices.
func Select[T comparable](selected *ui.Signal[T], label string, size SelectSize, trigger func() string, options func() []SelectOption[T]) *ui.SelectParts[T] {
	parts := ui.SelectBase(selected)
	tr, popup, item, iconSize := selectLook(size)
	parts.Trigger.Label(label).BaseStyle(tr).Children(func() {
		text := ui.Text(trigger)
		if size == SelectLarge {
			text.Style(selectTextLG)
		}
		ui.Icon(assets.Icon("chevron-down")).Style(s.Width(iconSize), s.Height(iconSize), s.TextColor(s.Palette.TextMuted))
	})
	parts.Popup(func(panel ui.Element) {
		// Style, not BaseStyle: BaseStyle would replace the MinWidth that
		// SelectBase set from the trigger, leaving the list narrower than it.
		panel.Style(popup)
		for _, opt := range options() {
			parts.Item(opt.Value).Label(opt.Label).BaseStyle(item).Children(func() {
				ui.Text(opt.Label)
			})
		}
	})
	return parts
}

func selectLook(size SelectSize) (trigger, popup, item s.Attr, iconSize float32) {
	switch size {
	case SelectSmall:
		return selectTriggerSM, selectPopupSM, selectItemSM, 16
	case SelectLarge:
		return selectTriggerLG, selectPopupLG, selectItemLG, 14
	default:
		return selectTriggerMD, selectPopupMD, selectItemMD, 16
	}
}
