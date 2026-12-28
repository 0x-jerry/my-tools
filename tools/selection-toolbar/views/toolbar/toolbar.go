// Package toolbar renders the floating selection toolbar surface and items.
package toolbar

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/icons"
	"my-tools/internal/components/theme"
)

const (
	ItemHeight   = 30
	Pad          = 16
	TooltipSpace = 32
	ErrorGap     = 4
	ErrorHeight  = 28
)

// ItemProps describes one clickable toolbar item.
type ItemProps struct {
	Label       string
	Description string
	Icon        *ui.SVG
	Glyph       string
	HideLabel   bool
	Selected    bool
	OnClick     func()
}

// Surface is the transparent window root that leaves room for the shadow and tooltips.
func Surface(children func()) ui.Element {
	return ui.Column().Style(style.Of(
		style.Width(style.Fill),
		style.Height(style.Fill),
		style.Background(style.Transparent),
		style.Padding(style.Pad(Pad+TooltipSpace, Pad+TooltipSpace, Pad, Pad+TooltipSpace)),
		style.Gap(ErrorGap),
		style.Align(style.Center),
		style.Justify(style.Center),
	)).Children(children)
}

// Panel renders the raised horizontal toolbar row.
func Panel(children func()) ui.Element {
	t := theme.T()
	shadow := style.RGBA(0, 0, 0, 0.18)
	if t.Dark {
		shadow = style.RGBA(0, 0, 0, 0.45)
	}
	return ui.Row().Style(style.Of(
		style.Height(ItemHeight),
		style.Radius(10),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Background(style.Palette.Surface),
		style.Overflow(style.Clip),
		style.Shadow(style.BoxShadow{Y: 4, Blur: 12, Color: shadow}),
	)).Children(children)
}

// Divider separates adjacent toolbar items.
func Divider() ui.Element {
	return ui.Box().Style(style.Of(
		style.Width(1),
		style.Height(12),
		style.Background(style.Palette.Border),
	))
}

// Item renders one toolbar button.
func Item(p ItemProps) ui.Element {
	paddingX := float32(10)
	gap := float32(5)
	if p.HideLabel {
		paddingX = 8
		gap = 0
	}
	attrs := []style.Attr{
		style.Height(ItemHeight),
		style.PaddingX(paddingX),
		style.Gap(gap),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.BorderWidth(0),
		style.Radius(0),
		style.FontSize(theme.TextSize(11.5)),
		style.FontWeight(style.Medium),
		style.Cursor(style.CursorPointer),
		style.TextColor(func() style.Color {
			if p.Selected {
				return style.Palette.Accent
			}
			return style.Palette.Text
		}),
		style.Background(func() style.Color {
			if p.Selected {
				return style.Palette.Accent.Alpha(0.14)
			}
			return style.Transparent
		}),
		style.Hover(style.Background(style.Palette.Accent.Alpha(0.10))),
		style.Focused(style.Background(style.Palette.Accent.Alpha(0.10))),
	}
	el := ui.Button("").Label(p.Label).Style(style.Of(attrs...))
	if p.Description != "" {
		el = el.Tooltip(p.Description)
	}
	if p.OnClick != nil {
		el = el.OnClick(p.OnClick)
	}
	el.Children(func() {
		if p.Icon != nil {
			icons.IconElement(p.Icon, 15)
		} else if p.Glyph != "" {
			ui.Text(p.Glyph).Style(style.Of(
				style.FontSize(theme.TextSize(11)),
				style.FontWeight(style.Bold),
				style.TextColor(style.Palette.TextMuted),
			))
		}
		if !p.HideLabel {
			ui.Text(p.Label).Style(style.Of(style.NoWrap(true)))
		}
	})
	return el
}

// ErrorBar shows a link failure below the toolbar row.
func ErrorBar(message string) ui.Element {
	return ui.Row().Style(style.Of(
		style.Height(ErrorHeight),
		style.PaddingX(10),
		style.Radius(8),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Danger.Alpha(0.3)),
		style.Background(style.Palette.Surface),
		style.Align(style.Center),
	)).Children(func() {
		ui.Text(message).Style(style.Of(
			style.FontSize(theme.TextSize(11)),
			style.LineHeight(1.3),
			style.TextColor(style.Palette.Danger),
			style.SingleLine(true),
		))
	})
}

// Message renders an informational line in the toolbar surface.
func Message(message string) ui.Element {
	return ui.Row().Style(style.Of(
		style.Height(ItemHeight),
		style.PaddingX(12),
		style.Align(style.Center),
		style.Justify(style.Center),
	)).Children(func() {
		ui.Text(message).Style(style.Of(
			style.FontSize(theme.TextSize(11.5)),
			style.TextColor(style.Palette.TextMuted),
			style.SingleLine(true),
		))
	})
}
