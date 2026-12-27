package shell

import (
	"errors"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/shell/views/quickadd"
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
	tray.OnRightClick(s.toggleQuickAdd)
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) {
		s.destroyTray()
	})
	return nil
}

func (s *Shell) toggleQuickAdd() {
	if s.quickAdd != nil {
		s.closeQuickAdd()
		return
	}
	if s.tray == nil {
		return
	}
	panel := mygo.NewFlyout(mygo.FlyoutOptions{
		Tray:      s.tray,
		Placement: mygo.PlacementBottom,
		Gap:       4,
		Width:     320,
		Height:    220,
		Focusable: true,
		Shadow:    true,
		Content: ui.View(quickadd.View(quickadd.Props{
			OnOpenApp: func() {
				s.closeQuickAdd()
				s.showMain()
			},
			OnAdd: func(term string) {
				s.closeQuickAdd()
				s.openVocabDraft(term)
			},
			OnQuit: func() {
				s.closeQuickAdd()
				s.requestQuit()
			},
		})),
	})
	s.quickAdd = panel
	panel.OnClosed(func() {
		if s.quickAdd == panel {
			s.quickAdd = nil
		}
	})
}

func (s *Shell) closeQuickAdd() {
	panel := s.quickAdd
	if panel == nil {
		return
	}
	s.quickAdd = nil
	panel.Close()
}

func (s *Shell) destroyTray() {
	s.closeQuickAdd()
	if s.tray != nil {
		s.tray.Destroy()
		s.tray = nil
	}
}
