// Package inputvisual provides the reusable visuals for the input visualizer.
package inputvisual

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/theme"
)

// Surface fills a transparent overlay window and lets content sit inside it.
func Surface(children func()) ui.Element {
	return ui.Box().Style(style.Of(
		style.Width(style.Fill),
		style.Height(style.Fill),
		style.Background(style.Transparent),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.Padding(8),
	)).Children(children)
}

// KeyboardPanel is the translucent backing behind keycaps.
func KeyboardPanel(children func()) ui.Element {
	t := theme.T()
	return ui.Column().Style(style.Of(
		style.Background(style.Palette.Surface.Alpha(0.94)),
		style.TextColor(style.Palette.Text),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Radius(t.Radius+6),
		style.Padding(10, 12, 10, 12),
		style.Gap(6),
		theme.PopupShadow(),
	)).Children(children)
}
