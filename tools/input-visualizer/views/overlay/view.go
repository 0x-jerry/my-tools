package overlay

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/components/inputvisual"
	"my-tools/tools/input-visualizer/controller"
	"my-tools/tools/input-visualizer/locales"
)

// OverlayView renders the mouse row above the key row in one fixed transparent region.
func OverlayView(state *overlayState) {
	ui.Current().Root().Style(style.Background(style.Transparent))
	ui.DynamicOn(components.SelectedLanguage, func(string) {
		ui.DynamicOn(state.version.Get, func(int) {
			view := state.Snapshot()
			if view.Empty() {
				return
			}
			m := locales.In(components.CurrentLocale())
			horizontal, vertical := overlayAlign(view.Position)
			inputvisual.Surface(style.Center, vertical, func() {
				components.Column(components.Layout{FillWidth: true, GapPX: rowGap}, func() {
					inputvisual.Slot(horizontal, mouseIconHeight, func() {
						if view.Mouse != nil {
							mouse := *view.Mouse
							inputvisual.MouseIcon(inputvisual.MouseIconProps{
								State: mouse,
								Size:  mouseIconHeight,
								Label: mouseLabel(m, mouse),
							})
						}
					})
					inputvisual.Slot(horizontal, keyHeight, func() {
						if len(view.Keys) == 0 {
							return
						}
						components.Row(components.Layout{GapPX: keyGap}, func() {
							for _, item := range view.Keys {
								inputvisual.KeycapSized(labelText(m, item.Label), item.Width, item.Pressed)
							}
						})
					})
				})
			})
		})
	})
}

func overlayAlign(position string) (horizontal, vertical style.Alignment) {
	switch position {
	case controller.PositionTop:
		return style.Center, style.Start
	case controller.PositionTopRight:
		return style.End, style.Start
	case controller.PositionRight:
		return style.End, style.Center
	case controller.PositionBottomRight:
		return style.End, style.End
	case controller.PositionBottomLeft:
		return style.Start, style.End
	case controller.PositionLeft:
		return style.Start, style.Center
	case controller.PositionTopLeft:
		return style.Start, style.Start
	default:
		return style.Center, style.End
	}
}

func scrollDirection(axis presentationAxis, direction int) inputvisual.ScrollDirection {
	if axis == 1 {
		if direction > 0 {
			return inputvisual.ScrollRight
		}
		return inputvisual.ScrollLeft
	}
	if direction > 0 {
		return inputvisual.ScrollUp
	}
	return inputvisual.ScrollDown
}
