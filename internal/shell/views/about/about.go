package about

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
)

var checkForUpdates = updater.CheckForUpdates

var openLogFolder = func() {
	dir, err := mygo.App.Path(mygo.PathLogs)
	if err != nil {
		log.Printf("about: resolve log directory: %v", err)
		return
	}
	if err := mygo.Shell.OpenPath(dir); err != nil {
		log.Printf("about: open log directory: %v", err)
	}
}

const appIdentifier = "app.mytools.desktop"

// About renders the about page with the running app's version and actions.
func About() {
	Page(PageProps{
		Version:         mygo.App.Version(),
		Identifier:      appIdentifier,
		OnCheckUpdates:  func() { checkForUpdates() },
		OnOpenLogFolder: func() { openLogFolder() },
	})
}
