package floatingwindow

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
)

type Rect struct {
	X, Y, Width, Height int
}

type Options struct {
	Title         func() string
	Width, Height int
}

type Window interface {
	Show()
	Hide()
	Destroy()
	IsVisible() bool
	SetAlwaysOnTop(bool)
	SetPosition(x, y int)
	OnClose(fn func())
	OnBlur(fn func())
}

type Platform interface {
	Post(fn func())
	NewWindow(opts Options, content func()) Window
	Cursor() (x, y int)
	WorkArea(x, y int) Rect
}

type mygoPlatform struct{}

func DefaultPlatform() Platform { return mygoPlatform{} }

func (mygoPlatform) Post(fn func()) {
	if fn != nil {
		mygo.RunOnMain(fn)
	}
}

func (mygoPlatform) Cursor() (int, int) {
	p := mygo.Screen.CursorScreenPoint()
	return p.X, p.Y
}

func (mygoPlatform) WorkArea(x, y int) Rect {
	area := mygo.Screen.DisplayNearestPoint(mygo.Point{X: x, Y: y}).WorkArea
	return Rect{X: area.X, Y: area.Y, Width: area.Width, Height: area.Height}
}

func (mygoPlatform) NewWindow(opts Options, content func()) Window {
	title := ""
	if opts.Title != nil {
		title = opts.Title()
	}
	win := mygo.NewWindow(mygo.WindowOptions{
		Title:           title,
		Width:           opts.Width,
		Height:          opts.Height,
		Hidden:          true,
		Frameless:       true,
		SkipTaskbar:     true,
		DisableResize:   true,
		DisableMinimize: true,
		DisableMaximize: true,
		Content: ui.View(func() {
			components.Install(ui.Current())
			content()
		}),
	})
	return &mygoWindow{win: win}
}

type mygoWindow struct {
	win *mygo.Window
}

func (w *mygoWindow) Show()                  { w.win.Show() }
func (w *mygoWindow) Hide()                  { w.win.Hide() }
func (w *mygoWindow) Destroy()               { w.win.Destroy() }
func (w *mygoWindow) IsVisible() bool        { return w.win.IsVisible() }
func (w *mygoWindow) SetAlwaysOnTop(on bool) { w.win.SetAlwaysOnTop(on) }
func (w *mygoWindow) SetPosition(x, y int)   { w.win.SetPosition(x, y) }
func (w *mygoWindow) OnBlur(fn func())       { w.win.OnBlur(fn) }
func (w *mygoWindow) OnClose(fn func()) {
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
