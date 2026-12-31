package inputvisual

import (
	"strings"
	"sync"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScrollDirection is the direction a wheel is scrolling.
type ScrollDirection int

const (
	ScrollUp ScrollDirection = iota
	ScrollDown
	ScrollLeft
	ScrollRight
)

// MouseIconState describes which parts of the mouse icon are highlighted.
type MouseIconState struct {
	Left      bool
	Right     bool
	Middle    bool
	Scrolling bool
	Scroll    ScrollDirection
}

// MouseIconProps configures one mouse icon.
type MouseIconProps struct {
	State MouseIconState
	Size  float32
	Label string
}

var mouseIconCache sync.Map

// MouseIcon renders a mouse outline with highlighted buttons or wheel.
func MouseIcon(p MouseIconProps) ui.Element {
	size := p.Size
	if size <= 0 {
		size = 84
	}
	width := size * 64 / 96
	el := ui.Image(mouseSVG(p.State)).Fit(ui.Contain).Style(style.Of(
		style.Width(width),
		style.Height(size),
		style.AlignSelf(style.Center),
		style.TextColor(style.Palette.Text),
	))
	if p.Label != "" {
		el = el.Label(p.Label)
	}
	return el
}

func mouseSVG(state MouseIconState) *ui.SVG {
	if cached, ok := mouseIconCache.Load(state); ok {
		return cached.(*ui.SVG)
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 96" fill="none">`)
	if state.Left {
		b.WriteString(`<path d="M32 4 C18 4 8 15 8 30 L8 43 C14 41 19 44 23 49 C25 52 27 51 27 45 L27 24 L32 24 Z" fill="#22c55e"/>`)
	}
	if state.Right {
		b.WriteString(`<path d="M32 4 C46 4 56 15 56 30 L56 43 C50 41 45 44 41 49 C39 52 37 51 37 45 L37 24 L32 24 Z" fill="#22c55e"/>`)
	}
	wheelFill := `fill="none"`
	if state.Middle || state.Scrolling {
		wheelFill = `fill="#22c55e"`
	}
	b.WriteString(`<path d="M32 4 C18 4 8 15 8 30 L8 62 C8 79 18 92 32 92 C46 92 56 79 56 62 L56 30 C56 15 46 4 32 4 Z" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"/>`)
	b.WriteString(`<path d="M8 43 C14 41 19 44 23 49 C25 52 27 51 27 45 M56 43 C50 41 45 44 41 49 C39 52 37 51 37 45 M32 5 L32 24" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"/>`)
	b.WriteString(`<rect x="27" y="24" width="10" height="22" rx="5" `)
	b.WriteString(wheelFill)
	b.WriteString(` stroke="currentColor" stroke-width="2.5"/>`)
	if state.Scrolling {
		b.WriteString(scrollChevrons(state.Scroll))
	}
	b.WriteString(`</svg>`)
	svg := ui.MustParseSVG([]byte(b.String()))
	mouseIconCache.Store(state, svg)
	return svg
}

func scrollChevrons(direction ScrollDirection) string {
	var d string
	switch direction {
	case ScrollDown:
		d = `M29.5 32.5 L32 35 L34.5 32.5 M29.5 37.5 L32 40 L34.5 37.5`
	case ScrollLeft:
		d = `M34 31 L31.5 33.5 L34 36 M34 37.5 L31.5 40 L34 42.5`
	case ScrollRight:
		d = `M30 31 L32.5 33.5 L30 36 M30 37.5 L32.5 40 L30 42.5`
	default:
		d = `M29.5 34.5 L32 32 L34.5 34.5 M29.5 39.5 L32 37 L34.5 39.5`
	}
	return `<path d="` + d + `" stroke="#ffffff" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"/>`
}
