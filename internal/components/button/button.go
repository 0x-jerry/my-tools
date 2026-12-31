package button

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"my-tools/internal/components/icons"
	"my-tools/internal/components/theme"
)

// ButtonVariant chooses the visual role of a button.
type ButtonVariant int

const (
	ButtonPrimary ButtonVariant = iota
	ButtonSecondary
	ButtonDanger
	ButtonDangerGhost
	ButtonGhost
)

// ButtonProps describes a button. Disabled is called reactively.
type ButtonProps struct {
	Label           string
	LabelFunc       func() string
	AccessibleLabel string
	Variant         ButtonVariant
	Icon            *ui.SVG
	IconSpin        bool
	AlignLeft       bool
	Disabled        func() bool
	OnClick         func()
}

func buttonStyle(t *ui.Theme, variant ButtonVariant) style.Attr {
	common := []style.Attr{
		style.Height(theme.ControlHeight),
		style.PaddingX(10),
		style.Radius(5),
		style.BorderWidth(1),
		style.FontSize(theme.TextSize(12)),
		style.Gap(5),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.Cursor(style.CursorPointer),
		style.Disabled(
			style.Opacity(0.5),
			style.Cursor(style.CursorDefault),
		),
	}
	var colors []style.Attr
	switch variant {
	case ButtonPrimary:
		colors = []style.Attr{
			style.Background(style.Palette.Accent),
			style.TextColor(style.Palette.AccentText),
			style.BorderColor(style.Palette.Accent),
			style.Hover(style.Background(style.Palette.AccentHover), style.BorderColor(style.Palette.AccentHover)),
			style.Pressed(style.Background(style.Palette.AccentPressed), style.BorderColor(style.Palette.AccentPressed)),
		}
	case ButtonDanger:
		colors = []style.Attr{
			style.Background(style.Palette.Danger.Alpha(0.08)),
			style.TextColor(style.Palette.Danger),
			style.BorderColor(style.Palette.Danger.Alpha(0.20)),
			style.Hover(style.Background(style.Palette.Danger.Alpha(0.14)), style.BorderColor(style.Palette.Danger.Alpha(0.32))),
			style.Pressed(style.Background(style.Palette.Danger.Alpha(0.20)), style.BorderColor(style.Palette.Danger.Alpha(0.4))),
		}
	case ButtonDangerGhost:
		colors = []style.Attr{
			style.Background(style.Transparent),
			style.TextColor(style.Palette.Danger),
			style.BorderColor(style.Transparent),
			style.Hover(style.Background(style.Palette.Danger.Alpha(0.08)), style.TextColor(style.Palette.Danger)),
			style.Pressed(style.Background(style.Palette.Danger.Alpha(0.14)), style.TextColor(style.Palette.Danger)),
		}
	case ButtonGhost:
		colors = []style.Attr{
			style.Background(style.Transparent),
			style.TextColor(style.Palette.TextMuted),
			style.BorderColor(style.Transparent),
			style.Hover(style.Background(style.Palette.SurfaceHover), style.TextColor(style.Palette.Text)),
			style.Pressed(style.Background(style.Palette.SurfacePressed), style.TextColor(style.Palette.Text)),
		}
	default:
		colors = []style.Attr{
			style.Background(style.Palette.Surface),
			style.TextColor(style.Palette.Text),
			style.BorderColor(style.Palette.Border),
			style.Hover(style.Background(style.Palette.SurfaceHover), style.BorderColor(style.Palette.BorderStrong)),
			style.Pressed(style.Background(style.Palette.SurfacePressed), style.BorderColor(style.Palette.BorderStrong)),
		}
	}
	attrs := append(common, colors...)
	return style.Of(attrs...)
}

