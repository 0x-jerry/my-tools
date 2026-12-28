package shell

import (
	"github.com/egoist/mygo"

	"my-tools/internal/tool"
)

type mainWindow interface {
	Show()
	Hide()
	Focus()
	IsMinimized() bool
	Restore()
	Destroy()
	OnClose(func(*mygo.CloseEvent)) func()
	OnClosed(func()) func()
}

// SetWindowFactory registers the factory used to rebuild the main window after
// close-to-tray destroyed it.
func (s *Shell) SetWindowFactory(fn func() *mygo.Window) {
	if fn == nil {
		s.windowFactory = nil
		return
	}
	s.windowFactory = func() mainWindow {
		w := fn()
		if w == nil {
			return nil
		}
		return w
	}
}

// AttachWindow registers the main window's close and quit handling.
func (s *Shell) AttachWindow(w *mygo.Window) {
	if w == nil {
		return
	}
	if !s.keepAlive {
		s.keepAlive = true
		mygo.App.OnWindowAllClosed(func() {})
	}
	s.attachMainWindow(w)
}

func (s *Shell) attachMainWindow(w mainWindow) {
	if w == nil {
		return
	}
	s.window = w
	w.OnClose(s.OnWindowClose)
	w.OnClosed(func() {
		if s.window == w {
			s.window = nil
		}
	})
	if !s.hooksAdded {
		s.hooksAdded = true
		mygo.App.OnBeforeQuit(s.OnBeforeQuit)
		mygo.App.OnQuitCanceled(s.onQuitCanceled)
	}
}

func (s *Shell) ensureMainWindow() mainWindow {
	if s.window != nil {
		return s.window
	}
	if s.windowFactory == nil {
		return nil
	}
	w := s.windowFactory()
	if w == nil {
		return nil
	}
	s.attachMainWindow(w)
	return s.window
}

// OnWindowClose hides to the tray and destroys the window. Without a tray
// closing follows the normal quit path instead.
func (s *Shell) OnWindowClose(ev *mygo.CloseEvent) {
	if ev == nil || ev.Quitting {
		return
	}
	ev.PreventDefault()
	if s.window == nil {
		return
	}
	if s.tray == nil {
		s.requestQuit()
		return
	}
	w := s.window
	w.Hide()
	s.postMain(func() { s.destroyMainWindow(w) })
}

func (s *Shell) destroyMainWindow(w mainWindow) {
	if s.window != w {
		return
	}
	s.window = nil
	w.Destroy()
	s.releaseIdleTools()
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
	s.confirm(tool.ConfirmRequest{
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
	w := s.ensureMainWindow()
	if w == nil {
		return
	}
	if w.IsMinimized() {
		w.Restore()
	}
	w.Show()
	w.Focus()
}

func (s *Shell) dialogParent() *mygo.Window {
	w, _ := s.window.(*mygo.Window)
	return w
}
