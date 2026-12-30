package shell

import (
	"github.com/egoist/mygo"

	trayview "my-tools/internal/views/tray"
)

// EnableTray adds the app's tray icon and wires its left and right clicks.
func (s *Shell) EnableTray(icon []byte) error {
	if s.tray.icon != nil {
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
	s.tray.icon = tray
	tray.OnClick(s.showMain)
	tray.OnRightClick(s.toggleTrayView)
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) {
		s.destroyTray()
	})
	return nil
}

func (s *Shell) toggleTrayView() {
	if s.tray.flyout != nil {
		s.closeTray()
		return
	}
	if s.tray.icon == nil {
		return
	}
	panel := mygo.NewFlyout(trayview.FlyoutOptions(s.tray.icon, trayview.Actions{
		OnOpenApp: func() {
			s.closeTray()
			s.showMain()
		},
		OnQuit: func() {
			s.closeTray()
			s.requestQuit()
		},
		OnViewUpdateError: s.showUpdateError,
		Sections:          trayview.Sections(s.core.registry.Enabled(), s.core.host),
		Update:            s.core.update,
	}))
	s.tray.flyout = panel
	panel.OnClosed(func() {
		if s.tray.flyout == panel {
			s.tray.flyout = nil
		}
	})
}

func (s *Shell) closeTray() {
	panel := s.tray.flyout
	if panel == nil {
		return
	}
	s.tray.flyout = nil
	panel.Close()
}

func (s *Shell) destroyTray() {
	s.closeTray()
	if s.tray.icon != nil {
		s.tray.icon.Destroy()
		s.tray.icon = nil
	}
}
