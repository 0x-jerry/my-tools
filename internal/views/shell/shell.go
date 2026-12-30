package shell

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	appsettings "my-tools/internal/controller/settings"
	"my-tools/internal/controller/update"
	"my-tools/internal/tool"
)

// Props describes what the shell view renders and forwards to the controller.
type Props struct {
	App     AppProps
	Tools   ToolsProps
	Confirm ConfirmProps
	Data    DataProps
	Startup *StartupProps
	Update  *update.Controller
}

type AppProps struct {
	Registry *tool.Registry
	Settings *appsettings.Controller
	Router   *ui.Router
}

type ToolsProps struct {
	Host tool.Host
	Load func(id string) (tool.Controller, error)
}

type ConfirmProps struct {
	Open      *ui.Signal[bool]
	Request   func() tool.ConfirmRequest
	OnConfirm func()
	OnClosed  func()
}

type DataProps struct {
	Export   func(string) (string, error)
	Import   func(string) (func(), error)
	Relaunch func()
}

type StartupProps struct {
	Enabled func() bool
	Set     func(bool) error
}

// View renders the main window frame, pages, and confirm dialog.
func View(p Props) func() {
	components.SelectLanguage(string(p.App.Settings.Language()))
	return func() {
		c := ui.Current()
		components.Install(c)
		ui.Watch(p.Confirm.Open.Get, func(open, prev bool) {
			if prev && !open && p.Confirm.OnClosed != nil {
				ui.Current().Post(p.Confirm.OnClosed)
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
						p.App.Router.View(func(r *ui.Route) {
							page(p, r)
						})
					})
				})
			})
			components.ConfirmDialog(components.ConfirmDialogProps{
				Open: p.Confirm.Open,
				Request: func() components.ConfirmRequest {
					req := p.Confirm.Request()
					return components.ConfirmRequest{
						Title:        req.Title,
						Message:      req.Message,
						ConfirmLabel: req.ConfirmLabel,
						Danger:       req.Danger,
					}
				},
				OnConfirm: func() {
					if p.Confirm.OnConfirm != nil {
						p.Confirm.OnConfirm()
					}
				},
			})
		})
	}
}
