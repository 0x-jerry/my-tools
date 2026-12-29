package overlay

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
)

// Rect is a screen rectangle in DIPs.
type Rect struct {
	X      int
	Y      int
	Width  int
	Height int
}

// Window is the floating overlay window surface.
type Window interface {
	ShowInactive()
	Destroy()
	SetContentSize(width, height int)
	SetPosition(x, y int)
	Invalidate()
}

// Platform abstracts the UI thread and display used by the overlay.
type Platform interface {
	Post(fn func())
	NewWindow(content func()) Window
	WorkArea() Rect
}

type mygoPlatform struct{}

func (mygoPlatform) Post(fn func()) { mygo.RunOnMain(fn) }

func (mygoPlatform) WorkArea() Rect {
	display := mygo.Screen.DisplayNearestPoint(mygo.Screen.CursorScreenPoint())
	area := display.WorkArea
	return Rect{X: area.X, Y: area.Y, Width: area.Width, Height: area.Height}
}

func (mygoPlatform) NewWindow(content func()) Window {
	win := mygo.NewWindow(mygo.WindowOptions{
		Title:             "My Tools Voice Input",
		Width:             overlayCompactWidth,
		Height:            64,
		Hidden:            true,
		CornerRadius:      14,
		Panel:             true,
		Frameless:         true,
		Transparent:       true,
		AlwaysOnTop:       true,
		SkipTaskbar:       true,
		DisableFocus:      true,
		IgnoreMouseEvents: true,
		DisableResize:     true,
		// DisableMove would also reject programmatic SetPosition.
		DisableMinimize:   true,
		DisableMaximize:   true,
		DisableClose:      true,
		DisableFullScreen: true,
		DisableShadow:     true,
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

func (w *mygoWindow) ShowInactive()               { w.win.ShowInactive() }
func (w *mygoWindow) Destroy()                    { w.win.Destroy() }
func (w *mygoWindow) SetContentSize(width, h int) { w.win.SetContentSize(width, h) }
func (w *mygoWindow) SetPosition(x, y int)        { w.win.SetPosition(x, y) }
func (w *mygoWindow) Invalidate()                 { w.win.Invalidate() }
