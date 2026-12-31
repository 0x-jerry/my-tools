package inputvisual

import (
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type ribMode int

const (
	ribNormal ribMode = iota
	ribHot
	ribPress
)

const (
	mouseRibOverhang = 5
	mouseRibHeight   = 30
	mouseRibSpacing  = 5
	mouseRibSpeed    = 32
)

type mouseScrollWatch struct {
	Scrolling bool
	Direction ScrollDirection
}

type ribStripKey struct {
	mode      ribMode
	highlight string
}

var ribStripCache svgCache[ribStripKey]

func ribModeFor(state MouseIconState) ribMode {
	if state.Middle {
		return ribPress
	}
	if state.Scrolling {
		return ribHot
	}
	return ribNormal
}

func ribModeClass(mode ribMode) string {
	switch mode {
	case ribPress:
		return "ribPress"
	case ribHot:
		return "ribHot"
	default:
		return "rib"
	}
}

func writeMouseRibs(b *strings.Builder, mode ribMode) {
	class := ribModeClass(mode)
	for _, y := range []string{"21.8", "26.8", "31.8", "36.8"} {
		b.WriteString(`<rect x="29" y="`)
		b.WriteString(y)
		b.WriteString(`" width="6" height="1.4" rx="0.7" class="`)
		b.WriteString(class)
		b.WriteString(`"/>`)
	}
}

func ribStripSVG(mode ribMode, highlight string) *ui.SVG {
	if mode != ribHot {
		highlight = ""
	}
	key := ribStripKey{mode: mode, highlight: highlight}
	return ribStripCache.get(key, func() *ui.SVG {
		var b strings.Builder
		b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 30" fill="none">`)
		b.WriteString(ribStripStyle(mode, highlight))
		for _, y := range []string{"1.8", "6.8", "11.8", "16.8", "21.8", "26.8"} {
			b.WriteString(`<rect x="2" y="`)
			b.WriteString(y)
			b.WriteString(`" width="6" height="1.4" rx="0.7" class="rib"/>`)
		}
		b.WriteString(`</svg>`)
		return ui.MustParseSVG([]byte(b.String()))
	})
}

func ribStripStyle(mode ribMode, highlight string) string {
	switch mode {
	case ribPress:
		return `<style>.rib{fill:#FFFFFF}</style>`
	case ribHot:
		p := newHighlightPalette(highlight)
		return `<style>.rib{fill:` + p.ribLight + `}@media (prefers-color-scheme: dark){.rib{fill:` + p.ribDark + `}}</style>`
	default:
		return `<style>.rib{fill:#8B97A9}@media (prefers-color-scheme: dark){.rib{fill:#222831}}</style>`
	}
}

func ribScrollDirection(dir ScrollDirection) float32 {
	switch dir {
	case ScrollDown, ScrollRight:
		return 1
	default:
		return -1
	}
}

func scrollRibOffset(current float32, dir ScrollDirection, delta time.Duration, size float32) float32 {
	scale := size / 96
	spacing := float32(mouseRibSpacing) * scale
	if spacing <= 0 {
		return 0
	}
	step := float32(delta.Seconds()) * mouseRibSpeed * scale * ribScrollDirection(dir)
	next := float32(math.Mod(float64(current+step), float64(spacing)))
	if next < 0 {
		next += spacing
	}
	return next
}

func mouseRibLayer(size float32, mode func() ribMode, offset *ui.Animated, highlightFn func() string) ui.Element {
	scale := size / 96
	return ui.Box().Style(style.Of(
		style.Position(style.Absolute),
		style.Left(27*scale),
		style.Top(20*scale),
		style.Width(10*scale),
		style.Height(20*scale),
		style.Overflow(style.Clip),
	)).Children(func() {
		ui.DynamicOn(func() ribStripKey {
			mode := mode()
			highlight := ""
			if mode == ribHot {
				highlight = highlightColor(highlightFn)
			}
			return ribStripKey{mode: mode, highlight: highlight}
		}, func(render ribStripKey) {
			ui.Image(ribStripSVG(render.mode, render.highlight)).Fit(ui.Contain).Style(style.Of(
				style.Position(style.Absolute),
				style.Left(0),
				style.Top(-mouseRibOverhang*scale),
				style.Width(10*scale),
				style.Height(mouseRibHeight*scale),
				ui.LivePose(ui.AnimatedPose{Y: offset}),
			))
		})
	})
}
