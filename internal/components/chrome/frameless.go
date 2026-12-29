package chrome

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"my-tools/internal/components/theme"
)

func FramelessTitleBar(children func()) ui.Element {
	return ui.Row().DragWindow().Style(style.Of(
		style.Width(style.Fill),
		style.Height(theme.TitleBarHeight),
		style.Background(style.Palette.Background),
		style.Align(style.Center),
		style.Gap(7),
		style.PaddingX(12),
	)).Children(children)
}
