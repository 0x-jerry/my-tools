package icons

import "github.com/egoist/mygo/ui"

var namedIcons = map[string]*ui.SVG{
	"book":         Book,
	"certificate":  Certificate,
	"component":    Component,
	"database":     Database,
	"document":     Document,
	"grid":         Grid,
	"home":         Home,
	"notebook-pen": NotebookPen,
	"scroll-text":  ScrollText,
	"settings":     Settings,
}

// ByName resolves a tool-owned icon key, falling back to the grid icon.
func ByName(name string) *ui.SVG {
	if icon, ok := namedIcons[name]; ok {
		return icon
	}
	return Grid
}
