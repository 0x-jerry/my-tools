package icons

import "github.com/egoist/mygo/ui"

var namedIcons = map[string]*ui.SVG{
	"arrow-down":     ArrowDown,
	"arrow-left":     ArrowLeft,
	"arrow-right":    ArrowRight,
	"arrow-up":       ArrowUp,
	"book":           Book,
	"calendar":       Calendar,
	"chat":           Chat,
	"eye":            Eye,
	"eye-off":        EyeOff,
	"certificate":    Certificate,
	"check":          Check,
	"component":      Component,
	"copy":           Copy,
	"database":       Database,
	"document":       Document,
	"external-link":  ExternalLink,
	"grid":           Grid,
	"home":           Home,
	"info":           Info,
	"link":           Link,
	"mic":            Mic,
	"open-in-window": OpenInWindow,
	"pin":            Pin,
	"pin-off":        PinOff,
	"send":           Send,
	"stop":           Stop,
	"notebook-pen":   NotebookPen,
	"plus":           Plus,
	"rotate":         Rotate,
	"scroll-text":    ScrollText,
	"search":         Search,
	"settings":       Settings,
	"sparkles":       Sparkles,
	"square-pen":     SquarePen,
	"text-cursor":    TextCursor,
	"trash":          Trash,
	"volume":         Volume,
	"x":              X,
}

var userIconOrder = []string{
	"book",
	"notebook-pen",
	"document",
	"link",
	"search",
	"sparkles",
	"copy",
	"square-pen",
	"text-cursor",
	"calendar",
	"volume",
	"mic",
	"settings",
	"grid",
}

// ByName resolves a tool-owned icon key, falling back to the grid icon.
func ByName(name string) *ui.SVG {
	if icon, ok := namedIcons[name]; ok {
		return icon
	}
	return Grid
}

// Has reports whether name resolves to a registered user-facing icon.
func Has(name string) bool {
	_, ok := namedIcons[name]
	return ok
}

// IconNames lists the user-facing icon names offered by pickers.
func IconNames() []string {
	return append([]string(nil), userIconOrder...)
}
