package alert

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"my-tools/internal/components/icons"
	"my-tools/internal/components/theme"
)

// AlertKind chooses the tone of an alert.
type AlertKind int

const (
	AlertInfo AlertKind = iota
	AlertError
)

// Alert renders an inline informational or error message.
func Alert[V ui.StringValue](message V, kind ...AlertKind) ui.Element {
	k := AlertInfo
	if len(kind) > 0 {
		k = kind[0]
	}
	tone := style.Palette.Accent
	textColor := style.Palette.Text
	glyph := icons.Info
	if k == AlertError {
		tone = style.Palette.Danger
		textColor = style.Palette.Danger
	}
	return ui.Row().Style(style.Of(
		style.Width(style.Fill),
		style.Background(tone.Alpha(0.08)),
		style.BorderWidth(1),
		style.BorderColor(tone.Alpha(0.22)),
		style.Radius(6),
		style.PaddingX(10),
		style.PaddingY(8),
		style.Gap(8),
		style.Align(style.Center),
	)).Children(func() {
		ui.Icon(glyph).Style(style.Of(
			style.Width(15),
			style.Height(15),
			style.TextColor(tone),
		))
		ui.Text(message).Style(style.Of(
			style.FontSize(theme.TextSize(12)),
			style.LineHeight(1.45),
			style.TextColor(textColor),
		))
	})
}
