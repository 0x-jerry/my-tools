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

// SegmentedOption is one choice of a Segmented control.
type SegmentedOption struct {
	Value string
	Label string
}

// SegmentedProps describes a segmented control bound to a string signal.
type SegmentedProps struct {
	Value   *ui.Signal[string]
	Label   string
	Options []SegmentedOption
}

func segmentedIndex(options []SegmentedOption, value string) int {
	for i, option := range options {
		if option.Value == value {
			return i
		}
	}
	return 0
}

// Segmented renders a segmented control for string choices.
func Segmented(p SegmentedProps) ui.Element {
	labels := make([]string, len(p.Options))
	for i, option := range p.Options {
		labels[i] = option.Label
	}
	selected := ui.NewSignal(segmentedIndex(p.Options, p.Value.Peek()))
	ui.Watch(selected.Get, func(index, _ int) {
		if index < 0 || index >= len(p.Options) {
			return
		}
		if value := p.Options[index].Value; value != p.Value.Peek() {
			p.Value.Set(value)
		}
	})
	ui.WatchFunc(p.Value.Get, func(value, _ string) {
		if want := segmentedIndex(p.Options, value); want != selected.Peek() {
			selected.Set(want)
		}
	}, nil)
	t := theme.T()
	parts := ui.SegmentedBase(selected)
	parts.Group.Label(p.Label).Style(style.Of(
		style.Direction(style.Horizontal),
		style.Align(style.Stretch),
		style.Padding(2),
		style.Gap(2),
		style.Radius(t.Radius),
		style.NoShrink(true),
		style.Background(style.Palette.Background),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
	))
	parts.Group.Children(func() {
		for _, label := range labels {
			parts.Segment().Style(style.Of(
				style.Direction(style.Horizontal),
				style.Align(style.Center),
				style.Justify(style.Center),
				style.Padding(4, 12),
				style.Radius(t.Radius-2),
				style.NoShrink(true),
				style.BorderWidth(1),
				style.BorderColor(style.Transparent),
				style.Background(style.Transparent),
				style.TextColor(style.Palette.TextMuted),
				style.Hover(style.TextColor(style.Palette.Text)),
				style.Checked(
					style.Background(style.Palette.Surface),
					style.BorderColor(style.Palette.Border),
					style.TextColor(style.Palette.Text),
					style.FontWeight(style.Medium),
				),
			)).Label(label).Children(func() {
				ui.Text(label).Style(style.Of(style.SingleLine(true)))
			})
		}
	})
	return parts.Group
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
