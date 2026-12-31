package inputvisual

import (
	"strings"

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
	State     MouseIconState
	Size      float32
	Label     string
	Highlight func() string
}

// MouseIconLiveProps configures a mouse icon following a reactive state.
type MouseIconLiveProps struct {
	State     func() MouseIconState
	Label     func(MouseIconState) string
	Size      float32
	Highlight func() string
}

const mouseShellPath = `M32 4 C19.5 4 7 14.5 7 29 V61 C7 78.5 18 92 32 92 C46 92 57 78.5 57 61 V29 C57 14.5 44.5 4 32 4 Z`

type mouseButtons struct {
	Left   bool
	Right  bool
	Middle bool
}

type mouseBodyRender struct {
	buttons   mouseButtons
	highlight string
}

type mouseKey struct {
	state     MouseIconState
	highlight string
}

type mouseBodyKey struct {
	buttons   mouseButtons
	highlight string
}

var mouseIconCache svgCache[mouseKey]

var mouseBodyCache svgCache[mouseBodyKey]

// MouseIcon renders a mouse outline with highlighted buttons or wheel.
func MouseIcon(p MouseIconProps) ui.Element {
	size := p.Size
	if size <= 0 {
		size = 84
	}
	width := size * 64 / 96
	el := ui.Image(func() ui.ImageSource { return mouseSVG(p.State, highlightColor(p.Highlight)) }).Fit(ui.Contain).Style(style.Of(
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
		ui.DynamicOn(func() mouseBodyRender {
			state := p.State()
			return mouseBodyRender{
				buttons:   mouseButtons{Left: state.Left, Right: state.Right, Middle: state.Middle},
				highlight: highlightColor(p.Highlight),
			}
		}, func(render mouseBodyRender) {
			el := ui.Image(mouseBodySVG(render.buttons, render.highlight)).Fit(ui.Contain).Style(style.Of(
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
		}, offset, p.Highlight)
	})
}

const mouseStyleHead = `<style>` +
	`.body{fill:url(#bodyL)}.wheel{fill:url(#wheelL)}.recess{fill:#BFC9D8}` +
	`.rib{fill:#8B97A9}.ribPress{fill:#FFFFFF}`

const mouseBaseDefs = `<linearGradient id="bodyL" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#EEF2F7"/><stop offset="1" stop-color="#CBD3E0"/></linearGradient>` +
	`<linearGradient id="bodyD" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#3A404B"/><stop offset="1" stop-color="#2A2F38"/></linearGradient>` +
	`<linearGradient id="wheelL" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#CDD5E1"/><stop offset="1" stop-color="#A9B4C6"/></linearGradient>` +
	`<linearGradient id="wheelD" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#4B5565"/><stop offset="1" stop-color="#333A46"/></linearGradient>`

func mouseStyle(p highlightPalette) string {
	return mouseStyleHead +
		`.ribHot{fill:` + p.ribLight + `}.press{fill:url(#pressL)}` +
		`@media (prefers-color-scheme: dark){` +
		`.body{fill:url(#bodyD)}.wheel{fill:url(#wheelD)}.recess{fill:#262B34}` +
		`.rib{fill:#222831}.ribPress{fill:#FFFFFF}.ribHot{fill:` + p.ribDark + `}.press{fill:url(#pressD)}` +
		`}</style>`
}

func mouseSVG(state MouseIconState, highlight string) *ui.SVG {
	if !state.Left && !state.Right && !state.Middle && !state.Scrolling {
		highlight = ""
	}
	key := mouseKey{state: state, highlight: highlight}
	return mouseIconCache.get(key, func() *ui.SVG {
		buttons := mouseButtons{Left: state.Left, Right: state.Right, Middle: state.Middle}
		var b strings.Builder
		b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 96" fill="none">`)
		writeMouseBody(&b, buttons, newHighlightPalette(highlight))
		writeMouseRibs(&b, ribModeFor(state))
		b.WriteString(`</svg>`)
		return ui.MustParseSVG([]byte(b.String()))
	})
}

func mouseBodySVG(buttons mouseButtons, highlight string) *ui.SVG {
	if !buttons.Left && !buttons.Right && !buttons.Middle {
		highlight = ""
	}
	key := mouseBodyKey{buttons: buttons, highlight: highlight}
	return mouseBodyCache.get(key, func() *ui.SVG {
		var b strings.Builder
		b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 96" fill="none">`)
		writeMouseBody(&b, buttons, newHighlightPalette(highlight))
		b.WriteString(`</svg>`)
		return ui.MustParseSVG([]byte(b.String()))
	})
}

func writeMouseBody(b *strings.Builder, buttons mouseButtons, p highlightPalette) {
	b.WriteString(mouseStyle(p))
	b.WriteString(`<defs>`)
	b.WriteString(mouseBaseDefs)
	b.WriteString(p.pressGradients())
	b.WriteString(`<clipPath id="shell"><path d="`)
	b.WriteString(mouseShellPath)
	b.WriteString(`"/></clipPath></defs>`)
	b.WriteString(`<g clip-path="url(#shell)">`)
	b.WriteString(`<path d="`)
	b.WriteString(mouseShellPath)
	b.WriteString(`" class="body"/>`)
	if buttons.Left {
		b.WriteString(`<path d="M32 4 C19.5 4 7 14.5 7 29 V44 C15 43 23 45 32 45.5 Z" class="press"/>`)
	}
	if buttons.Right {
		b.WriteString(`<path d="M32 4 C44.5 4 57 14.5 57 29 V44 C49 43 41 45 32 45.5 Z" class="press"/>`)
	}
	b.WriteString(`</g>`)
	b.WriteString(`<path d="`)
	b.WriteString(mouseShellPath)
	b.WriteString(`" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"/>`)
	b.WriteString(`<path d="M32 6 V17 M7 44 C15 43 23 45 32 45.5 C41 45 49 43 57 44" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"/>`)
	b.WriteString(`<rect x="26" y="17" width="12" height="27" rx="6" class="recess"/>`)
	if buttons.Middle {
		b.WriteString(`<rect x="27" y="18" width="10" height="24" rx="5" class="press" stroke="currentColor" stroke-width="2.2"/>`)
	} else {
		b.WriteString(`<rect x="27" y="18" width="10" height="24" rx="5" class="wheel" stroke="currentColor" stroke-width="2.2"/>`)
	}
}
