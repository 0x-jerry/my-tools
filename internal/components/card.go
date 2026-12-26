package components

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func cardShadow() style.Attr {
	return style.Shadow(
		style.BoxShadow{Y: 1, Blur: 2, Color: style.RGBA(15, 23, 42, 0.04)},
		style.BoxShadow{Y: 8, Blur: 24, Color: style.RGBA(15, 23, 42, 0.05)},
	)
}

// Card renders a raised content panel.
func Card(children func()) ui.Element {
	t := theme()
	return ui.Column().Style(style.Of(
		style.Background(style.Palette.Surface),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Radius(t.Radius+4),
		style.Padding(t.Space(5)),
		style.Gap(t.Space(3)),
		style.Width(style.Fill),
		cardShadow(),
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
		style.Radius(t.Radius+4),
		style.Padding(t.Space(5)),
		style.Gap(t.Space(3)),
		cardShadow(),
	)).Children(children)
}

// Panel renders an inset surface for previews and secondary content.
func Panel(children func()) ui.Element {
	t := theme()
	return ui.Column().Style(style.Of(
		style.Width(style.Fill),
		style.Background(style.Palette.Background),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Radius(t.Radius+2),
		style.Padding(t.Space(4)),
		style.Gap(t.Space(2)),
	)).Children(children)
}
