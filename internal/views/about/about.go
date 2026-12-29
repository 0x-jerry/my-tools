package about

import (
	"log"

	"github.com/egoist/mygo"

	updatecontroller "my-tools/internal/controller/update"
)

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

// About renders the about page with the running app's version and actions.
func About(updates *updatecontroller.Controller) {
	Page(PageProps{
		Version:         mygo.App.Version(),
		Update:          updates,
		OnOpenLogFolder: func() { openLogFolder() },
	})
}
