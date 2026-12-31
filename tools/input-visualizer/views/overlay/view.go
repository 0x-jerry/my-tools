package overlay

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/components/inputvisual"
	"my-tools/tools/input-visualizer/locales"
)

// OverlayView renders keyboard and mouse visuals inside one panel.
func OverlayView(state *overlayState) {
	ui.DynamicOn(components.SelectedLanguage, func(string) {
		ui.DynamicOn(state.version.Get, func(int) {
			view := state.Snapshot()
			if view.Width == 0 {
				return
			}
			m := locales.In(components.CurrentLocale())
			inputvisual.Surface(func() {
				inputvisual.KeyboardPanel(func() {
					for _, group := range view.Groups {
						components.Column(components.Layout{GapPX: keyGap, AlignTop: true}, func() {
							for _, row := range group.Rows {
								components.Row(components.Layout{GapPX: keyGap}, func() {
									for _, item := range row.Keys {
										inputvisual.KeycapSized(labelText(m, item.Label), item.Width, item.Pressed)
									}
								})
							}
						})
					}
					if view.Mouse != nil {
						mouse := *view.Mouse
						inputvisual.MouseIcon(inputvisual.MouseIconProps{
							State: mouse,
							Size:  mouseIconHeight,
							Label: mouseLabel(m, mouse),
						})
					}
				})
			})
		})
	})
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
