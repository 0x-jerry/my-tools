package chrome

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/theme"
)

// WindowSurface fills a frameless window with the title bar background.
func WindowSurface(children func()) ui.Element {
	t := theme.T()
	return ui.Column().Style(style.Of(
		style.Width(style.Fill),
		style.Height(style.Fill),
		style.Background(style.Palette.Background),
		style.TextColor(style.Palette.Text),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Radius(t.Radius+2),
		style.Overflow(style.Clip),
	)).Children(children)
}
