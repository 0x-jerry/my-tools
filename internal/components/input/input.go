package input

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/icons"
	"my-tools/internal/components/language"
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
		style.Height(theme.ControlHeight),
		style.FontSize(theme.TextSize(12.5)),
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
		style.Height(theme.ControlHeight),
		style.MinWidth(180),
		style.FontSize(theme.TextSize(12.5)),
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

// CheckboxProps describes a labelled check box bound to a bool signal.
type CheckboxProps struct {
	Checked *ui.Signal[bool]
	Label   string
}

// Checkbox renders a themed check box.
func Checkbox(p CheckboxProps) ui.Element {
	t := theme.T()
	return ui.Checkbox(p.Checked, p.Label).Style(style.Of(
		style.FontSize(theme.TextSize(12.5)),
		style.TextColor(style.Palette.Text),
		style.Gap(8),
		style.Cursor(style.CursorPointer),
		style.Radius(t.Radius-1),
	))
}

// CheckCardProps describes a bordered checkbox card with a detail label.
type CheckCardProps struct {
	Checked        *ui.Signal[bool]
	Label          string
	DetailChildren func()
}

// CheckCard renders a selectable bordered card.
func CheckCard(p CheckCardProps) ui.Element {
	t := theme.T()
	card := ui.CheckboxBase(p.Checked).Label(p.Label).Style(style.Of(
		style.MinWidth(240),
		style.Grow(1),
		style.Direction(style.Horizontal),
		style.Padding(10, 12, 10, 12),
		style.Gap(8),
		style.Align(style.Center),
		style.Background(theme.SurfaceSubtle()),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Radius(t.Radius),
		style.Cursor(style.CursorPointer),
		style.Hover(style.BorderColor(style.Palette.BorderStrong)),
		style.Focused(style.BorderColor(style.Palette.Accent)),
	))
	card.Children(func() {
		ui.Box().Style(style.Of(
			style.Width(16),
			style.Height(16),
			style.Align(style.Center),
			style.Justify(style.Center),
			style.BorderWidth(1),
			style.BorderColor(func() style.Color {
				if p.Checked.Get() {
					return style.Palette.Accent
				}
				return style.Palette.BorderStrong
			}),
			style.Background(func() style.Color {
				if p.Checked.Get() {
					return style.Palette.Accent
				}
				return style.Palette.Surface
			}),
			style.Radius(3),
		)).Children(func() {
			ui.Show(func() bool { return p.Checked.Get() }, func() {
				ui.Icon(icons.Check).Style(style.Of(
					style.Width(11),
					style.Height(11),
					style.TextColor(style.Palette.AccentText),
				))
			})
		})
		ui.Text(p.Label).Style(style.Of(
			style.Grow(1),
			style.FontSize(theme.TextSize(12.5)),
			style.TextColor(style.Palette.Text),
		))
		if p.DetailChildren != nil {
			p.DetailChildren()
		}
	})
	return card
}

// SegmentedOption is one choice of a Segmented control.
type SegmentedOption struct {
	Value           string
	Label           string
	AccessibleLabel string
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
	options := make([]SegmentedOption, len(p.Options))
	for i, option := range p.Options {
		if option.AccessibleLabel == "" {
			option.AccessibleLabel = option.Label
		}
		options[i] = option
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
	slideX := ui.NewAnimated(0, ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond}})
	slideY := ui.NewAnimated(0, ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond}})
	slideW := ui.NewAnimated(0, ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond}})
	slideH := ui.NewSignal(float32(0))
	slideShown := ui.NewSignal(false)
	var segments []ui.Element
	parts.Group.Label(p.Label).Style(style.Of(
		style.Position(style.Relative),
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
		ui.Box().Label(language.M().SegmentedSelectedBg()).AccessHidden(true).IgnoreInput(true).Style(style.Of(
			style.Position(style.Absolute),
			style.Left(0),
			style.Top(0),
			style.Background(style.Palette.Surface),
			style.BorderWidth(1),
			style.BorderColor(style.Palette.Border),
			style.Radius(t.Radius),
			style.Dynamic(func() style.Attr {
				opacity := float32(0)
				if slideShown.Get() {
					opacity = 1
				}
				return style.Of(
					style.Width(slideW.Get()),
					style.Height(slideH.Get()),
					style.Opacity(opacity),
				)
			}),
			ui.LivePose(ui.AnimatedPose{X: slideX, Y: slideY}),
		))
		for _, option := range options {
			segment := parts.Segment().Style(style.Of(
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
					style.TextColor(style.Palette.Text),
					style.FontWeight(style.Medium),
				),
			)).Label(option.AccessibleLabel).Children(func() {
				ui.Text(option.Label).Style(style.Of(style.SingleLine(true)))
			})
			segments = append(segments, segment)
		}
	})
	first := true
	ui.AfterFrame(func() {
		if len(segments) == 0 {
			if slideShown.Peek() {
				slideShown.Set(false)
			}
			return
		}
		groupRect := parts.Group.LayoutBounds()
		if groupRect.W <= 0 || groupRect.H <= 0 {
			return
		}
		index := selected.Peek()
		if index < 0 || index >= len(segments) {
			if slideShown.Peek() {
				slideShown.Set(false)
			}
			return
		}
		segment := segments[index]
		if !segment.Valid() {
			return
		}
		box := segment.LayoutBounds()
		if box.W <= 0 || box.H <= 0 {
			return
		}
		x, y := box.X-groupRect.X-1, box.Y-groupRect.Y-1
		if slideH.Peek() != box.H {
			slideH.Set(box.H)
		}
		if !slideShown.Peek() {
			slideShown.Set(true)
		}
		if first {
			slideX.Jump(x)
			slideY.Jump(y)
			slideW.Jump(box.W)
			first = false
			return
		}
		if slideX.Target() != x {
			slideX.Set(x)
		}
		if slideY.Target() != y {
			slideY.Set(y)
		}
		if slideW.Target() != box.W {
			slideW.Set(box.W)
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
