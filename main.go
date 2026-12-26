package main

import (
	"context"
	"database/sql"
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
	"my-tools/internal/shell"
	"my-tools/internal/tool"
	"my-tools/internal/tools"
)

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
		if dir, pathErr := mygo.App.Path(mygo.PathUserData); pathErr != nil {
			env.DB = func(context.Context) (*sql.DB, error) {
				return nil, pathErr
			}
		} else {
			env.DataDir = dir
			database = data.NewDatabase(filepath.Join(dir, "my-tools.db"))
			env.DB = database.Get
		}
		appShell := shell.New(registry, env)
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
