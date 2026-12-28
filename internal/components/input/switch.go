package input

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/theme"
)

// SwitchProps describes a labelled switch row.
type SwitchProps struct {
	Checked     *ui.Signal[bool]
	Label       string
	Description string
	HideText    bool
	Disabled    func() bool
	OnChange    func()
}

// Switch renders a switch with its label and optional description.
func Switch(p SwitchProps) ui.Element {
	width := style.Fill
	if p.HideText {
		width = style.MaxContent
	}
	return ui.Row().Style(style.Of(
		style.Width(width),
		style.Gap(12),
		style.Align(style.Center),
		style.Justify(style.SpaceBetween),
	)).Children(func() {
		if !p.HideText {
			ui.Column().Style(style.Of(style.Grow(1), style.MinWidth(0), style.Gap(2))).Children(func() {
				ui.Text(p.Label).Style(style.Of(
					style.FontSize(theme.TextSize(13)),
					style.TextColor(style.Palette.Text),
				))
				if p.Description != "" {
					ui.Text(p.Description).Style(style.Of(
						style.FontSize(theme.TextSize(11.5)),
						style.LineHeight(1.45),
						style.TextColor(style.Palette.TextMuted),
					))
				}
			})
		}
		control := ui.SwitchBase(p.Checked).Label(p.Label).Style(style.Of(
			style.Width(34),
			style.Height(20),
			style.PaddingX(3),
			style.Radius(10),
			style.Direction(style.Horizontal),
			style.Align(style.Center),
			style.Justify(func() style.Alignment {
				if p.Checked.Get() {
					return style.End
				}
				return style.Start
			}),
			style.Background(func() style.Color {
				if p.Checked.Get() {
					return style.Palette.Accent
				}
				return style.Palette.BorderStrong
			}),
			style.Cursor(style.CursorPointer),
			style.Disabled(style.Opacity(0.5)),
			ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut}, Colors: true}),
		))
		if p.Disabled != nil {
			control = control.Disabled(p.Disabled)
		}
		if p.OnChange != nil {
			control = control.OnChange(p.OnChange)
		}
		control.Children(func() {
			ui.Box().Style(style.Of(
				style.Width(14),
				style.Height(14),
				style.Radius(7),
				style.Background(style.Palette.AccentText),
			))
		})
	})
}
