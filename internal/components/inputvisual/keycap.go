package inputvisual

import (
	"strconv"
	"strings"
	"sync"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/theme"
)

// KeycapHeight is the rendered height of one keycap including its base.
const KeycapHeight = 40

const keycapBodyHeight = 29

// KeycapWidth returns the fixed width of a keycap for a label.
func KeycapWidth(label string) float32 {
	runes := len([]rune(label))
	w := float32(18 + runes*8)
	if w < 40 {
		w = 40
	}
	return w
}

// Keycap renders one pressed or released key.
func Keycap(label string, pressed bool) ui.Element {
	return KeycapSized(label, KeycapWidth(label), pressed)
}

// KeycapSized renders one keycap at a fixed width.
func KeycapSized(label string, width float32, pressed bool) ui.Element {
	if width <= 0 {
		width = KeycapWidth(label)
	}
	top := float32(2)
	if pressed {
		top = 7
	}
	return ui.Box().Style(style.Of(
		style.Width(width),
		style.Height(KeycapHeight),
		style.Position(style.Relative),
		style.NoShrink(true),
		style.TextColor(style.Palette.Text),
	)).Children(func() {
		ui.Image(keycapSVG(width, pressed)).Fit(ui.Contain).Style(style.Of(
			style.Width(width),
			style.Height(KeycapHeight),
			style.TextColor(style.Palette.Text),
		))
		ui.Box().Style(style.Of(
			style.Width(width),
			style.Height(keycapBodyHeight),
			style.Position(style.Absolute),
			style.Left(0),
			style.Top(top),
			style.Align(style.Center),
			style.Justify(style.Center),
		)).Children(func() {
			ui.Text(label).Style(style.Of(
				style.FontSize(theme.TextSize(13)),
				style.FontWeight(style.Semibold),
				style.TextColor(style.Palette.Text),
				style.NoWrap(true),
			))
		})
	})
}

type keycapKey struct {
	width   float32
	pressed bool
}

var keycapCache sync.Map

func keycapSVG(width float32, pressed bool) *ui.SVG {
	key := keycapKey{width: width, pressed: pressed}
	if cached, ok := keycapCache.Load(key); ok {
		return cached.(*ui.SVG)
	}
	top := "2"
	if pressed {
		top = "7"
	}
	w := strconv.FormatFloat(float64(width), 'f', -1, 32)
	innerW := strconv.FormatFloat(float64(width-8), 'f', -1, 32)
	baseW := strconv.FormatFloat(float64(width-4), 'f', -1, 32)
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 `)
	b.WriteString(w)
	b.WriteString(` 40" fill="none">`)
	b.WriteString(`<rect x="2" y="8" width="`)
	b.WriteString(baseW)
	b.WriteString(`" height="31" rx="9" fill="currentColor" fill-opacity="0.16" stroke="currentColor" stroke-width="2.2"/>`)
	b.WriteString(`<rect x="4" y="`)
	b.WriteString(top)
	b.WriteString(`" width="`)
	b.WriteString(innerW)
	b.WriteString(`" height="29" rx="8" fill="currentColor" fill-opacity="0.36" stroke="currentColor" stroke-width="2.2"/>`)
	b.WriteString(`</svg>`)
	svg := ui.MustParseSVG([]byte(b.String()))
	keycapCache.Store(key, svg)
	return svg
}
