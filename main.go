package main

import (
	"context"
	"database/sql"
	_ "embed"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/audio"
	"my-tools/internal/backup"
	"my-tools/internal/controller/settings"
	"my-tools/internal/controller/shell"
	"my-tools/internal/database"
	"my-tools/internal/desktop"
	"my-tools/internal/logging"
	"my-tools/internal/tool"
	"my-tools/internal/views/appearance"
	"my-tools/tools"
)

//go:embed resources/icon.png
var trayIcon []byte

func newToolRegistry() (*tool.Registry, error) {
	return tool.NewRegistry(tools.All()...)
}

func main() {
	desktop.DetachConsole(os.Args[1:])
	stopLogging := func() {}
	if dir, pathErr := mygo.App.Path(mygo.PathLogs); pathErr != nil {
		log.Printf("logging disabled: %v", pathErr)
	} else if stop, logErr := logging.Setup(dir); logErr != nil {
		log.Printf("logging disabled: %v", logErr)
	} else {
		stopLogging = stop
	}
	if desktop.IsNativeMessaging(os.Args[1:]) {
		registry, err := newToolRegistry()
		if err != nil {
			log.Printf("native messaging: %v", err)
			stopLogging()
			os.Exit(1)
		}
		code := desktop.RunNativeMessaging(registry)
		stopLogging()
		os.Exit(code)
	}
	defer stopLogging()
	log.Printf("%s %s starting", mygo.App.Name(), mygo.App.Version())
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	links := &pendingLinks{}
	mygo.App.OnOpenURL(links.open)
	mygo.App.OnSecondInstance(func([]string, string) { links.secondInstance() })

	userDataDir, userDataErr := mygo.App.Path(mygo.PathUserData)
	if userDataErr != nil {
		log.Printf("user data unavailable: %v", userDataErr)
	}
	settingsStore := settings.NewStore(userDataDir)
	prefs, err := settingsStore.Load()
	if err != nil {
		log.Printf("settings: %v", err)
		prefs = settings.DefaultPreferences()
	}
	appearance.ApplyTheme(prefs)
	appearance.ApplyLanguage(prefs)
	if prefs.Language == "" || prefs.Language == settings.LanguageSystem {
		mygo.App.SetLocale("")
	} else {
		mygo.App.SetLocale(string(prefs.Language))
	}
	settingsCtrl := settings.NewController(settingsStore, prefs)
	updates := shell.NewUpdateController(prefs.UpdateFrequency.Duration())

	registry, err := newToolRegistry()
	if err != nil {
		log.Fatal(err)
	}
	var appDB *database.Database
	var appShell *shell.Shell
	var dataService *backup.Service
	mygo.App.WhenReady(func() {
		env := tool.Env{
			Ctx:      context.Background(),
			Audio:    audio.NewPlayer(),
			Settings: settingsCtrl,
		}
		if userDataErr != nil {
			env.DB = func(context.Context) (*sql.DB, error) {
				return nil, userDataErr
			}
		} else {
			env.DataDir = userDataDir
			appDB = database.NewDatabase(filepath.Join(userDataDir, "my-tools.db"))
			env.DB = appDB.Get
			dataService = backup.New(userDataDir, appDB, func() ([]byte, error) {
				return settings.MarshalPreferences(settingsCtrl.Preferences())
			}, settings.ValidatePreferences)
		}
		appShell = shell.New(registry, env, settingsCtrl, func(prefs settings.Preferences) {
			appearance.ApplyTheme(prefs)
			appearance.ApplyLanguage(prefs)
		})
		appShell.SetUpdate(updates)
		appShell.SetOpenAtLogin(mygo.App.OpenAtLogin, mygo.App.SetOpenAtLogin)
		if dataService != nil {
			appShell.SetDataService(dataService)
		}
		newMainWindow := func(hidden bool) *mygo.Window {
			return mygo.NewWindow(mygo.WindowOptions{
				Title:          "My Tools",
				Width:          1200,
				Height:         820,
				MinWidth:       1200,
				MinHeight:      700,
				StateKey:       "main",
				TitleBarStyle:  mygo.TitleBarHidden,
				TitleBarHeight: 40,
				Hidden:         hidden,
				Content:        ui.View(appShell.View()),
			})
		}
		appShell.SetWindowFactory(func() *mygo.Window { return newMainWindow(true) })
		win := newMainWindow(false)
		appShell.AttachWindow(win)
		if err := mygo.App.RegisterURLScheme("mytools"); err != nil {
			log.Printf("register URL scheme: %v", err)
		}
		if err := appShell.EnableTray(trayIcon); err != nil {
			log.Printf("tray: %v", err)
		}
		appShell.Start()
		updates.Start(context.Background())
		links.attach(appShell)
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
	updates.Close()
	if appShell != nil {
		if err := appShell.Close(); err != nil {
			log.Printf("close tools: %v", err)
		}
	} else if err := registry.Close(); err != nil {
		log.Printf("close tools: %v", err)
	}
	if appDB != nil {
		if err := appDB.Close(); err != nil {
			log.Printf("close database: %v", err)
		}
	}
	if dataService != nil {
		if err := dataService.ApplyImport(); err != nil {
			log.Printf("import data: %v", err)
		}
		dataService.DiscardImport()
	}
	log.Printf("%s stopped", mygo.App.Name())
}

type pendingLinks struct {
	mu       sync.Mutex
	shell    *shell.Shell
	link     string
	hasLink  bool
	activate bool
}

func redactedLink(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return "invalid"
	}
	return u.Scheme + "://" + u.Host + u.Path
}

func (p *pendingLinks) open(raw string) {
	log.Printf("deep link: %s", redactedLink(raw))
	p.mu.Lock()
	p.link = raw
	p.hasLink = true
	p.mu.Unlock()
	mygo.App.WhenReady(p.flush)
}

func (p *pendingLinks) secondInstance() {
	p.mu.Lock()
	p.activate = true
	p.mu.Unlock()
	mygo.App.WhenReady(p.flush)
}

func (p *pendingLinks) attach(s *shell.Shell) {
	p.mu.Lock()
	p.shell = s
	p.mu.Unlock()
	p.flush()
}

func (p *pendingLinks) flush() {
	p.mu.Lock()
	s := p.shell
	if s == nil {
		p.mu.Unlock()
		return
	}
	activate := p.activate
	p.activate = false
	link := p.link
	hasLink := p.hasLink
	p.link = ""
	p.hasLink = false
	p.mu.Unlock()

	if activate {
		s.Activate()
	}
	if hasLink {
		s.OpenLink(link)
	}
}
