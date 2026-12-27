package quickadd

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
)

// Props are the actions the quick-add form exposes to the tray view.
type Props struct {
	OnAdd func(string)
}

// View renders the quick-add form.
func View(p Props) func() {
	return func() {
		components.Install(ui.Current())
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
				components.Text("生词本", components.TextHeading)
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
						Label:       "快捷新增词条",
						Placeholder: "请输入生词",
						OnSubmit:    submit,
					})
				})
				components.Button(components.ButtonProps{
					Label:   "添加",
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
