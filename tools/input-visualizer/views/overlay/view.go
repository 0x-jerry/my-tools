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
		m := locales.In(components.CurrentLocale())
		ui.DynamicOn(state.position.Get, func(position string) {
			horizontal, vertical := overlayAlign(position)
			inputvisual.Surface(style.Center, vertical, func() {
				components.Column(components.Layout{FillWidth: true, GapPX: rowGap}, func() {
					inputvisual.Slot(horizontal, mouseIconHeight, func() {
						ui.Show(func() bool { return state.mouse.Get().Active }, func() {
							inputvisual.MouseIconLive(inputvisual.MouseIconLiveProps{
								State:     func() inputvisual.MouseIconState { return state.mouse.Get().State },
								Label:     func(mouse inputvisual.MouseIconState) string { return mouseLabel(m, mouse) },
								Size:      mouseIconHeight,
								Highlight: state.highlight.Get,
							})
						})
					})
					inputvisual.Slot(horizontal, keyHeight, func() {
						components.Row(components.Layout{GapPX: keyGap}, func() {
							ui.ForStore(state.keys, func(item keyItem) int { return item.ID }, func(store *ui.Store[keyItem]) {
								item := store.Peek()
								pressed := store.Select(func(item *keyItem) bool { return item.Pressed })
								count := store.Select(func(item *keyItem) int { return item.Count })
								inputvisual.KeycapCountBound(labelText(m, item.Label), item.Width, func() int { return count.Get() }, func() bool {
									return pressed.Get()
								}, state.highlight.Get)
							})
						}).Style(style.Width(style.Fill), style.Height(keyHeight), style.Justify(horizontal))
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
