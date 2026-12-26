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
	tone := style.Palette.Accent
	textColor := style.Palette.Text
	glyph := "i"
	if k == AlertError {
		tone = style.Palette.Danger
		textColor = style.Palette.Danger
		glyph = "!"
	}
	return ui.Row().Style(style.Of(
		style.Width(style.Fill),
		style.Background(tone.Alpha(0.08)),
		style.BorderWidth(1),
		style.BorderColor(tone.Alpha(0.24)),
		style.Radius(t.Radius+2),
		style.PaddingX(t.Space(3)),
		style.PaddingY(t.Space(2)),
		style.Gap(t.Space(2)),
		style.Align(style.Center),
	)).Children(func() {
		ui.Box().Style(style.Of(
			style.Width(t.Space(5)),
			style.Height(t.Space(5)),
			style.Background(tone.Alpha(0.16)),
			style.Radius(t.Space(3)),
			style.Align(style.Center),
			style.Justify(style.Center),
		)).Children(func() {
			ui.Text(glyph).Style(style.Of(
				style.FontSize(t.Rem(0.8)),
				style.FontWeight(style.Bold),
				style.TextColor(tone),
			))
		})
		ui.Text(message).Style(style.Of(
			style.FontSize(t.Rem(0.9)),
			style.LineHeight(1.45),
			style.TextColor(textColor),
		))
	})
}
