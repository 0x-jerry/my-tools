package components

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AlertKind chooses the tone of an alert.
type AlertKind int

const (
	AlertInfo AlertKind = iota
	AlertError
)

// Alert renders an inline informational or error message.
func Alert[V ui.StringValue](message V, kind ...AlertKind) ui.Element {
	t := theme()
	k := AlertInfo
	if len(kind) > 0 {
		k = kind[0]
	}
	border := style.Palette.Border
	if k == AlertError {
		border = style.Palette.Danger
	}
	return ui.Column().Style(style.Of(
		style.Width(style.Fill),
		style.Background(style.Palette.Surface),
		style.BorderWidth(1),
		style.BorderColor(border),
		style.Radius(t.Radius),
		style.PaddingX(t.Space(3)),
		style.PaddingY(t.Space(2)),
	)).Children(func() {
		if k == AlertError {
			Text(message, TextError)
		} else {
			Text(message, TextBody)
		}
	})
}
