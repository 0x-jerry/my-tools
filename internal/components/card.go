package components

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Card renders a raised content panel.
func Card(children func()) ui.Element {
	t := theme()
	return ui.Column().Style(style.Of(
		style.Background(style.Palette.Surface),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Radius(t.Radius),
		style.Padding(t.Space(4)),
		style.Gap(t.Space(2)),
		style.Width(style.Fill),
	)).Children(children)
}

// CardFill is a card that fills and grows in a row or column.
func CardFill(children func()) ui.Element {
	t := theme()
	return ui.Column().Style(style.Of(
		style.Width(0),
		style.MinWidth(0),
		style.Height(style.Fill),
		style.Grow(1),
		style.Background(style.Palette.Surface),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Radius(t.Radius),
		style.Padding(t.Space(4)),
		style.Gap(t.Space(2)),
	)).Children(children)
}