func buttonElement(p ButtonProps, extra ...style.Attr) ui.Element {
	t := theme.T()
	label := p.Label
	if p.AccessibleLabel != "" {
		label = p.AccessibleLabel
	}
	var el ui.Element
	if p.LabelFunc != nil {
		if p.Icon != nil {
			el = ui.Button("").Label(p.LabelFunc).Children(func() {
				if p.IconSpin {
					icons.SpinningIconElement(p.Icon, 14)
				} else {
					icons.IconElement(p.Icon, 14)
				}
				ui.Text(p.LabelFunc).Style(style.NoWrap(true))
			})
		} else {
			el = ui.Button(p.LabelFunc).Label(p.LabelFunc)
		}
	} else if p.Icon != nil {
		el = ui.Button("").Label(label).Children(func() {
			if p.IconSpin {
				icons.SpinningIconElement(p.Icon, 14)
			} else {
				icons.IconElement(p.Icon, 14)
			}
			if p.Label != "" {
				ui.Text(p.Label).Style(style.NoWrap(true))
			}
		})
	} else {
		el = ui.Button(p.Label).Label(label)
	}
	if p.OnClick != nil {
		el = el.OnClick(p.OnClick)
	}
	if p.Disabled != nil {
		el = el.Disabled(p.Disabled)
	}
	attrs := []style.Attr{buttonStyle(t, p.Variant)}
	if p.AlignLeft {
		attrs = append(attrs, style.Justify(style.Start))
	}
	attrs = append(attrs, extra...)
	return el.Style(style.Of(attrs...))
}

// Button renders a standard action button.
func Button(p ButtonProps) ui.Element {
	return buttonElement(p)
}

// IconButtonProps describes a square icon-only button with an accessible label.
type IconButtonProps struct {
	Label    string
	Icon     *ui.SVG
	Size     float32
	Floating bool
	Plain    bool
	Disabled func() bool
	OnClick  func()
}

// IconButton renders a compact icon-only button.
func IconButton(p IconButtonProps) ui.Element {
	size := p.Size
	if size <= 0 {
		size = 30
	}
	t := theme.T()
	attrs := []style.Attr{
		style.Width(size),
		style.Height(size),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.Cursor(style.CursorPointer),
		style.Disabled(style.Opacity(0.35), style.Cursor(style.CursorDefault)),
	}
	if p.Plain {
		attrs = append(attrs,
			style.Radius(t.Radius-1),
			style.Background(style.Transparent),
			style.TextColor(style.Palette.Accent),
			style.BorderWidth(0),
			style.Hover(style.Background(style.Transparent), style.TextColor(style.Palette.AccentHover)),
			style.Pressed(style.Background(style.Transparent), style.TextColor(style.Palette.AccentPressed)),
		)
	} else if p.Floating {
		attrs = append(attrs,
			style.Radius(size/2),
			style.Background(style.Palette.Surface),
			style.TextColor(style.Palette.Text),
			style.BorderWidth(1),
			style.BorderColor(style.Palette.Border),
			style.Hover(style.Background(style.Palette.SurfaceHover), style.BorderColor(style.Palette.BorderStrong)),
			style.Pressed(style.Background(style.Palette.SurfacePressed), style.BorderColor(style.Palette.BorderStrong)),
			theme.CardShadow(),
		)
	} else {
		attrs = append(attrs,
			style.Radius(t.Radius-1),
			style.Background(style.Transparent),
			style.TextColor(style.Palette.TextMuted),
			style.BorderWidth(0),
			style.Hover(style.Background(style.Palette.SurfaceHover), style.TextColor(style.Palette.Text)),
			style.Pressed(style.Background(style.Palette.SurfacePressed), style.TextColor(style.Palette.Text)),
		)
	}
	el := ui.ButtonBase().Label(p.Label).Style(style.Of(attrs...))
	if p.OnClick != nil {
		el = el.OnClick(p.OnClick)
	}
	if p.Disabled != nil {
		el = el.Disabled(p.Disabled)
	}
	return el.Children(func() {
		iconSize := size * 0.55
		if iconSize < 12 {
			iconSize = 12
		}
		icons.IconElement(p.Icon, iconSize)
	})
}
