package input

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/text"
	"my-tools/internal/components/theme"
)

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
				style.FontSize(theme.TextSize(11.5)),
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
