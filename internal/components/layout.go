package components

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Spacing is a semantic spacing step.
type Spacing int

const (
	SpaceNone Spacing = iota
	SpaceSmall
	SpaceMedium
	SpaceLarge
)

func themeGap(t *ui.Theme, s Spacing) float32 {
	switch s {
	case SpaceSmall:
		return t.Space(1)
	case SpaceMedium:
		return t.Space(2)
	case SpaceLarge:
		return t.Space(4)
	default:
		return 0
	}
}

// Layout describes the semantic layout of a stack container.
type Layout struct {
	Fill    bool
	Grow    bool
	Scroll  bool
	Gap     Spacing
	Padding Spacing
}

func layoutStyle(t *ui.Theme, l Layout, horizontal bool) style.Attr {
	attrs := []style.Attr{}
	if l.Fill {
		if horizontal {
			attrs = append(attrs, style.Width(style.Fill))
		} else {
			attrs = append(attrs, style.Height(style.Fill))
		}
	}
	if l.Grow {
		attrs = append(attrs, style.Grow(1))
	}
	if l.Gap != SpaceNone {
		attrs = append(attrs, style.Gap(themeGap(t, l.Gap)))
	}
	if l.Padding != SpaceNone {
		attrs = append(attrs, style.Padding(themeGap(t, l.Padding)))
	}
	return style.Of(attrs...)
}

// Screen is the full-window background container.
func Screen(children func()) ui.Element {
	return ui.Column().Style(
		style.Of(
			style.Width(style.Fill),
			style.Height(style.Fill),
			style.Background(style.Palette.Background),
			style.TextColor(style.Palette.Text),
		),
	).Children(children)
}

// Column is a vertical stack.
func Column(l Layout, children func()) ui.Element {
	t := theme()
	attrs := []style.Attr{layoutStyle(t, l, false), style.Align(style.Stretch)}
	if l.Scroll {
		el := ui.ScrollView()
		el.Style(style.Of(attrs...))
		el.Children(children)
		return el
	}
	return ui.Column().Style(style.Of(attrs...)).Children(children)
}

// Row is a horizontal stack with vertically centered items.
func Row(l Layout, children func()) ui.Element {
	t := theme()
	attrs := []style.Attr{layoutStyle(t, l, true), style.Align(style.Center)}
	return ui.Row().Style(style.Of(attrs...)).Children(children)
}

// Scroll is a scrolling container.
func Scroll(l Layout, children func()) ui.Element {
	t := theme()
	l.Scroll = true
	attrs := []style.Attr{layoutStyle(t, l, false), style.Align(style.Stretch)}
	el := ui.ScrollView()
	el.Style(style.Of(attrs...))
	el.Children(children)
	return el
}

// Spacer fills remaining space along the parent's main axis.
func Spacer() ui.Element {
	return ui.Box().Style(style.Grow(1))
}

// Divider is a thin horizontal separator.
func Divider() ui.Element {
	return ui.Box().Style(style.Of(
		style.Width(style.Fill),
		style.Height(1),
		style.Background(style.Palette.Border),
	))
}
