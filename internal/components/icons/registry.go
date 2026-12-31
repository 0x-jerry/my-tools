package icons

import (
	"sort"

	"github.com/egoist/mygo/ui"
)

var namedIcons = map[string]*ui.SVG{
	"arrow-down":          ArrowDown,
	"arrow-down-to-line":  ArrowDownToLine,
	"arrow-left":          ArrowLeft,
	"arrow-right":         ArrowRight,
	"arrow-right-left":    ArrowRightLeft,
	"arrow-up":            ArrowUp,
	"book":                Book,
	"calendar":            Calendar,
	"certificate":         Certificate,
	"chat":                Chat,
	"check":               Check,
	"chevron-down":        ChevronDown,
	"chevron-left":        ChevronLeft,
	"chevron-right":       ChevronRight,
	"chevrons-right":      ChevronsRight,
	"component":           Component,
	"copy":                Copy,
	"copy-check":          CopyCheck,
	"database":            Database,
	"document":            Document,
	"external-link":       ExternalLink,
	"eye":                 Eye,
	"eye-off":             EyeOff,
	"grid":                Grid,
	"home":                Home,
	"keyboard":            Keyboard,
	"info":                Info,
	"languages":           Languages,
	"layout-grid-circles": LayoutGridCircles,
	"link":                Link,
	"loader-circle":       LoaderCircle,
	"message-square-more": MessageSquareMore,
	"mic":                 Mic,
	"move-right":          MoveRight,
	"notebook-pen":        NotebookPen,
	"open-in-window":      OpenInWindow,
	"pencil":              Pencil,
	"pin":                 Pin,
	"pin-off":             PinOff,
	"plus":                Plus,
	"power":               Power,
	"rotate":              Rotate,
	"scan-text":           ScanText,
	"scroll-text":         ScrollText,
	"search":              Search,
	"send":                Send,
	"settings":            Settings,
	"sparkles":            Sparkles,
	"square-pen":          SquarePen,
	"stop":                Stop,
	"text-cursor":         TextCursor,
	"toolbar":             Toolbar,
	"trash":               Trash,
	"video":               Video,
	"volume":              Volume,
	"x":                   X,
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
	"toolbar",
	"calendar",
	"volume",
	"video",
	"mic",
	"keyboard",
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

// IconNames lists all registered icon names for pickers, with curated icons first.
func IconNames() []string {
	names := append([]string(nil), userIconOrder...)
	seen := make(map[string]bool, len(userIconOrder))
	for _, name := range userIconOrder {
		seen[name] = true
	}
	var rest []string
	for name := range namedIcons {
		if !seen[name] {
			rest = append(rest, name)
		}
	}
	sort.Strings(rest)
	return append(names, rest...)
}
