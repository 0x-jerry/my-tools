package confirm

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/button"
	"my-tools/internal/components/language"
	"my-tools/internal/components/text"
	"my-tools/internal/components/theme"
)

// Request describes one confirmation prompt.
type Request struct {
	Title        string
	Message      string
	ConfirmLabel string
	Danger       bool
}

// Handler asks for confirmation and runs onConfirm when accepted.
type Handler func(Request, func())

// DialogProps describes a themed confirmation dialog bound to Open.
type DialogProps struct {
	Open      *ui.Signal[bool]
	Request   func() Request
	OnConfirm func()
}

// Dialog renders a themed modal confirmation prompt while Open is true.
func Dialog(p DialogProps) {
	ui.Dialog(p.Open, func(panel ui.Element) {
		req := p.Request()
		t := theme.T()
		panel.Label(req.Title).Style(style.Of(
			style.Width(380),
			style.Padding(18, 20, 16, 20),
			style.Gap(9),
			style.Background(style.Palette.Surface),
			style.BorderWidth(1),
			style.BorderColor(style.Palette.Border),
			style.Radius(t.Radius+2),
			theme.PopupShadow(),
		))

		ui.Text(req.Title).Style(text.Style(t, text.TextHeading))
		if req.Message != "" {
			text.Text(req.Message, text.TextMuted)
		}

		confirmLabel := req.ConfirmLabel
		if confirmLabel == "" {
			confirmLabel = language.M().ConfirmOk()
		}
		variant := button.ButtonPrimary
		if req.Danger {
			variant = button.ButtonDanger
		}
		ui.Row().Style(style.Of(
			style.Width(style.Fill),
			style.Justify(style.End),
			style.Gap(8),
			style.PaddingTop(6),
		)).Children(func() {
			button.Button(button.ButtonProps{
				Label:   language.M().ConfirmCancel(),
				Variant: button.ButtonSecondary,
				OnClick: func() { p.Open.Set(false) },
			})
			button.Button(button.ButtonProps{
				Label:   confirmLabel,
				Variant: variant,
				OnClick: func() {
					p.Open.Set(false)
					if p.OnConfirm != nil {
						p.OnConfirm()
					}
				},
			})
		})
	})
}
