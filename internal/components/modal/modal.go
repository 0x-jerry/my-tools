package modal

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/button"
	"my-tools/internal/components/text"
	"my-tools/internal/components/theme"
)

// DialogProps describes a titled modal dialog with cancel and confirm actions.
type DialogProps struct {
	Open         *ui.Signal[bool]
	Title        func() string
	CancelLabel  string
	ConfirmLabel string
	OnCancel     func()
	OnConfirm    func()
	Children     func()
}

// Dialog renders a themed modal dialog while Open is true.
func Dialog(p DialogProps) {
	ui.Dialog(p.Open, func(panel ui.Element) {
		t := theme.T()
		title := p.Title()
		panel.Label(title).Style(style.Of(
			style.Width(520),
			style.Background(style.Palette.Surface),
			style.BorderWidth(1),
			style.BorderColor(style.Palette.Border),
			style.Radius(t.Radius+2),
			style.Overflow(style.Clip),
			theme.PopupShadow(),
		))

		ui.Row().Style(style.Of(
			style.Width(style.Fill),
			style.Height(52),
			style.PaddingX(22),
			style.Align(style.Center),
		)).Children(func() {
			text.Text(title, text.TextHeading)
		})

		ui.Column().Style(style.Of(
			style.Width(style.Fill),
			style.Padding(18, 22, 18, 22),
			style.Gap(12),
		)).Children(func() {
			if p.Children != nil {
				p.Children()
			}
		})

		ui.Row().Style(style.Of(
			style.Width(style.Fill),
			style.Padding(12, 22, 12, 22),
			style.Gap(8),
			style.Justify(style.End),
		)).Children(func() {
			button.Button(button.ButtonProps{
				Label:   p.CancelLabel,
				Variant: button.ButtonSecondary,
				OnClick: func() {
					if p.OnCancel != nil {
						p.OnCancel()
					}
					p.Open.Set(false)
				},
			})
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
