package tray

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/tools/vocab/locales"
)

// Props are the actions the quick-add form exposes to the tray view.
type Props struct {
	OnAdd func(string)
}

// View renders the quick-add form.
func View(p Props) func() {
	return func() {
		m := components.Messages()
		toolMessages := locales.In(components.CurrentLocale())
		term := ui.NewSignal("")
		submit := func() {
			value := strings.TrimSpace(term.Peek())
			if value == "" || p.OnAdd == nil {
				return
			}
			p.OnAdd(value)
		}

		components.Panel(func() {
			components.Row(components.Layout{
				FillWidth: true,
				GapPX:     7,
			}, func() {
				components.Icon(components.NotebookPenIcon(), 24)
				components.Text(toolMessages.VocabTitle(), components.TextHeading)
			})
			components.Row(components.Layout{
				FillWidth: true,
				GapPX:     8,
			}, func() {
				components.Column(components.Layout{
					FillWidth: true,
					Grow:      true,
				}, func() {
					components.TextInput(components.TextInputProps{
						Value:       term,
						Label:       m.QuickAddLabel(),
						Placeholder: m.QuickAddPlaceholder(),
						OnSubmit:    submit,
					})
				})
				components.Button(components.ButtonProps{
					Label:   m.QuickAddSubmit(),
					Variant: components.ButtonPrimary,
					Disabled: func() bool {
						return strings.TrimSpace(term.Get()) == ""
					},
					OnClick: submit,
				})
			})
		})
	}
}
