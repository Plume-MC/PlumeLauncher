package primitives

import (
	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	modalBackdrop = s.Of(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center))
	backdropBlur  = true
)

// SetBackdropBlur turns the blurred dialog backdrop on or off. It is off on
// the CPU renderer, where an offscreen blur pass is too expensive; dialogs
// then dim with a flat scrim instead.
func SetBackdropBlur(on bool) { backdropBlur = on }

// Backdrop adds the frosted blur material to a dialog backdrop, or a flat
// dimming scrim when backdrop blur is off.
func Backdrop(el ui.Element, radius float32) ui.Element {
	if backdropBlur {
		return el.Material(glass.Blur{Radius: radius})
	}
	return el.Style(s.Background(s.RGBA(23, 16, 22, 0.55)))
}

// Modal is a centered dialog over a blurred backdrop: the window behind
// the panel frosts instead of dimming flat, and the panel rises in with
// a fade (instant under reduced motion). Backdrop click and Escape
// close it, exactly like ui.Dialog.
//
//	panel style and content are the caller's; content adds to the panel.
func Modal(open *ui.Signal[bool], panelStyle s.Attr, content func()) {
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		Backdrop(backdrop.Style(modalBackdrop), 14)
		panel.Style(panelStyle, PanelAnimate, PanelEnter, PanelExit)
		content()
	})
}
