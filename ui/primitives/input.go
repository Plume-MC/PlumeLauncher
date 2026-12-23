package primitives

import (
	"plumelauncher/ui/theme"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var inputBase = s.Of(
	s.Width(s.Fill), s.Height(48), s.Padding(10, 14), s.Radius(12), s.FontSize(15),
	s.Background(theme.MetaStrip),
)

// Input wraps TextInputBase with Plume's field look.
func Input(value *ui.Signal[string]) *ui.TextInputElement {
	el := ui.TextInputBase(value)
	el.Element.BaseStyle(inputBase)
	return el
}

// PasswordInput is Input masked by default.
func PasswordInput(value *ui.Signal[string]) *ui.TextInputElement {
	return Input(value).Password(true)
}
