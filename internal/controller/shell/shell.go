package shell

import (
	"context"
	"log"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	appsettings "my-tools/internal/controller/settings"
	"my-tools/internal/controller/update"
	"my-tools/internal/tool"
	shellview "my-tools/internal/views/shell"
)

// ConfirmFunc asks the user a yes/no question. It is replaceable in tests.
type ConfirmFunc = tool.ConfirmHandler

// Shell owns the window frame, router and page switching.
type Shell struct {
	core    coreState
	confirm confirmState
	window  windowState
	tray    trayState
	life    lifeState
	actions actionState
}

type coreState struct {
	registry *tool.Registry
	env      tool.Env
	host     shellHost
	router   *ui.Router
	settings *appsettings.Controller
	update   *update.Controller
}

type confirmState struct {
	handler ConfirmFunc
	open    *ui.Signal[bool]
	req     tool.ConfirmRequest
	action  func()
	cancel  func()
	pending []pendingTool
}

type windowState struct {
	current    mainWindow
	factory    func() mainWindow
	postMain   func(func())
	hooksAdded bool
	keepAlive  bool
}

type trayState struct {
	icon   *mygo.Tray
	flyout *mygo.Window
}

type lifeState struct {
	mu           sync.Mutex
	started      bool
	closed       bool
	stops        []func()
	quit         func()
	quitApproved bool
}

type actionState struct {
	copyText       func(string) error
	openExternal   func(string) error
	data           DataService
	pickExport     func() (string, error)
	pickImport     func() (string, error)
	relaunch       func()
	openAtLogin    func() bool
	setOpenAtLogin func(bool) error
}

// New creates the shell with the given tool registry and environment.
func New(registry *tool.Registry, env tool.Env, settingsCtrl *appsettings.Controller, applySettings func(appsettings.Preferences)) *Shell {
	if env.Ctx == nil {
		env.Ctx = context.Background()
	}
	if settingsCtrl == nil {
		settingsCtrl = appsettings.NewController(appsettings.NewStore(""), appsettings.DefaultPreferences())
	}
	if env.Settings == nil {
		env.Settings = settingsCtrl
	}
	s := &Shell{
		core: coreState{
			registry: registry,
			env:      env,
			settings: settingsCtrl,
		},
		confirm: confirmState{open: ui.NewSignal(false)},
		window: windowState{
			postMain: func(fn func()) { go mygo.RunOnMain(fn) },
		},
		life: lifeState{quit: mygo.App.Quit},
		actions: actionState{
			copyText: func(text string) error {
				return mygo.Clipboard.Write(transfer.TextData(text))
			},
			openExternal: mygo.Shell.OpenExternal,
			relaunch:     func() { mygo.App.Relaunch() },
		},
	}
	s.core.host = shellHost{shell: s}
	if registry != nil {
		for _, def := range registry.List() {
			_ = registry.SetEnabled(def.ID, !settingsCtrl.ToolDisabled(def.ID))
		}
	}
	if applySettings != nil {
		settingsCtrl.Watch(func() { applySettings(settingsCtrl.Preferences()) })
	}
	s.confirm.handler = s.showConfirm
	s.core.router = ui.NewRouter("/")
	s.core.router.Transition = ui.PageFade
	return s
}

func (s *Shell) SetUpdate(ctrl *update.Controller) {
	s.core.update = ctrl
}

// View returns the window's view function.
func (s *Shell) View() func() {
	view := shellview.View(shellview.Props{
		App: shellview.AppProps{
			Registry: s.core.registry,
			Settings: s.core.settings,
			Router:   s.core.router,
		},
		Tools: shellview.ToolsProps{
			Host: s.core.host,
			Load: s.LoadTool,
		},
		Confirm: shellview.ConfirmProps{
			Open:      s.confirm.open,
			Request:   func() tool.ConfirmRequest { return s.confirm.req },
			OnConfirm: s.confirmed,
			OnClosed:  s.confirmClosed,
		},
		Data: shellview.DataProps{
			Export:   s.exportData,
			Import:   s.importData,
			Relaunch: s.actions.relaunch,
		},
		Startup: s.startupProps(),
		Update:  s.core.update,
	})
	return func() {
		ui.Watch(s.core.router.Path, func(_, prev string) {
			if id, ok := toolIDFromLocation(prev); ok {
				s.ReleaseTool(id)
			}
		})
		view()
	}
}

// LoadTool opens the tool and logs failures for the page to show.
func (s *Shell) LoadTool(id string) (tool.Controller, error) {
	ctrl, err := s.core.registry.Load(s.core.env.Ctx, id, s.core.env)
	if err != nil {
		log.Printf("tool %s: open failed: %v", id, err)
	}
	return ctrl, err
}

func (s *Shell) showConfirm(req tool.ConfirmRequest, onConfirm func()) {
	s.showConfirmAction(req, onConfirm, nil)
}

func (s *Shell) showConfirmAction(req tool.ConfirmRequest, onConfirm, onCancel func()) bool {
	if s.confirm.open.Peek() {
		return false
	}
	s.confirm.req = req
	s.confirm.action = onConfirm
	s.confirm.cancel = onCancel
	s.confirm.open.Set(true)
	return true
}

func (s *Shell) confirmed() {
	action := s.confirm.action
	s.confirm.action = nil
	s.confirm.cancel = nil
	if action != nil {
		action()
	}
}

// SetOpenAtLogin connects the system launch-at-login setting to the settings page.
func (s *Shell) SetOpenAtLogin(read func() bool, write func(bool) error) {
	s.actions.openAtLogin = read
	s.actions.setOpenAtLogin = write
}

func (s *Shell) startupProps() *shellview.StartupProps {
	if s.actions.openAtLogin == nil && s.actions.setOpenAtLogin == nil {
		return nil
	}
	return &shellview.StartupProps{
		Enabled: s.actions.openAtLogin,
		Set:     s.actions.setOpenAtLogin,
	}
}
