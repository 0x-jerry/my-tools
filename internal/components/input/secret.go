package input

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/button"
	"my-tools/internal/components/icons"
	"my-tools/internal/components/theme"
)

type SecretInputProps struct {
	Value       *ui.Signal[string]
	Visible     *ui.Signal[bool]
	Label       string
	ToggleLabel string
	Placeholder string
	Disabled    func() bool
	OnChange    func()
	OnSubmit    func()
}

func SecretInput(p SecretInputProps) ui.Element {
	t := theme.T()
	visible := p.Visible
	if visible == nil {
		visible = ui.NewSignal(false)
	}
	el := ui.TextInput(p.Value).Placeholder(p.Placeholder).Password(func() bool { return !visible.Get() })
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
	out = out.Style(inputStyle(t))
	return ui.Row().Style(style.Of(style.Width(style.Fill), style.Gap(6), style.Align(style.Center))).Children(func() {
		out.Style(style.Of(style.Grow(1), style.MinWidth(0)))
		button.IconButton(button.IconButtonProps{
			Label: p.ToggleLabel,
			Icon:  icons.Eye,
			OnClick: func() {
				visible.Set(!visible.Peek())
			},
		})
	})
}
