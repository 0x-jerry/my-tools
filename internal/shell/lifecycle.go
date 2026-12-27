package shell

import (
	"github.com/egoist/mygo"

	"my-tools/internal/components"
)

// AttachWindow registers the main window's close and quit handling.
func (s *Shell) AttachWindow(w *mygo.Window) {
	if w == nil {
		return
	}
	s.window = w
	w.OnClose(s.OnWindowClose)
	if !s.hooksAdded {
		s.hooksAdded = true
		mygo.App.OnBeforeQuit(s.OnBeforeQuit)
		mygo.App.OnQuitCanceled(s.onQuitCanceled)
	}
}

// OnWindowClose hides the main window instead of exiting. Without a tray
// to bring it back, closing follows the normal quit path instead.
func (s *Shell) OnWindowClose(ev *mygo.CloseEvent) {
	if ev == nil || ev.Quitting {
		return
	}
	ev.PreventDefault()
	if s.window == nil {
		return
	}
	if s.tray != nil {
		s.window.Hide()
		return
	}
	s.requestQuit()
}

func (s *Shell) OnBeforeQuit(ev *mygo.QuitEvent) {
	if ev == nil || ev.SessionEnding || s.quitApproved {
		return
	}
	if !s.dirtyAt(s.router.Path()) {
		return
	}
	ev.PreventDefault()
	s.showMain()
	s.confirm(components.ConfirmRequest{
		Title:   "退出应用",
		Message: "有未保存的修改，确定退出吗？",
	}, func() {
		s.quitApproved = true
		s.requestQuit()
	})
}

func (s *Shell) onQuitCanceled() {
	s.quitApproved = false
}

func (s *Shell) requestQuit() {
	s.closeTray()
	if s.quit != nil {
		s.quit()
		return
	}
	mygo.App.Quit()
}

// Activate brings the main window back from the tray or minimized state.
func (s *Shell) Activate() {
	s.showMain()
}

func (s *Shell) showMain() {
	s.closeTray()
	w := s.window
	if w == nil {
		return
	}
	if w.IsMinimized() {
		w.Restore()
	}
	w.Show()
	w.Focus()
}
