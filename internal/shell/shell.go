package shell

import (
	"context"
	"net/url"
	"strings"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/tool"
)

// ConfirmFunc asks the user a yes/no question. It is replaceable in tests.
type ConfirmFunc = func(title, message string) bool

// Shell owns the window frame, router and page switching.
type Shell struct {
	registry *tool.Registry
	env      tool.Env
	confirm  ConfirmFunc
	router   *ui.Router

	mu     sync.Mutex
	opened map[string]tool.Controller
}

// New creates the shell with the given tool registry and environment.
func New(registry *tool.Registry, env tool.Env, confirm ConfirmFunc) *Shell {
	if env.Ctx == nil {
		env.Ctx = context.Background()
	}
	if confirm == nil {
		confirm = NativeConfirm
	}
	s := &Shell{
		registry: registry,
		env:      env,
		confirm:  confirm,
		opened:   make(map[string]tool.Controller),
	}
	s.router = ui.NewRouter("/")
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
	if s.dirtyAt(s.router.Path()) && !s.confirm("关闭应用", "有未保存的修改，确定关闭吗？") {
		ev.PreventDefault()
	}
}

// SessionEnding reports whether the OS is forcing the session closed. The
// CloseEvent does not expose this directly, so callers only guard normal
// closes; see CloseEvent.Quitting.
func (s *Shell) beforeNavigate(ev ui.NavigationEvent) bool {
	if !s.dirtyAt(ev.From) {
		return true
	}
	return s.confirm("离开工具", "有未保存的修改，确定离开吗？")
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

// NativeConfirm shows a native Yes/No dialog. It returns true only when the
// user chooses the confirm button.
func NativeConfirm(title, message string) bool {
	res, err := mygo.Dialog.Message(mygo.MessageOptions{
		Type:          mygo.MessageQuestion,
		Title:         title,
		Message:       message,
		Buttons:       []string{"取消", "确定"},
		DefaultButton: 1,
		CancelButton:  0,
	})
	return err == nil && res.Button == 1
}
