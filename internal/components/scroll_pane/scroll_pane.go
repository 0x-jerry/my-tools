package scroll_pane

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/layout"
)

type Props struct {
	Layout   layout.Layout
	Scroll   *ui.ScrollState
	OnScroll func(ui.ScrollEvent) bool
	Overlay  func()
	Children func()
}

func Pane(p Props) ui.Element {
	box := ui.Column().Style(style.Of(
		style.Position(style.Relative),
		style.Width(style.Fill),
		style.Height(0),
		style.Grow(1),
		style.MinHeight(0),
		style.MinWidth(0),
		style.Align(style.Stretch),
	))
	box.Children(func() {
		scroll := layout.Scroll(p.Layout, p.Children)
		if p.Scroll != nil {
			scroll = scroll.TrackScroll(p.Scroll)
		}
		if p.OnScroll != nil {
			scroll = scroll.OnScroll(p.OnScroll)
		}
		if p.Overlay != nil {
			ui.Box().Style(style.Of(
				style.Position(style.Absolute),
				style.Right(14),
				style.Bottom(14),
			)).Children(p.Overlay)
		}
	})
	return box
}
