package icons

import "github.com/egoist/mygo/ui"

var Info = strokeIcon(`<circle cx="12" cy="12" r="10"/><path d="M12 16v-4"/><path d="M12 8h.01"/>`)

func InfoIcon() *ui.SVG { return Info }
