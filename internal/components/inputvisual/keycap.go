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
	attrs := []style.Attr{
		style.Width(width),
		style.Height(KeycapHeight),
		style.Position(style.Relative),
		style.NoShrink(true),
		style.TextColor(style.Palette.Text),
		ui.Animate(visualTransition()),
		appearEnter(),
		keycapExit(),
	}
	return ui.Box().Style(style.Of(attrs...)).Children(func() {
		keycapImage(width, pressed)
		keycapLabel(label, width, top)
	})
}

// KeycapBound renders one keycap following a reactive pressed state.
func KeycapBound(label string, width float32, pressed, leaving func() bool) ui.Element {
	if width <= 0 {
		width = KeycapWidth(label)
	}
	if pressed == nil {
		pressed = func() bool { return false }
	}
	if leaving == nil {
		leaving = func() bool { return false }
	}
	normalOpacity := ui.AnimateTo(func() float32 {
		if pressed() {
			return 0
		}
		return 1
	}, pressFade)
	pressedOpacity := ui.AnimateTo(func() float32 {
		if pressed() {
			return 1
		}
		return 0
	}, pressFade)
	labelY := ui.AnimateTo(func() float32 {
		if pressed() {
			return 5
		}
		return 0
	}, pressSpring)
	leaveOpacity := ui.AnimateTo(func() float32 {
		if leaving() {
			return 0
		}
		return 1
	}, keycapExitMotion)
	leaveScale := ui.AnimateTo(func() float32 {
		if leaving() {
			return 0.82
		}
		return 1
	}, keycapExitMotion)
	leaveY := ui.AnimateTo(func() float32 {
		if leaving() {
			return -6
		}
		return 0
	}, keycapExitMotion)
	attrs := []style.Attr{
		style.Width(width),
		style.Height(KeycapHeight),
		style.Position(style.Relative),
		style.NoShrink(true),
		style.TextColor(style.Palette.Text),
		ui.Animate(visualTransition()),
		appearEnter(),
	}
	return ui.Box().Style(style.Of(attrs...)).Children(func() {
		ui.Box().Style(style.Of(
			style.Width(width),
			style.Height(KeycapHeight),
			style.Position(style.Relative),
			ui.LiveOpacity(leaveOpacity),
			ui.LivePose(ui.AnimatedPose{Scale: leaveScale, Y: leaveY}),
		)).Children(func() {
			keycapLayer(keycapBaseSVG(width), width, style.Position(style.Absolute), style.Left(0), style.Top(0))
			keycapLayer(keycapCapSVG(width, false), width, style.Position(style.Absolute), style.Left(0), style.Top(0),
				ui.LiveOpacity(normalOpacity), ui.LivePose(ui.AnimatedPose{Y: labelY}))
			keycapLayer(keycapCapSVG(width, true), width, style.Position(style.Absolute), style.Left(0), style.Top(0),
				ui.LiveOpacity(pressedOpacity), ui.LivePose(ui.AnimatedPose{Y: labelY}))
			keycapLabel(label, width, 2, ui.LivePose(ui.AnimatedPose{Y: labelY}))
		})
	})
}

func keycapImage(width float32, pressed bool, extra ...style.Attr) ui.Element {
	return keycapLayer(keycapSVG(width, pressed), width, extra...)
}

func keycapLayer(svg *ui.SVG, width float32, extra ...style.Attr) ui.Element {
	attrs := []style.Attr{
		style.Width(width),
		style.Height(KeycapHeight),
		style.TextColor(style.Palette.Text),
	}
	attrs = append(attrs, extra...)
	return ui.Image(svg).Fit(ui.Contain).Style(style.Of(attrs...))
}

