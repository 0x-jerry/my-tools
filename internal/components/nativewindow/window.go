package nativewindow

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
)

// Rect is a screen rectangle in DIPs.
type Rect struct {
	X, Y, Width, Height int
}

// Display is a monitor in DIPs.
type Display struct {
	ID   int64
	Work Rect
}

// Options describes a native window created for a tool surface.
type Options struct {
	Title             string
	Width, Height     int
	Hidden            bool
	CornerRadius      int
	Panel             bool
	Frameless         bool
	Transparent       bool
	AlwaysOnTop       bool
	SkipTaskbar       bool
	DisableFocus      bool
	IgnoreMouseEvents bool
	// DisableMove also rejects programmatic SetPosition calls.
	DisableMove       bool
	DisableResize     bool
	DisableMinimize   bool
	DisableMaximize   bool
	DisableClose      bool
	DisableFullScreen bool
	DisableShadow     bool
}

// ManagedWindow is the minimal window operation set used by floating window managers.
type ManagedWindow interface {
	Show()
	ShowInactive()
	Hide()
	Destroy()
	IsVisible() bool
	SetAlwaysOnTop(bool)
	SetPosition(x, y int)
	SetContentSize(width, height int)
	Invalidate()
	OnClose(fn func())
	OnBlur(fn func())
}

// Window wraps a MyGo window with the operation subset shared by tool surfaces.
type Window struct {
	win *mygo.Window
}

func NewWindow(opts Options, content func()) *Window {
	win := mygo.NewWindow(mygo.WindowOptions{
		Title:             opts.Title,
		Width:             opts.Width,
		Height:            opts.Height,
		Hidden:            opts.Hidden,
		CornerRadius:      opts.CornerRadius,
		Panel:             opts.Panel,
		Frameless:         opts.Frameless,
		Transparent:       opts.Transparent,
		AlwaysOnTop:       opts.AlwaysOnTop,
		SkipTaskbar:       opts.SkipTaskbar,
		DisableFocus:      opts.DisableFocus,
		IgnoreMouseEvents: opts.IgnoreMouseEvents,
		DisableMove:       opts.DisableMove,
		DisableResize:     opts.DisableResize,
		DisableMinimize:   opts.DisableMinimize,
		DisableMaximize:   opts.DisableMaximize,
		DisableClose:      opts.DisableClose,
		DisableFullScreen: opts.DisableFullScreen,
		DisableShadow:     opts.DisableShadow,
		Content: ui.View(func() {
			components.Install(ui.Current())
			content()
		}),
	})
	return &Window{win: win}
}

func Post(fn func()) {
	if fn != nil {
		mygo.RunOnMain(fn)
	}
}

func Cursor() (x, y int) {
	p := mygo.Screen.CursorScreenPoint()
	return p.X, p.Y
}

func WorkAreaAt(x, y int) Rect {
	area := mygo.Screen.DisplayNearestPoint(mygo.Point{X: x, Y: y}).WorkArea
	return Rect{X: area.X, Y: area.Y, Width: area.Width, Height: area.Height}
}

func Displays() []Display {
	displays := mygo.Screen.Displays()
	out := make([]Display, 0, len(displays))
	for _, d := range displays {
		out = append(out, Display{
			ID:   d.ID,
			Work: Rect{X: d.WorkArea.X, Y: d.WorkArea.Y, Width: d.WorkArea.Width, Height: d.WorkArea.Height},
		})
	}
	return out
}

func (w *Window) Show()                  { w.win.Show() }
func (w *Window) ShowInactive()          { w.win.ShowInactive() }
func (w *Window) Hide()                  { w.win.Hide() }
func (w *Window) Close()                 { w.win.Close() }
func (w *Window) Destroy()               { w.win.Destroy() }
func (w *Window) IsVisible() bool        { return w.win.IsVisible() }
func (w *Window) Invalidate()            { w.win.Invalidate() }
func (w *Window) SetAlwaysOnTop(on bool) { w.win.SetAlwaysOnTop(on) }
func (w *Window) SetPosition(x, y int)   { w.win.SetPosition(x, y) }
func (w *Window) SetContentSize(width, height int) {
	w.win.SetContentSize(width, height)
}
func (w *Window) SetBounds(x, y, width, height int) {
	w.win.SetBounds(mygo.Rectangle{X: x, Y: y, Width: width, Height: height})
}
func (w *Window) SetInputRegion(rects []mygo.Rectangle) { w.win.SetInputRegion(rects) }
func (w *Window) Bounds() mygo.Rectangle                { return w.win.Bounds() }
func (w *Window) OnBlur(fn func())                      { w.win.OnBlur(fn) }
func (w *Window) OnClose(fn func()) {
	w.win.OnClose(func(e *mygo.CloseEvent) {
		if e.Quitting {
			return
		}
		e.PreventDefault()
		if fn != nil {
			fn()
		}
	})
}

func OnDisplaysChanged(fn func()) func() {
	return mygo.Screen.OnDisplaysChanged(fn)
}

func WorkAreaAtCursor() Rect {
	x, y := Cursor()
	return WorkAreaAt(x, y)
}
