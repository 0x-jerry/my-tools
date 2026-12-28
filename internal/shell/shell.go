package shell

import (
	"context"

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
	host     shellHost
	confirm  ConfirmFunc
	router   *ui.Router
	settings *appsettings.Controller

	confirmOpen   *ui.Signal[bool]
	confirmReq    components.ConfirmRequest
	confirmAction func()
	pendingTools  []pendingTool

	window       *mygo.Window
	tray         *mygo.Tray
	trayWindow   *mygo.Window
	quit         func()
	quitApproved bool
	hooksAdded   bool
}

// New creates the shell with the given tool registry and environment.
func New(registry *tool.Registry, env tool.Env, settingsCtrl *appsettings.Controller, applyTheme func(appsettings.Preferences)) *Shell {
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
		quit:        mygo.App.Quit,
	}
	s.host = shellHost{shell: s}
	s.env.Host = s.host
	if registry != nil {
		for _, def := range registry.List() {
			_ = registry.SetEnabled(def.ID, !settingsCtrl.ToolDisabled(def.ID))
		}
	}
	components.SelectLanguage(string(settingsCtrl.Language()))
	settingsCtrl.Watch(func() {
		components.SelectLanguage(string(settingsCtrl.Language()))
		if applyTheme != nil {
			applyTheme(settingsCtrl.Preferences())
		}
	})
	s.confirm = s.showConfirm
	s.router = ui.NewRouter("/")
	s.router.Transition = ui.PageFade
	return s
}

// View returns the window's view function.
func (s *Shell) View() func() {
	return s.view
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