func keycapLabel(label string, width, top float32, extra ...style.Attr) ui.Element {
	attrs := []style.Attr{
		style.Width(width),
		style.Height(keycapBodyHeight),
		style.Position(style.Absolute),
		style.Left(0),
		style.Top(top),
		style.Align(style.Center),
		style.Justify(style.Center),
	}
	attrs = append(attrs, extra...)
	return ui.Box().Style(style.Of(attrs...)).Children(func() {
		ui.Text(label).Style(style.Of(
			style.FontSize(theme.TextSize(13)),
			style.FontWeight(style.Semibold),
			style.TextColor(style.Palette.Text),
			style.NoWrap(true),
		))
	})
}

type keycapKey struct {
	width   float32
	pressed bool
}

var keycapCache sync.Map

const keycapStyle = `<style>` +
	`.wall{fill:url(#wallL)}.cap{fill:url(#capL)}` +
	`@media (prefers-color-scheme: dark){` +
	`.wall{fill:url(#wallD)}.cap{fill:url(#capD)}` +
	`}</style>`

const keycapPressStyle = `<style>` +
	`.wall{fill:url(#wallL)}.cap{fill:url(#pressL)}` +
	`@media (prefers-color-scheme: dark){` +
	`.wall{fill:url(#wallD)}.cap{fill:url(#pressD)}` +
	`}</style>`

const keycapDefs = `<linearGradient id="wallL" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#C9D1DD"/><stop offset="1" stop-color="#9FAABC"/></linearGradient>` +
	`<linearGradient id="wallD" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#1B2028"/><stop offset="1" stop-color="#0D1015"/></linearGradient>` +
	`<linearGradient id="capL" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#F8FAFC"/><stop offset="0.45" stop-color="#EDF1F6"/><stop offset="1" stop-color="#DDE4EE"/></linearGradient>` +
	`<linearGradient id="capD" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#3B4250"/><stop offset="0.45" stop-color="#303743"/><stop offset="1" stop-color="#282E38"/></linearGradient>` +
	`<linearGradient id="pressL" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#86EFAC"/><stop offset="0.55" stop-color="#4ADE80"/><stop offset="1" stop-color="#22C55E"/></linearGradient>` +
	`<linearGradient id="pressD" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#277F58"/><stop offset="0.55" stop-color="#1F6E4A"/><stop offset="1" stop-color="#144A30"/></linearGradient>`

func keycapSVG(width float32, pressed bool) *ui.SVG {
	key := keycapKey{width: width, pressed: pressed}
	if cached, ok := keycapCache.Load(key); ok {
		return cached.(*ui.SVG)
	}
	top := "2"
	style := keycapStyle
	if pressed {
		top = "7"
		style = keycapPressStyle
	}
	w := strconv.FormatFloat(float64(width), 'f', -1, 32)
	innerW := strconv.FormatFloat(float64(width-8), 'f', -1, 32)
	baseW := strconv.FormatFloat(float64(width-4), 'f', -1, 32)
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 `)
	b.WriteString(w)
	b.WriteString(` 40" fill="none">`)
	b.WriteString(style)
	b.WriteString(`<defs>`)
	b.WriteString(keycapDefs)
	b.WriteString(`</defs>`)
	b.WriteString(`<rect x="2" y="9" width="`)
	b.WriteString(baseW)
	b.WriteString(`" height="30" rx="9" class="wall" stroke="currentColor" stroke-width="1.6"/>`)
	b.WriteString(`<rect x="4" y="`)
	b.WriteString(top)
	b.WriteString(`" width="`)
	b.WriteString(innerW)
	b.WriteString(`" height="29" rx="8" class="cap"/>`)
	b.WriteString(`<rect x="4" y="`)
	b.WriteString(top)
	b.WriteString(`" width="`)
	b.WriteString(innerW)
	b.WriteString(`" height="29" rx="8" stroke="currentColor" stroke-width="1.9"/>`)
	b.WriteString(`</svg>`)
	svg := ui.MustParseSVG([]byte(b.String()))
	keycapCache.Store(key, svg)
	return svg
}

var keycapBaseCache sync.Map

var keycapCapCache sync.Map

