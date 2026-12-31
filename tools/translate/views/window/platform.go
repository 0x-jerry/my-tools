package window

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools/translate/locales"
)

type Rect struct {
	X, Y, Width, Height int
}

type Window interface {
	ShowInactive()
	Hide()
	SetPosition(x, y int)
	SetAlwaysOnTop(bool)
	Destroy()
	OnClose(fn func())
	OnBlur(fn func())
}

type Platform interface {
	Post(fn func())
	NewWindow(content func()) Window
	Cursor() (x, y int)
	WorkArea(x, y int) Rect
}

type mygoPlatform struct{}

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

func (mygoPlatform) NewWindow(content func()) Window {
	win := mygo.NewWindow(mygo.WindowOptions{
		Title:           locales.In(components.CurrentLocale()).TranslateFloatingTitle(),
		Width:           WindowWidth,
		Height:          WindowHeight,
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

func (w *mygoWindow) ShowInactive()          { w.win.ShowInactive() }
func (w *mygoWindow) Hide()                  { w.win.Hide() }
func (w *mygoWindow) SetPosition(x, y int)   { w.win.SetPosition(x, y) }
func (w *mygoWindow) SetAlwaysOnTop(on bool) { w.win.SetAlwaysOnTop(on) }
func (w *mygoWindow) Destroy()               { w.win.Destroy() }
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
