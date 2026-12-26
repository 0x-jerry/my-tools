package input

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/text"
	"my-tools/internal/components/theme"
)

// TextInputProps describes a single-line text input bound to a signal.
type TextInputProps struct {
	Value       *ui.Signal[string]
	Label       string
	Placeholder string
	Disabled    func() bool
	OnChange    func()
	OnSubmit    func()
}

func inputStyle(t *ui.Theme) style.Attr {
	return style.Of(
		style.Background(style.Palette.Surface),
		style.TextColor(style.Palette.Text),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Radius(t.Radius-1),
		style.PaddingX(10),
		style.Height(36),
		style.FontSize(12.5),
		style.Hover(style.BorderColor(style.Palette.BorderStrong)),
		style.Focused(
			style.Background(style.Palette.Surface),
			style.BorderColor(style.Palette.Accent),
		),
		style.Disabled(
			style.Background(style.Palette.SurfacePressed),
			style.TextColor(style.Palette.TextMuted),
			style.BorderColor(style.Palette.Border),
		),
	)
}

// TextInput renders a themed text input.
func TextInput(p TextInputProps) ui.Element {
	t := theme.T()
	el := ui.TextInput(p.Value).Placeholder(p.Placeholder)
	if p.OnSubmit != nil {
		el = el.OnSubmit(p.OnSubmit)
	}
	if p.OnChange != nil {
		el = el.OnChange(p.OnChange)
	}
	out := el.Element
	if p.Label != "" {
		out = out.Label(p.Label)
	}
	if p.Disabled != nil {
		out = out.Disabled(p.Disabled)
	}
	return out.Style(inputStyle(t))
}

// SelectProps describes a single-choice select control.
type SelectProps struct {
	Value    *ui.Signal[string]
	Label    string
	Options  []string
	Name     func(string) string
	Disabled func() bool
	OnChange func()
}

func selectStyle(t *ui.Theme) style.Attr {
	return style.Of(
		style.Background(style.Palette.Surface),
		style.TextColor(style.Palette.Text),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Radius(t.Radius-1),
		style.PaddingY(6),
		style.PaddingX(10),
		style.MinHeight(36),
		style.MinWidth(180),
		style.FontSize(12.5),
		style.Cursor(style.CursorPointer),
		style.Hover(style.Background(style.Palette.SurfaceHover), style.BorderColor(style.Palette.BorderStrong)),
		style.Pressed(style.Background(style.Palette.SurfacePressed)),
		style.Focused(style.Background(style.Palette.Surface), style.BorderColor(style.Palette.Accent)),
		style.Disabled(
			style.Background(style.Palette.SurfacePressed),
			style.TextColor(style.Palette.TextMuted),
			style.Cursor(style.CursorDefault),
		),
	)
}

// Select renders a themed single-choice select control.
func Select(p SelectProps) ui.Element {
	t := theme.T()
	var el ui.Element
	if p.Name != nil {
		el = ui.SelectNamed(p.Value, p.Options, p.Name)
	} else {
		el = ui.Select(p.Value, p.Options)
	}
	if p.Label != "" {
		el = el.Label(p.Label)
	}
	if p.OnChange != nil {
		el = el.OnChange(p.OnChange)
	}
	if p.Disabled != nil {
		el = el.Disabled(p.Disabled)
	}
	return el.Style(selectStyle(t))
}

// FieldProps wraps a control with a visible label and optional error text.
type FieldProps struct {
	Label    string
	Error    string
	Children func()
}

// Field renders a labelled form field.
func Field(p FieldProps) ui.Element {
	return ui.Column().Style(style.Of(
		style.Gap(5),
		style.Width(style.Fill),
	)).Children(func() {
		if p.Label != "" {
			ui.Text(p.Label).Style(style.Of(
				style.FontSize(11.5),
				style.FontWeight(style.Semibold),
				style.TextColor(style.Palette.TextMuted),
			))
		}
		if p.Children != nil {
			p.Children()
		}
		if p.Error != "" {
			text.Text(p.Error, text.TextError)
		}
	})
}
