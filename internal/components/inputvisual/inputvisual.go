// Package inputvisual provides the reusable visuals for the input visualizer.
package inputvisual

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/icons"
	"my-tools/internal/components/theme"
)

// KeycapWidth returns the fixed width of a keycap for a label.
func KeycapWidth(label string) float32 {
	runes := len([]rune(label))
	w := float32(18 + runes*8)
	if w < 36 {
		w = 36
	}
	return w
}

// Keycap renders one pressed or idle key.
func Keycap(label string, pressed bool) ui.Element {
	return KeycapSized(label, KeycapWidth(label), pressed)
}

// KeycapSized renders one pressed or idle key at a fixed width.
func KeycapSized(label string, width float32, pressed bool) ui.Element {
	t := theme.T()
	if width <= 0 {
		width = KeycapWidth(label)
	}
	box := ui.Box().Style(style.Of(
		style.Width(width),
		style.Height(36),
		style.PaddingX(10),
		style.Radius(t.Radius+3),
		style.BorderWidth(1),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.FontSize(theme.TextSize(13)),
		style.FontWeight(style.Semibold),
		style.NoWrap(true),
	)).Children(func() {
		ui.Text(label)
	})
	if pressed {
		return box.Style(
			style.Background(style.Palette.Accent),
			style.TextColor(style.Palette.AccentText),
			style.BorderColor(style.Palette.Accent),
			style.Translate(0, 1),
		)
	}
	return box.Style(
		style.Background(style.Palette.Surface),
		style.TextColor(style.Palette.Text),
		style.BorderColor(style.Palette.BorderStrong),
	)
}

// Surface fills a transparent overlay window and lets content sit inside it.
func Surface(children func()) ui.Element {
	return ui.Box().Style(style.Of(
		style.Width(style.Fill),
		style.Height(style.Fill),
		style.Background(style.Transparent),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.Padding(8),
	)).Children(children)
}

// KeyboardPanel is the translucent backing behind keycaps.
func KeyboardPanel(children func()) ui.Element {
	t := theme.T()
	return ui.Column().Style(style.Of(
		style.Background(style.Palette.Surface.Alpha(0.94)),
		style.TextColor(style.Palette.Text),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Radius(t.Radius+6),
		style.Padding(10, 12, 10, 12),
		style.Gap(6),
		theme.PopupShadow(),
	)).Children(children)
}

// RingShape distinguishes mouse buttons without relying on color.
type RingShape int

const (
	RingCircle RingShape = iota
	RingOutline
	RingSquare
)

// ClickRingProps describes one click effect.
type ClickRingProps struct {
	Label    string
	Shape    RingShape
	Pressed  bool
	Progress float64
}

// ClickRing renders a click effect in an 84x84 box.
func ClickRing(p ClickRingProps) ui.Element {
	progress := p.Progress
	size := float32(30)
	opacity := float32(1)
	if !p.Pressed {
		size = 24 + 58*float32(progress)
		opacity = 1 - 0.7*float32(progress)
	}
	var ring ui.Element
	switch p.Shape {
	case RingCircle:
		ring = ui.Box().Style(style.Of(
			style.Background(style.Palette.Accent.Alpha(0.85)),
		))
	case RingOutline:
		ring = ui.Box().Style(style.Of(
			style.BorderWidth(4),
			style.BorderColor(style.Palette.Accent),
			style.Background(style.Transparent),
		))
	default:
		ring = ui.Box().Style(style.Of(
			style.BorderWidth(3),
			style.BorderColor(style.Palette.Accent),
			style.Background(style.Palette.Accent.Alpha(0.25)),
		))
	}
	radius := style.Radius(999)
	if p.Shape == RingSquare {
		radius = style.Radius(10)
	}
	return ui.Box().Style(style.Of(
		style.Width(84),
		style.Height(84),
		style.Position(style.Relative),
		style.Align(style.Center),
		style.Justify(style.Center),
	)).Children(func() {
		ui.Box().Style(style.Of(
			style.Position(style.Absolute),
			style.Left((84-size)/2),
			style.Top((84-size)/2),
			style.Width(size),
			style.Height(size),
			style.Opacity(opacity),
			radius,
		)).Children(func() {
			ring.Style(style.Width(size), style.Height(size)).Children(func() {})
		})
		ui.Box().Style(style.Of(
			style.Position(style.Absolute),
			style.Bottom(2),
			style.PaddingX(7),
			style.PaddingY(2),
			style.Radius(7),
			style.Background(style.Palette.Surface.Alpha(0.94)),
			style.BorderWidth(1),
			style.BorderColor(style.Palette.Border),
		)).Children(func() {
			ui.Text(p.Label).Style(style.Of(
				style.FontSize(theme.TextSize(11)),
				style.FontWeight(style.Semibold),
				style.TextColor(style.Palette.Text),
				style.NoWrap(true),
			))
		})
	})
}

// ScrollDirection is the direction a wheel hint points.
type ScrollDirection int

const (
	ScrollUp ScrollDirection = iota
	ScrollDown
	ScrollLeft
	ScrollRight
)

// ScrollHint renders the merged wheel direction bubble.
func ScrollHint(label string, direction ScrollDirection) ui.Element {
	icon := icons.ArrowUp
	switch direction {
	case ScrollDown:
		icon = icons.ArrowDown
	case ScrollLeft:
		icon = icons.ArrowLeft
	case ScrollRight:
		icon = icons.ArrowRight
	}
	t := theme.T()
	return ui.Column().Style(style.Of(
		style.Align(style.Center),
		style.Justify(style.Center),
		style.Gap(2),
		style.Padding(8, 10, 8, 10),
		style.Background(style.Palette.Surface.Alpha(0.94)),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Radius(t.Radius+6),
		theme.PopupShadow(),
	)).Children(func() {
		icons.IconElement(icon, 26)
		ui.Text(label).Style(style.Of(
			style.FontSize(theme.TextSize(11)),
			style.FontWeight(style.Semibold),
			style.TextColor(style.Palette.Text),
			style.NoWrap(true),
		))
	})
}

// ProgressBar is a tiny accent dot used as a visual marker in examples.
func ProgressBar(width, height float32, alpha float32) ui.Element {
	return ui.Box().Style(style.Of(
		style.Width(width),
		style.Height(height),
		style.Radius(height/2),
		style.Background(style.Palette.Accent.Alpha(alpha)),
	))
}
