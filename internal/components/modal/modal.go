package modal

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/button"
	"my-tools/internal/components/icons"
	"my-tools/internal/components/language"
	"my-tools/internal/components/text"
	"my-tools/internal/components/theme"
)

// DialogProps describes a titled modal dialog with cancel and confirm actions.
type DialogProps struct {
	Open         *ui.Signal[bool]
	Title        func() string
	Description  func() string
	CancelLabel  string
	ConfirmLabel string
	Width        float32
	OnCancel     func()
	OnConfirm    func()
	Fixed        func()
	Children     func()
}

// Dialog renders a themed modal dialog while Open is true.
func Dialog(p DialogProps) {
	ui.Dialog(p.Open, func(panel ui.Element) {
		t := theme.T()
		title := p.Title()
		width := p.Width
		if width <= 0 {
			width = 520
		}
		panel.Label(title).Style(style.Of(
			style.Width(width),
			style.Padding(0),
			style.Gap(0),
			style.Background(style.Palette.Surface),
			style.BorderWidth(1),
			style.BorderColor(style.Palette.Border),
			style.Radius(t.Radius+4),
			style.Overflow(style.Clip),
			theme.PopupShadow(),
		))

		cancel := func() {
			if p.OnCancel != nil {
				p.OnCancel()
			}
			p.Open.Set(false)
		}

		ui.Row().Style(style.Of(
			style.Width(style.Fill),
			style.Padding(18, 22, 14, 22),
			style.Gap(12),
			style.Align(style.Start),
		)).Children(func() {
			ui.Column().Style(style.Of(
				style.Grow(1),
				style.MinWidth(0),
				style.Gap(2),
			)).Children(func() {
				text.Text(title, text.TextHeading).Style(style.Of(style.FontWeight(style.Semibold)))
				if p.Description != nil {
					if description := p.Description(); description != "" {
						text.Text(description, text.TextMuted)
					}
				}
			})
			button.IconButton(button.IconButtonProps{
				Label:   language.M().DialogClose(),
				Icon:    icons.X,
				Size:    30,
				OnClick: cancel,
			})
		})

		ui.Column().Style(style.Of(
			style.Width(style.Fill),
			style.Padding(0, 22, 18, 22),
			style.Gap(14),
		)).Children(func() {
			if p.Fixed != nil {
				p.Fixed()
			}
			ui.ScrollView().Style(style.Of(
				style.Width(style.Fill),
				style.MaxHeight(420),
			)).Children(func() {
				ui.Column().Style(style.Of(
					style.Width(style.Fill),
					style.Gap(14),
				)).Children(func() {
					if p.Children != nil {
						p.Children()
					}
				})
			})
		})

		ui.Row().Style(style.Of(
			style.Width(style.Fill),
			style.Padding(12, 22, 12, 22),
			style.Gap(8),
			style.Align(style.Center),
			style.Justify(style.End),
			style.BorderWidth(1, 0, 0, 0),
			style.BorderColor(theme.BorderSoft()),
		)).Children(func() {
			if p.CancelLabel != "" {
				button.Button(button.ButtonProps{
					Label:   p.CancelLabel,
					Variant: button.ButtonSecondary,
					OnClick: cancel,
				})
			}
			button.Button(button.ButtonProps{
				Label:   p.ConfirmLabel,
				Variant: button.ButtonPrimary,
				OnClick: func() {
					if p.OnConfirm != nil {
						p.OnConfirm()
					}
					p.Open.Set(false)
				},
			})
		})
	})
}
