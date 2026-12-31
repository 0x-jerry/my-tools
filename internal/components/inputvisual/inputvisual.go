// Package inputvisual provides the reusable visuals for the input visualizer.
package inputvisual

import (
	"sync"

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
const svgCacheLimit = 256

type svgCache[K comparable] struct {
	mu    sync.Mutex
	items map[K]*ui.SVG
}

func (c *svgCache[K]) get(key K, build func() *ui.SVG) *ui.SVG {
	c.mu.Lock()
	defer c.mu.Unlock()
	if cached, ok := c.items[key]; ok {
		return cached
	}
	if len(c.items) >= svgCacheLimit {
		c.items = nil
	}
	if c.items == nil {
		c.items = map[K]*ui.SVG{}
	}
	svg := build()
	c.items[key] = svg
	return svg
}

func Slot(horizontal style.Alignment, height float32, children func()) ui.Element {
	return ui.Box().Style(style.Of(
		style.Width(style.Fill),
		style.Height(height),
		style.Align(horizontal),
		style.Justify(style.Center),
	)).Children(children)
}
