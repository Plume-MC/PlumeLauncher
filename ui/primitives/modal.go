package primitives

import (
	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var modalBackdrop = s.Of(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center))

// Modal is a centered dialog over a blurred backdrop: the window behind
// the panel frosts instead of dimming flat, and the panel rises in with
// a fade (instant under reduced motion). Backdrop click and Escape
// close it, exactly like ui.Dialog.
//
//	panel style and content are the caller's; content adds to the panel.
func Modal(open *ui.Signal[bool], panelStyle s.Attr, content func()) {
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(modalBackdrop).Material(glass.Blur{Radius: 14})
		panel.Style(panelStyle, PanelAnimate, PanelEnter, PanelExit)
		content()
	})
}
