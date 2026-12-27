package shell

import (
	"context"
	"net/url"
	"strings"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	appsettings "my-tools/internal/settings"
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
	settings *appsettings.Controller

	confirmOpen   *ui.Signal[bool]
	confirmReq    components.ConfirmRequest
	confirmAction func()
	skipPrompt    bool

	window       *mygo.Window
	tray         *mygo.Tray
	quickAdd     *mygo.Window
	quit         func()
	quitApproved bool
	hooksAdded   bool

	mu     sync.Mutex
	opened map[string]tool.Controller
}

// New creates the shell with the given tool registry and environment.
func New(registry *tool.Registry, env tool.Env, settingsCtrl *appsettings.Controller, applyTheme func(appsettings.Theme)) *Shell {
	if env.Ctx == nil {
		env.Ctx = context.Background()
	}
	if settingsCtrl == nil {
		settingsCtrl = appsettings.NewController(appsettings.NewStore(""), appsettings.DefaultPreferences())
	}
	s := &Shell{
		registry:    registry,
		env:         env,
		settings:    settingsCtrl,
		confirmOpen: ui.NewSignal(false),
		opened:      make(map[string]tool.Controller),
		quit:        mygo.App.Quit,
	}
	if applyTheme != nil {
		settingsCtrl.Watch(func() { applyTheme(settingsCtrl.Theme()) })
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
