package layout

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"my-tools/internal/components/theme"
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
	Fill       bool
	FillWidth  bool
	FillHeight bool
	Grow       bool
	Scroll     bool
	Gap        Spacing
	GapPX      float32
	Padding    Spacing
	PadTop     float32
	PadRight   float32
	PadBottom  float32
	PadLeft    float32
	AlignTop   bool
	Stretch    bool
	Between    bool
	Wrap       bool
}

func layoutStyle(t *ui.Theme, l Layout, horizontal bool) style.Attr {
	attrs := []style.Attr{}
	if l.FillWidth {
		attrs = append(attrs, style.Width(style.Fill))
	}
	if l.FillHeight {
		attrs = append(attrs, style.Height(style.Fill))
	}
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
	if l.GapPX > 0 {
		attrs = append(attrs, style.Gap(l.GapPX))
	} else if l.Gap != SpaceNone {
		attrs = append(attrs, style.Gap(themeGap(t, l.Gap)))
	}
	if l.PadTop != 0 || l.PadRight != 0 || l.PadBottom != 0 || l.PadLeft != 0 {
		attrs = append(attrs, style.Padding(l.PadTop, l.PadRight, l.PadBottom, l.PadLeft))
	} else if l.Padding != SpaceNone {
		attrs = append(attrs, style.Padding(themeGap(t, l.Padding)))
	}
	if horizontal {
		if l.Stretch {
			attrs = append(attrs, style.Align(style.Stretch))
		} else if l.AlignTop {
			attrs = append(attrs, style.Align(style.Start))
		} else {
			attrs = append(attrs, style.Align(style.Center))
		}
		if l.Between {
			attrs = append(attrs, style.Justify(style.SpaceBetween))
		}
		if l.Wrap {
			attrs = append(attrs, style.Wrap(true))
		}
	} else {
		attrs = append(attrs, style.Align(style.Stretch))
		if l.Between {
			attrs = append(attrs, style.Justify(style.SpaceBetween))
		}
	}
	return style.Of(append([]style.Attr{style.MinHeight(0), style.MinWidth(0)}, attrs...)...)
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
	t := theme.T()
	attrs := []style.Attr{layoutStyle(t, l, false)}
	el := ui.Column().Style(style.Of(attrs...))
	el.Children(children)
	return el
}

// Row is a horizontal stack with vertically centered items.
func Row(l Layout, children func()) ui.Element {
	t := theme.T()
	attrs := []style.Attr{layoutStyle(t, l, true)}
	el := ui.Row().Style(style.Of(attrs...))
	el.Children(children)
	return el
}

// Scroll is a scrolling container.
func Scroll(l Layout, children func()) ui.Element {
	t := theme.T()
	l.Fill = false
	l.FillHeight = false
	l.FillWidth = false
	attrs := []style.Attr{layoutStyle(t, l, false), style.Width(style.Fill), style.Height(0), style.Grow(1), style.Align(style.Stretch)}
	el := ui.ScrollView().Style(style.Of(attrs...))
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
		style.Background(theme.BorderSoft()),
	))
}

// Grid lays out children in responsive equal-width columns of at least minWidth.
func Grid(minWidth, gap float32, children func()) ui.Element {
	grid := ui.Box().Style(style.Of(
		style.Width(style.Fill),
		style.Columns(style.RepeatAutoFit(style.Fr(1).Min(minWidth))),
		style.Gap(gap),
	))
	grid.Children(children)
	return grid
}
