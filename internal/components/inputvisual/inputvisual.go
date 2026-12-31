// Package inputvisual provides the reusable visuals for the input visualizer.
package inputvisual

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Surface fills a transparent overlay window and aligns content inside it.
func Surface(horizontal, vertical style.Alignment, children func()) ui.Element {
	return ui.Box().Style(style.Of(
		style.Width(style.Fill),
		style.Height(style.Fill),
		style.Background(style.Transparent),
		style.Align(horizontal),
		style.Justify(vertical),
	)).Children(children)
}

// Slot reserves a full-width, fixed-height line inside the overlay region.
func Slot(horizontal style.Alignment, height float32, children func()) ui.Element {
	return ui.Box().Style(style.Of(
		style.Width(style.Fill),
		style.Height(height),
		style.Align(horizontal),
		style.Justify(style.Center),
	)).Children(children)
}
