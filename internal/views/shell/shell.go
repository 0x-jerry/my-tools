package shell

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	appsettings "my-tools/internal/controller/settings"
	"my-tools/internal/tool"
)

// Props describes what the shell view renders and forwards to the controller.
type Props struct {
	Registry        *tool.Registry
	Settings        *appsettings.Controller
	Router          *ui.Router
	Host            tool.Host
	ConfirmOpen     *ui.Signal[bool]
	ConfirmRequest  func() tool.ConfirmRequest
	OnConfirm       func()
	OnConfirmClosed func()
	LoadTool        func(id string) (tool.Controller, error)
	ExportData      func(string) (string, error)
	ImportData      func(string) (func(), error)
	Relaunch        func()
}

// View renders the main window frame, pages, and confirm dialog.
func View(p Props) func() {
	components.SelectLanguage(string(p.Settings.Language()))
	return func() {
		c := ui.Current()
		components.Install(c)
		ui.Watch(p.ConfirmOpen.Get, func(open, prev bool) {
			if prev && !open && p.OnConfirmClosed != nil {
				ui.Current().Post(p.OnConfirmClosed)
			}
		})
		ui.DynamicOn(components.SelectedLanguage, func(string) {
			components.Screen(func() {
				components.TitleBar(func() {
					components.Brand("My Tools")
				})
				components.Row(components.Layout{
					Fill:    true,
					Grow:    true,
					Stretch: true,
					GapPX:   0,
				}, func() {
					sidebar(p)
					components.Column(components.Layout{
						FillWidth:  true,
						FillHeight: true,
						GapPX:      0,
					}, func() {
						p.Router.View(func(r *ui.Route) {
							page(p, r)
						})
					})
				})
			})
			components.ConfirmDialog(components.ConfirmDialogProps{
				Open: p.ConfirmOpen,
				Request: func() components.ConfirmRequest {
					req := p.ConfirmRequest()
					return components.ConfirmRequest{
						Title:        req.Title,
						Message:      req.Message,
						ConfirmLabel: req.ConfirmLabel,
						Danger:       req.Danger,
					}
				},
				OnConfirm: func() {
					if p.OnConfirm != nil {
						p.OnConfirm()
					}
				},
			})
		})
	}
}
