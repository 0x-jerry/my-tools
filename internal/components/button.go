package components

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ButtonVariant chooses the visual role of a button.
type ButtonVariant int

const (
	ButtonPrimary ButtonVariant = iota
	ButtonSecondary
	ButtonDanger
	ButtonGhost
)

// ButtonProps describes a button. Disabled is called reactively.
type ButtonProps struct {
	Label    string
	Variant  ButtonVariant
	Disabled func() bool
	OnClick  func()
}

func buttonStyle(t *ui.Theme, variant ButtonVariant) style.Attr {
	common := []style.Attr{
		style.PaddingY(t.Space(2)),
		style.PaddingX(t.Space(3)),
		style.MinHeight(t.Space(10)),
		style.Radius(t.Radius),
		style.BorderWidth(1),
		style.FontSize(t.Rem(0.92)),
		style.FontWeight(style.Medium),
		style.Cursor(style.CursorPointer),
		style.Focused(style.BorderColor(style.Palette.Focus)),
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
			style.Background(style.Palette.Danger.Alpha(0.10)),
			style.TextColor(style.Palette.Danger),
			style.BorderColor(style.Palette.Danger.Alpha(0.22)),
			style.Hover(style.Background(style.Palette.Danger.Alpha(0.16)), style.BorderColor(style.Palette.Danger.Alpha(0.35))),
			style.Pressed(style.Background(style.Palette.Danger.Alpha(0.24)), style.BorderColor(style.Palette.Danger.Alpha(0.45))),
		}
	case ButtonGhost:
		colors = []style.Attr{
			style.Background(style.Palette.Surface),
			style.TextColor(style.Palette.Text),
			style.BorderColor(style.Palette.Surface),
			style.Hover(style.Background(style.Palette.SurfaceHover), style.BorderColor(style.Palette.SurfaceHover)),
			style.Pressed(style.Background(style.Palette.SurfacePressed), style.BorderColor(style.Palette.SurfacePressed)),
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
	t := theme()
	el := ui.Button(p.Label)
	if p.OnClick != nil {
		el = el.OnClick(p.OnClick)
	}
	if p.Disabled != nil {
		el = el.Disabled(p.Disabled)
	}
	attrs := []style.Attr{buttonStyle(t, p.Variant)}
	attrs = append(attrs, extra...)
	return el.Style(style.Of(attrs...))
}

// Button renders a standard action button.
func Button(p ButtonProps) ui.Element {
	return buttonElement(p)
}
