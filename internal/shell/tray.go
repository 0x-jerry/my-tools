package shell

import (
	"errors"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	trayview "my-tools/internal/shell/views/tray"
)

func (s *Shell) view() {
	c := ui.Current()
	components.Install(c)
	ui.Watch(s.confirmOpen.Get, func(open, prev bool) {
		if prev && !open {
			ui.Current().Post(s.confirmClosed)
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
				s.sidebar()
				components.Column(components.Layout{
					FillWidth:  true,
					FillHeight: true,
					GapPX:      0,
				}, func() {
					s.router.View(func(r *ui.Route) {
						s.page(r)
					})
				})
			})
		})
		components.ConfirmDialog(components.ConfirmDialogProps{
			Open:    s.confirmOpen,
			Request: func() components.ConfirmRequest { return s.confirmReq },
			OnConfirm: func() {
				s.confirmed()
			},
		})
	})
}

// EnableTray adds the app's tray icon and wires its left and right clicks.
func (s *Shell) EnableTray(icon []byte) error {
	if s.window == nil {
		return errors.New("tray requires the main window")
	}
	if s.tray != nil {
		return nil
	}
	tray, err := mygo.NewTray(mygo.TrayOptions{
		ID:      "main",
		Icon:    icon,
		ToolTip: "My Tools",
	})
	if err != nil {
		return err
	}
	s.tray = tray
	tray.OnClick(s.showMain)
	tray.OnRightClick(s.toggleTrayView)
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) {
		s.destroyTray()
	})
	return nil
}

func (s *Shell) toggleTrayView() {
	if s.trayWindow != nil {
		s.closeTray()
		return
	}
	if s.tray == nil {
		return
	}
	var sections []trayview.Section
	for _, def := range s.registry.Enabled() {
		if def.TrayView == nil {
			continue
		}
		sections = append(sections, trayview.Section{ID: def.ID, View: def.TrayView(s.host)})
	}
	panel := mygo.NewFlyout(trayview.FlyoutOptions(s.tray, trayview.Actions{
		OnOpenApp: func() {
			s.closeTray()
			s.showMain()
		},
		OnQuit: func() {
			s.closeTray()
			s.requestQuit()
		},
		Sections: sections,
	}))
	s.trayWindow = panel
	panel.OnClosed(func() {
		if s.trayWindow == panel {
			s.trayWindow = nil
		}
	})
}

func (s *Shell) closeTray() {
	panel := s.trayWindow
	if panel == nil {
		return
	}
	s.trayWindow = nil
	panel.Close()
}

func (s *Shell) destroyTray() {
	s.closeTray()
	if s.tray != nil {
		s.tray.Destroy()
		s.tray = nil
	}
}
