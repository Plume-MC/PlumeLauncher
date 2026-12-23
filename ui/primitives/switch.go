package primitives

import (
	"plumelauncher/ui/theme"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	switchBase = s.Of(
		s.Width(46), s.Height(28), s.Padding(3), s.Radius(999),
		s.Direction(s.Horizontal), s.Align(s.Center), LuxeAnimate,
	)
	switchOn   = s.Of(s.Background(s.Palette.Accent), s.Justify(s.End))
	switchOff  = s.Of(s.Background(theme.Strip), s.Justify(s.Start))
	switchKnob = s.Of(
		s.Width(18), s.Height(18), s.Radius(999), s.Background(theme.SwitchKnob),
		s.Shadow(s.BoxShadow{Y: 1, Blur: 4, Color: s.RGBA(0, 0, 0, 0.30)}),
	)
)

// Switch is a Plume switch: kit behavior (role, keys, checked state) with a
// drawn track and knob.
func Switch(on *ui.Signal[bool], label string) ui.Element {
	el := ui.SwitchBase(on).Label(label).BaseStyle(switchBase).Style(s.Dynamic(func() s.Attr {
		if on.Get() {
			return switchOn
		}
		return switchOff
	}))
	el.Children(func() {
		ui.Box().Style(switchKnob)
	})
	return el
}
