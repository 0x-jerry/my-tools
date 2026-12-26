package shell

import (
	"context"
	"net/url"
	"strings"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/tool"
)

// ConfirmFunc asks the user a yes/no question. It is replaceable in tests.
type ConfirmFunc = components.ConfirmHandler

// Shell owns the window frame, router and page switching.
type Shell struct {
	registry *tool.Registry
	env      tool.Env
	confirm  ConfirmFunc
	router   *ui.Router

	confirmOpen   *ui.Signal[bool]
	confirmReq    components.ConfirmRequest
	confirmAction func()
	skipPrompt    bool
	allowClose    bool

	mu     sync.Mutex
	opened map[string]tool.Controller
}

// New creates the shell with the given tool registry and environment.
func New(registry *tool.Registry, env tool.Env) *Shell {
	if env.Ctx == nil {
		env.Ctx = context.Background()
	}
	s := &Shell{
		registry:    registry,
		env:         env,
		confirmOpen: ui.NewSignal(false),
		opened:      make(map[string]tool.Controller),
	}
	s.confirm = s.showConfirm
	s.router = ui.NewRouter("/")
	s.router.Transition = ui.PageFade
	s.router.BeforeNavigate = s.beforeNavigate
	return s
}

// View returns the window's view function.
func (s *Shell) View() func() {
	return s.view
}

// AttachWindow registers the close guard on a window.
func (s *Shell) AttachWindow(w *mygo.Window) {
	if w == nil {
		return
	}
	w.OnClose(s.OnWindowClose)
}

// OnWindowClose prevents closing when the active tool has unsaved changes
// and the user declines to discard them.
func (s *Shell) OnWindowClose(ev *mygo.CloseEvent) {
	if ev == nil {
		return
	}
	approved := s.allowClose
	s.allowClose = false
	if approved || !s.dirtyAt(s.router.Path()) {
		return
	}
	ev.PreventDefault()
	s.confirm(components.ConfirmRequest{
		Title:   "关闭应用",
		Message: "有未保存的修改，确定关闭吗？",
	}, func() {
		s.allowClose = true
		if ev.Window != nil {
			ev.Window.Close()
		}
	})
}

// SessionEnding reports whether the OS is forcing the session closed. The
// CloseEvent does not expose this directly, so callers only guard normal
// closes; see CloseEvent.Quitting.
func (s *Shell) beforeNavigate(ev ui.NavigationEvent) bool {
	if s.skipPrompt {
		return true
	}
	if !s.dirtyAt(ev.From) {
		return true
	}
	s.confirm(components.ConfirmRequest{
		Title:   "离开工具",
		Message: "有未保存的修改，确定离开吗？",
	}, func() {
		s.skipPrompt = true
		defer func() { s.skipPrompt = false }()
		switch ev.Kind {
		case ui.NavigateReplace:
			s.router.Replace(ev.To)
		case ui.NavigateBack:
			s.router.Go(-1)
		case ui.NavigateForward:
			s.router.Go(1)
		default:
			s.router.Push(ev.To)
		}
	})
	return false
}

func (s *Shell) showConfirm(req components.ConfirmRequest, onConfirm func()) {
	if s.confirmOpen.Peek() {
		return
	}
	s.confirmReq = req
	s.confirmAction = onConfirm
	s.confirmOpen.Set(true)
}

func (s *Shell) confirmed() {
	action := s.confirmAction
	s.confirmAction = nil
	if action != nil {
		action()
	}
}

func (s *Shell) dirtyAt(location string) bool {
	id, ok := toolIDFromLocation(location)
	if !ok {
		return false
	}
	s.mu.Lock()
	ctrl := s.opened[id]
	s.mu.Unlock()
	return ctrl != nil && ctrl.Dirty()
}

func toolIDFromLocation(location string) (string, bool) {
	path := location
	if i := strings.IndexByte(path, '?'); i >= 0 {
		path = path[:i]
	}
	const prefix = "/tools/"
	if !strings.HasPrefix(path, prefix) {
		return "", false
	}
	rest := strings.TrimPrefix(path, prefix)
	if rest == "" || strings.Contains(rest, "/") {
		return "", false
	}
	id, err := url.PathUnescape(rest)
	if err != nil {
		return "", false
	}
	return id, true
}
