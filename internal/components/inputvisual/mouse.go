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

// MouseIconLiveProps configures a mouse icon following a reactive state.
type MouseIconLiveProps struct {
	State func() MouseIconState
	Label func(MouseIconState) string
	Size  float32
}

const mouseShellPath = `M32 4 C19.5 4 7 14.5 7 29 V61 C7 78.5 18 92 32 92 C46 92 57 78.5 57 61 V29 C57 14.5 44.5 4 32 4 Z`

type mouseButtons struct {
	Left   bool
	Right  bool
	Middle bool
}

var mouseIconCache sync.Map

var mouseBodyCache sync.Map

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
		style.TextColor(style.Palette.Text),
		ui.Animate(visualTransition()),
		appearEnter(),
		appearExit(),
	))
	if p.Label != "" {
		el = el.Label(p.Label)
	}
	return el
}

// MouseIconLive keeps a mouse icon visible and follows press and scroll state live.
func MouseIconLive(p MouseIconLiveProps) ui.Element {
	size := p.Size
	if size <= 0 {
		size = 84
	}
	if p.State == nil {
		p.State = func() MouseIconState { return MouseIconState{} }
	}
	width := size * 64 / 96
	offset := ui.NewAnimated(0, ui.Animation{})
	var scrolling bool
	var direction ScrollDirection
	loop := ui.OnFrame(func(f ui.Frame) bool {
		if !scrolling {
			return false
		}
		offset.Jump(scrollRibOffset(offset.Peek(), direction, f.Delta, size))
		return true
	})
	ui.Watch(func() mouseScrollWatch {
		state := p.State()
		return mouseScrollWatch{Scrolling: state.Scrolling, Direction: state.Scroll}
	}, func(cur, _ mouseScrollWatch) {
		scrolling, direction = cur.Scrolling, cur.Direction
		if scrolling {
			loop.Start()
		} else {
			loop.Stop()
		}
	})
	attrs := []style.Attr{
		style.Width(width),
		style.Height(size),
		style.Position(style.Relative),
		style.TextColor(style.Palette.Text),
		ui.Animate(visualTransition()),
		appearEnter(),
		appearExit(),
	}
	return ui.Box().Style(style.Of(attrs...)).Children(func() {
		ui.DynamicOn(func() mouseButtons {
			state := p.State()
			return mouseButtons{Left: state.Left, Right: state.Right, Middle: state.Middle}
		}, func(buttons mouseButtons) {
			el := ui.Image(mouseBodySVG(buttons)).Fit(ui.Contain).Style(style.Of(
				style.Width(width),
				style.Height(size),
				style.TextColor(style.Palette.Text),
			))
			if p.Label != nil {
				el = el.Label(func() string { return p.Label(p.State()) })
			}
			_ = el
		})
		mouseRibLayer(size, func() ribMode {
			return ribModeFor(p.State())
		}, offset)
	})
}

const mouseStyle = `<style>` +
	`.body{fill:url(#bodyL)}.wheel{fill:url(#wheelL)}.recess{fill:#BFC9D8}` +
	`.rib{fill:#8B97A9}.ribHot{fill:#15803D}.ribPress{fill:#FFFFFF}` +
	`@media (prefers-color-scheme: dark){` +
	`.body{fill:url(#bodyD)}.wheel{fill:url(#wheelD)}.recess{fill:#262B34}` +
	`.rib{fill:#222831}.ribHot{fill:#4ADE80}.ribPress{fill:#FFFFFF}` +
	`}</style>`

const mouseDefs = `<linearGradient id="bodyL" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#EEF2F7"/><stop offset="1" stop-color="#CBD3E0"/></linearGradient>` +
	`<linearGradient id="bodyD" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#3A404B"/><stop offset="1" stop-color="#2A2F38"/></linearGradient>` +
	`<linearGradient id="wheelL" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#CDD5E1"/><stop offset="1" stop-color="#A9B4C6"/></linearGradient>` +
	`<linearGradient id="wheelD" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#4B5565"/><stop offset="1" stop-color="#333A46"/></linearGradient>` +
	`<linearGradient id="press" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#6EE7B7"/><stop offset="0.5" stop-color="#22C55E"/><stop offset="1" stop-color="#15803D"/></linearGradient>`

func mouseSVG(state MouseIconState) *ui.SVG {
	if cached, ok := mouseIconCache.Load(state); ok {
		return cached.(*ui.SVG)
	}
	buttons := mouseButtons{Left: state.Left, Right: state.Right, Middle: state.Middle}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 96" fill="none">`)
	writeMouseBody(&b, buttons)
	writeMouseRibs(&b, ribModeFor(state))
	b.WriteString(`</svg>`)
	svg := ui.MustParseSVG([]byte(b.String()))
	mouseIconCache.Store(state, svg)
	return svg
}

func mouseBodySVG(buttons mouseButtons) *ui.SVG {
	if cached, ok := mouseBodyCache.Load(buttons); ok {
		return cached.(*ui.SVG)
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 96" fill="none">`)
	writeMouseBody(&b, buttons)
	b.WriteString(`</svg>`)
	svg := ui.MustParseSVG([]byte(b.String()))
	mouseBodyCache.Store(buttons, svg)
	return svg
}

func writeMouseBody(b *strings.Builder, buttons mouseButtons) {
	b.WriteString(mouseStyle)
	b.WriteString(`<defs>`)
	b.WriteString(mouseDefs)
	b.WriteString(`<clipPath id="shell"><path d="`)
	b.WriteString(mouseShellPath)
	b.WriteString(`"/></clipPath></defs>`)
	b.WriteString(`<g clip-path="url(#shell)">`)
	b.WriteString(`<path d="`)
	b.WriteString(mouseShellPath)
	b.WriteString(`" class="body"/>`)
	if buttons.Left {
		b.WriteString(`<path d="M32 4 C19.5 4 7 14.5 7 29 V44 C15 43 23 45 32 45.5 Z" fill="url(#press)"/>`)
	}
	if buttons.Right {
		b.WriteString(`<path d="M32 4 C44.5 4 57 14.5 57 29 V44 C49 43 41 45 32 45.5 Z" fill="url(#press)"/>`)
	}
	b.WriteString(`</g>`)
	b.WriteString(`<path d="`)
	b.WriteString(mouseShellPath)
	b.WriteString(`" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"/>`)
	b.WriteString(`<path d="M32 6 V17 M7 44 C15 43 23 45 32 45.5 C41 45 49 43 57 44" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"/>`)
	b.WriteString(`<rect x="26" y="17" width="12" height="27" rx="6" class="recess"/>`)
	if buttons.Middle {
		b.WriteString(`<rect x="27" y="18" width="10" height="24" rx="5" fill="url(#press)" stroke="currentColor" stroke-width="2.2"/>`)
	} else {
		b.WriteString(`<rect x="27" y="18" width="10" height="24" rx="5" class="wheel" stroke="currentColor" stroke-width="2.2"/>`)
	}
}
