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
	State    func() MouseIconState
	Revision func() uint64
	Label    func(MouseIconState) string
	Size     float32
}

type mouseIconWatch struct {
	state    MouseIconState
	revision uint64
}

const mouseShellPath = `M32 4 C19.5 4 7 14.5 7 29 V61 C7 78.5 18 92 32 92 C46 92 57 78.5 57 61 V29 C57 14.5 44.5 4 32 4 Z`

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

// MouseIconLive renders a mouse icon that animates state changes and follows a reactive state.
func MouseIconLive(p MouseIconLiveProps) ui.Element {
	size := p.Size
	if size <= 0 {
		size = 84
	}
	if p.State == nil {
		p.State = func() MouseIconState { return MouseIconState{} }
	}
	width := size * 64 / 96
	pulse := ui.NewAnimated(1, ui.Animation{})
	first := true
	ui.Watch(func() mouseIconWatch {
		var revision uint64
		if p.Revision != nil {
			revision = p.Revision()
		}
		return mouseIconWatch{state: p.State(), revision: revision}
	}, func(_, _ mouseIconWatch) {
		if first {
			first = false
			return
		}
		pulse.Play(mousePulseFrames())
	})
	attrs := []style.Attr{
		style.Width(width),
		style.Height(size),
		style.Position(style.Relative),
		style.TextColor(style.Palette.Text),
		ui.Animate(visualTransition()),
		appearEnter(),
		appearExit(),
		ui.LivePose(ui.AnimatedPose{Scale: pulse}),
	}
	return ui.Box().Style(style.Of(attrs...)).Children(func() {
		ui.DynamicOn(p.State, func(state MouseIconState) {
			el := ui.Image(mouseSVG(state)).Fit(ui.Contain).Style(style.Of(
				style.Width(width),
				style.Height(size),
				style.TextColor(style.Palette.Text),
			))
			if p.Label != nil {
				el = el.Label(p.Label(state))
			}
			_ = el
		})
	})
}

const mouseStyle = `<style>` +
	`.body{fill:url(#bodyL)}.wheel{fill:url(#wheelL)}.recess{fill:#BFC9D8}.rib{stroke:#8B97A9}` +
	`@media (prefers-color-scheme: dark){` +
	`.body{fill:url(#bodyD)}.wheel{fill:url(#wheelD)}.recess{fill:#262B34}.rib{stroke:#222831}` +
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
	active := state.Middle || state.Scrolling
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 96" fill="none">`)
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
	if state.Left {
		b.WriteString(`<path d="M32 4 C19.5 4 7 14.5 7 29 V44 C15 43 23 45 32 45.5 Z" fill="url(#press)"/>`)
	}
	if state.Right {
		b.WriteString(`<path d="M32 4 C44.5 4 57 14.5 57 29 V44 C49 43 41 45 32 45.5 Z" fill="url(#press)"/>`)
	}
	b.WriteString(`</g>`)
	b.WriteString(`<path d="`)
	b.WriteString(mouseShellPath)
	b.WriteString(`" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"/>`)
	b.WriteString(`<path d="M32 6 V17 M7 44 C15 43 23 45 32 45.5 C41 45 49 43 57 44" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"/>`)
	b.WriteString(`<rect x="26" y="17" width="12" height="27" rx="6" class="recess"/>`)
	if active {
		b.WriteString(`<rect x="27" y="18" width="10" height="24" rx="5" fill="url(#press)" stroke="currentColor" stroke-width="2.2"/>`)
	} else {
		b.WriteString(`<rect x="27" y="18" width="10" height="24" rx="5" class="wheel" stroke="currentColor" stroke-width="2.2"/>`)
	}
	if state.Scrolling {
		b.WriteString(scrollChevrons(state.Scroll))
	} else if !active {
		b.WriteString(`<path d="M30 24 H34 M30 30 H34 M30 36 H34" class="rib" stroke-width="1.3" stroke-linecap="round"/>`)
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
		d = `M29.5 31 L32 33.5 L34.5 31 M29.5 37 L32 39.5 L34.5 37`
	case ScrollLeft:
		d = `M31.2 27.5 L28.8 30 L31.2 32.5 M34.7 27.5 L32.3 30 L34.7 32.5`
	case ScrollRight:
		d = `M32.8 27.5 L35.2 30 L32.8 32.5 M29.3 27.5 L31.7 30 L29.3 32.5`
	default:
		d = `M29.5 32 L32 29.5 L34.5 32 M29.5 38 L32 35.5 L34.5 38`
	}
	return `<path d="` + d + `" stroke="#ffffff" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"/>`
}
