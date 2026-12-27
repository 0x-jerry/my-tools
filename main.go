package main

import (
	"context"
	"database/sql"
	_ "embed"
	"log"
	"net/http"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/audio"
	"my-tools/internal/data"
	"my-tools/internal/dictionary"
	"my-tools/internal/logging"
	"my-tools/internal/settings"
	"my-tools/internal/shell"
	"my-tools/internal/tool"
	"my-tools/internal/tools"
)

//go:embed resources/icon.png
var trayIcon []byte

func newToolRegistry() (*tool.Registry, error) {
	return tool.NewRegistry(tools.All()...)
}

func newDictionaryRegistry(client *http.Client) (*dictionary.Registry, error) {
	return dictionary.NewRegistry(
		dictionary.NewFreeDictionary(client),
		dictionary.NewHwxnetZH(client),
		dictionary.NewQianpZH(client),
	)
}

func main() {
	mygo.Use(updater.Plugin)

	stopLogging := func() {}
	if dir, pathErr := mygo.App.Path(mygo.PathLogs); pathErr != nil {
		log.Printf("logging disabled: %v", pathErr)
	} else if stop, logErr := logging.Setup(dir); logErr != nil {
		log.Printf("logging disabled: %v", logErr)
	} else {
		stopLogging = stop
		defer stopLogging()
	}
	log.Printf("%s %s starting", mygo.App.Name(), mygo.App.Version())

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
	shell.ApplyTheme(prefs.Theme)
	settingsCtrl := settings.NewController(settingsStore, prefs)

	registry, err := newToolRegistry()
	if err != nil {
		log.Fatal(err)
	}
	dictClient := &http.Client{}
	dictRegistry, err := newDictionaryRegistry(dictClient)
	if err != nil {
		log.Fatal(err)
	}

	var database *data.Database
	mygo.App.WhenReady(func() {
		env := tool.Env{
			Ctx:        context.Background(),
			Dictionary: dictRegistry,
			Audio:      audio.NewPlayer(),
		}
		if userDataErr != nil {
			env.DB = func(context.Context) (*sql.DB, error) {
				return nil, userDataErr
			}
		} else {
			env.DataDir = userDataDir
			database = data.NewDatabase(filepath.Join(userDataDir, "my-tools.db"))
			env.DB = database.Get
		}
		appShell := shell.New(registry, env, settingsCtrl, shell.ApplyTheme)
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:          "My Tools",
			Width:          1200,
			Height:         820,
			MinWidth:       1200,
			MinHeight:      700,
			StateKey:       "main",
			TitleBarStyle:  mygo.TitleBarHidden,
			TitleBarHeight: 40,
			Content:        ui.View(appShell.View()),
		})
		appShell.AttachWindow(win)
		if err := appShell.EnableTray(trayIcon); err != nil {
			log.Printf("tray: %v", err)
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
	if database != nil {
		if err := database.Close(); err != nil {
			log.Printf("close database: %v", err)
		}
	}
	if err := registry.Close(); err != nil {
		log.Printf("close tools: %v", err)
	}
	dictClient.CloseIdleConnections()
	log.Printf("%s stopped", mygo.App.Name())
}
