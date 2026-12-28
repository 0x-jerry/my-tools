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

// FormRowProps describes a form row with a fixed-width label at the start.
type FormRowProps struct {
	Label    string
	Children func()
}

// FormRow renders a horizontal label and control row for dialogs.
func FormRow(p FormRowProps) ui.Element {
	return ui.Row().Style(style.Of(
		style.Width(style.Fill),
		style.Gap(12),
		style.Align(style.Center),
	)).Children(func() {
		ui.Text(p.Label).Style(style.Of(
			style.Width(56),
			style.NoShrink(true),
			style.FontSize(theme.TextSize(12.5)),
			style.TextColor(style.Palette.Text),
		))
		ui.Column().Style(style.Of(
			style.Grow(1),
			style.MinWidth(0),
		)).Children(func() {
			if p.Children != nil {
				p.Children()
			}
		})
	})
}
