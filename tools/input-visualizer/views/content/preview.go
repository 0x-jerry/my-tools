package content

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/components/inputvisual"
	"my-tools/tools/input-visualizer/locales"
)

func previewCard(m locales.Messages, highlight *ui.Signal[string]) {
	components.Card(func() {
		components.Text(m.IvContentPreviewHeading(), components.TextHeading)
		components.Text(m.IvContentPreviewDescription(), components.TextMuted)
		components.Column(components.Layout{GapPX: 10, AlignTop: true}, func() {
			components.Text(m.IvContentPreviewCompleted(), components.TextCaption)
			components.Column(components.Layout{GapPX: 6, AlignTop: true}, func() {
				components.Row(components.Layout{GapPX: 6, Wrap: true}, func() {
					inputvisual.Keycap("Ctrl", true, highlight.Get)
					inputvisual.Keycap("Shift", true, highlight.Get)
					inputvisual.Keycap("A", true, highlight.Get)
				})
				components.Row(components.Layout{GapPX: 6, Wrap: true}, func() {
					inputvisual.Keycap("E", false, highlight.Get)
					inputvisual.Keycap("N", false, highlight.Get)
					inputvisual.Keycap("T", false, highlight.Get)
				})
				components.Row(components.Layout{GapPX: 8, Wrap: true}, func() {
					inputvisual.MouseIcon(inputvisual.MouseIconProps{
						Size: 72, Label: m.IvMouseIdle(), Highlight: highlight.Get,
					})
					inputvisual.MouseIcon(inputvisual.MouseIconProps{
						State: inputvisual.MouseIconState{Scrolling: true, Scroll: inputvisual.ScrollUp},
						Size:  72, Label: m.IvScrollUp(), Highlight: highlight.Get,
					})
					inputvisual.MouseIcon(inputvisual.MouseIconProps{
						State: inputvisual.MouseIconState{Middle: true},
						Size:  72, Label: m.IvMouseMiddle(), Highlight: highlight.Get,
					})
					inputvisual.MouseIcon(inputvisual.MouseIconProps{
						State: inputvisual.MouseIconState{Left: true},
						Size:  72, Label: m.IvMouseLeft(), Highlight: highlight.Get,
					})
				})
			})
		})
	})
}
