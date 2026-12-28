package shell

import (
	"context"
	"log"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	appsettings "my-tools/internal/controller/settings"
	"my-tools/internal/tool"
	shellview "my-tools/internal/views/shell"
)

// ConfirmFunc asks the user a yes/no question. It is replaceable in tests.
type ConfirmFunc = tool.ConfirmHandler

// Shell owns the window frame, router and page switching.
type Shell struct {
	registry *tool.Registry
	env      tool.Env
	host     shellHost
	confirm  ConfirmFunc
	router   *ui.Router
	settings *appsettings.Controller

	confirmOpen   *ui.Signal[bool]
	confirmReq    tool.ConfirmRequest
	confirmAction func()
	confirmCancel func()
	pendingTools  []pendingTool

	window        mainWindow
	windowFactory func() mainWindow
	postMain      func(func())
	tray          *mygo.Tray
	trayWindow    *mygo.Window
	quit          func()
	quitApproved  bool
	hooksAdded    bool
	keepAlive     bool

	lifeMu       sync.Mutex
	started      bool
	closed       bool
	stops        []func()
	copyText     func(string) error
	openExternal func(string) error
	data         DataService
	pickExport   func() (string, error)
	pickImport   func() (string, error)
	relaunch     func()
}

// New creates the shell with the given tool registry and environment.
func New(registry *tool.Registry, env tool.Env, settingsCtrl *appsettings.Controller, applySettings func(appsettings.Preferences)) *Shell {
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
		copyText: func(text string) error {
			return mygo.Clipboard.Write(transfer.TextData(text))
		},
		openExternal: mygo.Shell.OpenExternal,
		relaunch:     func() { mygo.App.Relaunch() },
		postMain:     func(fn func()) { go mygo.RunOnMain(fn) },
	}
	s.host = shellHost{shell: s}
	s.env.Host = s.host
	if registry != nil {
		for _, def := range registry.List() {
			_ = registry.SetEnabled(def.ID, !settingsCtrl.ToolDisabled(def.ID))
		}
	}
	if applySettings != nil {
		settingsCtrl.Watch(func() { applySettings(settingsCtrl.Preferences()) })
	}
	s.confirm = s.showConfirm
	s.router = ui.NewRouter("/")
	s.router.Transition = ui.PageFade
	return s
}

// View returns the window's view function.
func (s *Shell) View() func() {
	view := shellview.View(shellview.Props{
		Registry:        s.registry,
		Settings:        s.settings,
		Router:          s.router,
		Host:            s.host,
		ConfirmOpen:     s.confirmOpen,
		ConfirmRequest:  func() tool.ConfirmRequest { return s.confirmReq },
		OnConfirm:       s.confirmed,
		OnConfirmClosed: s.confirmClosed,
		LoadTool:        s.LoadTool,
		ExportData:      s.exportData,
		ImportData:      s.importData,
		Relaunch:        s.relaunch,
	})
	return func() {
		ui.Watch(s.router.Path, func(_, prev string) {
			if id, ok := toolIDFromLocation(prev); ok {
				s.ReleaseTool(id)
			}
		})
		view()
	}
}

// LoadTool opens the tool and logs failures for the page to show.
func (s *Shell) LoadTool(id string) (tool.Controller, error) {
	ctrl, err := s.registry.Load(s.env.Ctx, id, s.env)
	if err != nil {
		log.Printf("tool %s: open failed: %v", id, err)
	}
	return ctrl, err
}

func (s *Shell) showConfirm(req tool.ConfirmRequest, onConfirm func()) {
	s.showConfirmAction(req, onConfirm, nil)
}

func (s *Shell) showConfirmAction(req tool.ConfirmRequest, onConfirm, onCancel func()) bool {
	if s.confirmOpen.Peek() {
		return false
	}
	s.confirmReq = req
	s.confirmAction = onConfirm
	s.confirmCancel = onCancel
	s.confirmOpen.Set(true)
	return true
}

func (s *Shell) confirmed() {
	action := s.confirmAction
	s.confirmAction = nil
	s.confirmCancel = nil
	if action != nil {
		action()
	}
}
