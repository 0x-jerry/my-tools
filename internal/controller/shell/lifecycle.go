package shell

import (
	"github.com/egoist/mygo"

	"my-tools/internal/tool"
	"my-tools/locales"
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
		s.window.factory = nil
		return
	}
	s.window.factory = func() mainWindow {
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
	if !s.window.keepAlive {
		s.window.keepAlive = true
		mygo.App.OnWindowAllClosed(func() {})
	}
	s.attachMainWindow(w)
}

func (s *Shell) attachMainWindow(w mainWindow) {
	if w == nil {
		return
	}
	s.window.current = w
	w.OnClose(s.OnWindowClose)
	w.OnClosed(func() {
		if s.window.current == w {
			s.window.current = nil
		}
	})
	if !s.window.hooksAdded {
		s.window.hooksAdded = true
		mygo.App.OnBeforeQuit(s.OnBeforeQuit)
		mygo.App.OnQuitCanceled(s.onQuitCanceled)
	}
}

func (s *Shell) ensureMainWindow() mainWindow {
	if s.window.current != nil {
		return s.window.current
	}
	if s.window.factory == nil {
		return nil
	}
	w := s.window.factory()
	if w == nil {
		return nil
	}
	s.attachMainWindow(w)
	return s.window.current
}

// OnWindowClose hides to the tray and destroys the window. Without a tray
// closing follows the normal quit path instead.
func (s *Shell) OnWindowClose(ev *mygo.CloseEvent) {
	if ev == nil || ev.Quitting {
		return
	}
	ev.PreventDefault()
	if s.window.current == nil {
		return
	}
	if s.tray.icon == nil {
		s.requestQuit()
		return
	}
	w := s.window.current
	w.Hide()
	s.window.postMain(func() { s.destroyMainWindow(w) })
}

func (s *Shell) destroyMainWindow(w mainWindow) {
	if s.window.current != w {
		return
	}
	s.window.current = nil
	w.Destroy()
	s.releaseIdleTools()
}

func (s *Shell) OnBeforeQuit(ev *mygo.QuitEvent) {
	if ev == nil || ev.SessionEnding || s.life.quitApproved {
		return
	}
	if !s.dirtyAt(s.core.router.Path()) {
		return
	}
	ev.PreventDefault()
	s.showMain()
	s.confirm.handler(tool.ConfirmRequest{
		Title:   locales.QuitAppTitle(),
		Message: locales.QuitAppMessage(),
	}, func() {
		s.life.quitApproved = true
		s.requestQuit()
	})
}

func (s *Shell) onQuitCanceled() {
	s.life.quitApproved = false
}

func (s *Shell) requestQuit() {
	s.closeTray()
	if s.life.quit != nil {
		s.life.quit()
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
	w, _ := s.window.current.(*mygo.Window)
	return w
}