const keycapWallStyle = `<style>` +
	`.wall{fill:url(#wallL)}` +
	`@media (prefers-color-scheme: dark){` +
	`.wall{fill:url(#wallD)}` +
	`}</style>`

const keycapWallDefs = `<linearGradient id="wallL" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#C9D1DD"/><stop offset="1" stop-color="#9FAABC"/></linearGradient>` +
	`<linearGradient id="wallD" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#1B2028"/><stop offset="1" stop-color="#0D1015"/></linearGradient>`

const keycapCapStyle = `<style>` +
	`.cap{fill:url(#capL)}` +
	`@media (prefers-color-scheme: dark){` +
	`.cap{fill:url(#capD)}` +
	`}</style>`

const keycapCapPressStyle = `<style>` +
	`.cap{fill:url(#pressL)}` +
	`@media (prefers-color-scheme: dark){` +
	`.cap{fill:url(#pressD)}` +
	`}</style>`

const keycapCapDefs = `<linearGradient id="capL" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#F8FAFC"/><stop offset="0.45" stop-color="#EDF1F6"/><stop offset="1" stop-color="#DDE4EE"/></linearGradient>` +
	`<linearGradient id="capD" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#3B4250"/><stop offset="0.45" stop-color="#303743"/><stop offset="1" stop-color="#282E38"/></linearGradient>` +
	`<linearGradient id="pressL" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#86EFAC"/><stop offset="0.55" stop-color="#4ADE80"/><stop offset="1" stop-color="#22C55E"/></linearGradient>` +
	`<linearGradient id="pressD" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#277F58"/><stop offset="0.55" stop-color="#1F6E4A"/><stop offset="1" stop-color="#144A30"/></linearGradient>`

func keycapBaseSVG(width float32) *ui.SVG {
	if cached, ok := keycapBaseCache.Load(width); ok {
		return cached.(*ui.SVG)
	}
	w := strconv.FormatFloat(float64(width), 'f', -1, 32)
	baseW := strconv.FormatFloat(float64(width-4), 'f', -1, 32)
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 `)
	b.WriteString(w)
	b.WriteString(` 40" fill="none">`)
	b.WriteString(keycapWallStyle)
	b.WriteString(`<defs>`)
	b.WriteString(keycapWallDefs)
	b.WriteString(`</defs>`)
	b.WriteString(`<rect x="2" y="9" width="`)
	b.WriteString(baseW)
	b.WriteString(`" height="30" rx="9" class="wall" stroke="currentColor" stroke-width="1.6"/>`)
	b.WriteString(`</svg>`)
	svg := ui.MustParseSVG([]byte(b.String()))
	keycapBaseCache.Store(width, svg)
	return svg
}

func keycapCapSVG(width float32, pressed bool) *ui.SVG {
	key := keycapKey{width: width, pressed: pressed}
	if cached, ok := keycapCapCache.Load(key); ok {
		return cached.(*ui.SVG)
	}
	w := strconv.FormatFloat(float64(width), 'f', -1, 32)
	innerW := strconv.FormatFloat(float64(width-8), 'f', -1, 32)
	style := keycapCapStyle
	if pressed {
		style = keycapCapPressStyle
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 `)
	b.WriteString(w)
	b.WriteString(` 40" fill="none">`)
	b.WriteString(style)
	b.WriteString(`<defs>`)
	b.WriteString(keycapCapDefs)
	b.WriteString(`</defs>`)
	b.WriteString(`<rect x="4" y="2" width="`)
	b.WriteString(innerW)
	b.WriteString(`" height="29" rx="8" class="cap"/>`)
	b.WriteString(`<rect x="4" y="2" width="`)
	b.WriteString(innerW)
	b.WriteString(`" height="29" rx="8" stroke="currentColor" stroke-width="1.9"/>`)
	b.WriteString(`</svg>`)
	svg := ui.MustParseSVG([]byte(b.String()))
	keycapCapCache.Store(key, svg)
	return svg
}
