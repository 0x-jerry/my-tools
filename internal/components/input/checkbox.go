package input

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/icons"
	"my-tools/internal/components/theme"
)

// CheckboxProps describes a labelled check box bound to a bool signal.
type CheckboxProps struct {
	Checked   *ui.Signal[bool]
	Label     string
	HideLabel bool
	OnChange  func()
}

func checkboxBox(checked *ui.Signal[bool]) ui.Element {
	target := func() float32 {
		if checked.Get() {
			return 1
		}
		return 0
	}
	scale := ui.AnimateTo(target, ui.Animation{Spring: ui.SpringOptions{Duration: 220 * time.Millisecond, Bounce: 0.2}})
	opacity := ui.AnimateTo(target, ui.Animation{Duration: 120 * time.Millisecond, Ease: ui.EaseOut})
	box := ui.Box().Style(style.Of(
		style.Width(16),
		style.Height(16),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.BorderWidth(1),
		style.BorderColor(func() style.Color {
			if checked.Get() {
				return style.Palette.Accent
			}
			return style.Palette.BorderStrong
		}),
		style.Background(func() style.Color {
			if checked.Get() {
				return style.Palette.Accent
			}
			return style.Palette.Surface
		}),
		style.Radius(3),
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut},
			Colors:    true,
		}),
	))
	box.Children(func() {
		ui.Icon(icons.Check).Style(style.Of(
			style.Width(11),
			style.Height(11),
			style.TextColor(style.Palette.AccentText),
			ui.LivePose(ui.AnimatedPose{Scale: scale}),
			ui.LiveOpacity(opacity),
		))
	})
	return box
}

// Checkbox renders a themed check box.
func Checkbox(p CheckboxProps) ui.Element {
	t := theme.T()
	el := ui.CheckboxBase(p.Checked).Label(p.Label).Style(style.Of(
		style.Direction(style.Horizontal),
		style.Align(style.Center),
		style.FontSize(theme.TextSize(12.5)),
		style.TextColor(style.Palette.Text),
		style.Gap(8),
		style.Cursor(style.CursorPointer),
		style.Radius(t.Radius-1),
	))
	if p.OnChange != nil {
		el = el.OnChange(p.OnChange)
	}
	el.Children(func() {
		checkboxBox(p.Checked)
		if p.Label != "" && !p.HideLabel {
			ui.Text(p.Label).Style(style.Of(
				style.FontSize(theme.TextSize(12.5)),
				style.TextColor(style.Palette.Text),
			))
		}
	})
	return el
}

// CheckCardProps describes a bordered checkbox card with a detail label.
type CheckCardProps struct {
	Checked        *ui.Signal[bool]
	Label          string
	DetailChildren func()
	DetailBelow    bool
}

// CheckCard renders a selectable bordered card.
func CheckCard(p CheckCardProps) ui.Element {
	t := theme.T()
	attrs := []style.Attr{
		style.MinWidth(240),
		style.Grow(1),
		style.Padding(10, 12, 10, 12),
		style.Background(theme.SurfaceTint()),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Radius(t.Radius),
		style.Cursor(style.CursorPointer),
		style.Hover(style.BorderColor(style.Palette.Accent)),
	}
	if p.DetailBelow {
		attrs = append(attrs, style.Direction(style.Vertical), style.Align(style.Start), style.Gap(6))
	} else {
		attrs = append(attrs, style.Direction(style.Horizontal), style.Align(style.Center), style.Gap(8))
	}
	card := ui.CheckboxBase(p.Checked).Label(p.Label).Style(style.Of(attrs...))
	card.Children(func() {
		if p.DetailBelow {
			ui.Row().Style(style.Of(
				style.Width(style.Fill),
				style.Align(style.Center),
				style.Gap(8),
			)).Children(func() {
				checkboxBox(p.Checked)
				ui.Text(p.Label).Style(style.Of(
					style.Grow(1),
					style.FontSize(theme.TextSize(12.5)),
					style.TextColor(style.Palette.Text),
				))
			})
			if p.DetailChildren != nil {
				ui.Column().Style(style.Of(style.Width(style.Fill))).Children(p.DetailChildren)
			}
			return
		}
		checkboxBox(p.Checked)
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
