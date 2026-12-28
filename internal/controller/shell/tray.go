package shell

import (
	"errors"

	"github.com/egoist/mygo"

	trayview "my-tools/internal/views/tray"
)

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
	panel := mygo.NewFlyout(trayview.FlyoutOptions(s.tray, trayview.Actions{
		OnOpenApp: func() {
			s.closeTray()
			s.showMain()
		},
		OnQuit: func() {
			s.closeTray()
			s.requestQuit()
		},
		Sections: trayview.Sections(s.registry.Enabled(), s.host),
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
