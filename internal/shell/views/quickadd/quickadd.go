package quickadd

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
)

// Props are the actions the quick-add panel exposes to the window layer.
type Props struct {
	OnOpenApp func()
	OnAdd     func(string)
	OnQuit    func()
}

// View builds the quick-add flyout content.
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

		components.FlyoutSurface(func() {
			components.Row(components.Layout{
				FillWidth: true,
				Between:   true,
				GapPX:     8,
			}, func() {
				components.Brand("My Tools")
				components.Button(components.ButtonProps{
					Label:   "打开应用",
					Variant: components.ButtonGhost,
					OnClick: p.OnOpenApp,
				})
			})
			components.Panel(func() {
				components.Row(components.Layout{
					FillWidth: true,
					GapPX:     7,
				}, func() {
					components.Icon(components.BookIcon(), 24)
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
			components.Spacer()
			components.Row(components.Layout{
				FillWidth: true,
				Between:   true,
			}, func() {
				components.Spacer()
				components.Button(components.ButtonProps{
					Label:   "退出",
					Variant: components.ButtonGhost,
					OnClick: p.OnQuit,
				})
			})
		})
	}
}
