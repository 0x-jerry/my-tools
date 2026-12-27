package icons

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func strokeIcon(body string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">` + body + `</svg>`))
}

var (
	Home         = strokeIcon(`<path d="M4 10.5 12 4l8 6.5V19a1 1 0 0 1-1 1h-4.5v-5.5h-5V20H5a1 1 0 0 1-1-1v-8.5Z"/>`)
	Book         = strokeIcon(`<path d="M5 4.5h11a2 2 0 0 1 2 2v13H7a2 2 0 0 1-2-2v-13Z"/><path d="M5 16.5h13M9 8.5h5"/>`)
	Search       = strokeIcon(`<circle cx="11" cy="11" r="6.5"/><path d="m16.2 16.2 4.1 4.1"/>`)
	Plus         = strokeIcon(`<path d="M12 5v14M5 12h14"/>`)
	Calendar     = strokeIcon(`<rect x="3.5" y="5" width="17" height="15" rx="2.5"/><path d="M8 3.5V6M16 3.5V6M3.5 9.5h17"/>`)
	ChevronDown  = strokeIcon(`<path d="m6 9 6 6 6-6"/>`)
	ChevronLeft  = strokeIcon(`<path d="m14.5 6-6 6 6 6"/>`)
	ChevronRight = strokeIcon(`<path d="m9.5 6 6 6-6 6"/>`)
	X            = strokeIcon(`<path d="m6.5 6.5 11 11M17.5 6.5l-11 11"/>`)
	Sparkles     = strokeIcon(`<path d="M12 3.5 13.8 9l5.5 1.8-5.5 1.8L12 18l-1.8-5.4L4.7 10.8 10.2 9 12 3.5Z"/>`)
	Volume       = strokeIcon(`<path d="M4 10v4h3l4 3.5v-11L7 10H4Z"/><path d="M15 9.5a4 4 0 0 1 0 5"/><path d="M17.5 7a7.5 7.5 0 0 1 0 10"/>`)
	Trash        = strokeIcon(`<path d="M4 7h16M9 7V5a1 1 0 0 1 1-1h4a1 1 0 0 1 1 1v2M6.5 7l.8 12a1 1 0 0 0 1 .9h7.4a1 1 0 0 0 1-.9l.8-12M10 11v5M14 11v5"/>`)
	Rotate       = strokeIcon(`<path d="M4 12a8 8 0 1 0 2.4-5.7L4 8.5"/><path d="M4 4v4.5h4.5"/>`)
	Check        = strokeIcon(`<path d="m5 12.5 4.5 4.5L19 7"/>`)
	ArrowRight   = strokeIcon(`<path d="M5 12h13M13 7l5 5-5 5"/>`)
	ArrowLeft    = strokeIcon(`<path d="M19 12H6M11 7l-5 5 5 5"/>`)
	Info         = strokeIcon(`<circle cx="12" cy="12" r="8.5"/><path d="M12 11v5M12 8h.01"/>`)
	Grid         = strokeIcon(`<rect x="4" y="4" width="6.5" height="6.5" rx="1"/><rect x="13.5" y="4" width="6.5" height="6.5" rx="1"/><rect x="4" y="13.5" width="6.5" height="6.5" rx="1"/><rect x="13.5" y="13.5" width="6.5" height="6.5" rx="1"/>`)
	Document     = strokeIcon(`<path d="M7 3.5h6l4 4V20a1 1 0 0 1-1 1H7a1 1 0 0 1-1-1V4.5a1 1 0 0 1 1-1Z"/><path d="M13 3.5V8h4M9 12h6M9 15.5h6"/>`)
	Settings     = strokeIcon(`<path d="M4 7h9M19 7h1M4 17h2M10 17h10"/><circle cx="16" cy="7" r="2"/><circle cx="8" cy="17" r="2"/>`)
	Database     = strokeIcon(`<ellipse cx="12" cy="6" rx="7" ry="3"/><path d="M5 6v6c0 1.7 3.1 3 7 3s7-1.3 7-3V6M5 12v6c0 1.7 3.1 3 7 3s7-1.3 7-3v-6"/>`)
)

// HomeIcon returns the sidebar home icon.
func HomeIcon() *ui.SVG { return Home }

func BookIcon() *ui.SVG { return Book }

func GridIcon() *ui.SVG { return Grid }

func InfoIcon() *ui.SVG { return Info }

func DocumentIcon() *ui.SVG { return Document }

func SettingsIcon() *ui.SVG { return Settings }

func DatabaseIcon() *ui.SVG { return Database }

func PlusIcon() *ui.SVG { return Plus }

func TrashIcon() *ui.SVG { return Trash }

func RotateIcon() *ui.SVG { return Rotate }

func ChevronLeftIcon() *ui.SVG { return ChevronLeft }

func ChevronRightIcon() *ui.SVG { return ChevronRight }

var AppIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1024 1024" width="1024" height="1024">
  <rect x="72" y="72" width="880" height="880" rx="210" fill="#FFFFFF" />
  <path d="M372 404V352c0-52 42-94 94-94h92c52 0 94 42 94 94v52" fill="none" stroke="#111111" stroke-width="58" stroke-linecap="round" stroke-linejoin="round" />
  <rect x="220" y="388" width="584" height="360" rx="88" fill="#111111" />
  <rect x="220" y="552" width="584" height="36" fill="#FFFFFF" />
  <rect x="462" y="530" width="100" height="80" rx="28" fill="#FFFFFF" />
  <rect x="486" y="552" width="52" height="36" rx="16" fill="#111111" />
</svg>`))

func IconElement(svg *ui.SVG, size float32) ui.Element {
	return ui.Icon(svg).Style(style.Of(style.Width(size), style.Height(size)))
}
