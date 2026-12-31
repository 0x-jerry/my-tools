package overlay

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

// Window is one floating overlay window.
type Window interface {
	ShowInactive()
	Hide()
	Destroy()
	SetContentSize(width, height int)
	SetPosition(x, y int)
	Invalidate()
}

// Platform abstracts windows and screens used by the overlay.
type Platform interface {
	NewWindow(kind WindowKind, content func()) Window
	Displays() []Display
}

type mygoPlatform struct{}

func (mygoPlatform) Displays() []Display {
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

func (mygoPlatform) NewWindow(kind WindowKind, content func()) Window {
	opts := windowOptions(kind)
	opts.Content = ui.View(func() {
		components.Install(ui.Current())
		content()
	})
	win := mygo.NewWindow(opts)
	return &mygoWindow{win: win}
}

type mygoWindow struct {
	win *mygo.Window
}

func (w *mygoWindow) ShowInactive()               { w.win.ShowInactive() }
func (w *mygoWindow) Hide()                       { w.win.Hide() }
func (w *mygoWindow) Destroy()                    { w.win.Destroy() }
func (w *mygoWindow) SetContentSize(width, h int) { w.win.SetContentSize(width, h) }
func (w *mygoWindow) SetPosition(x, y int)        { w.win.SetPosition(x, y) }
func (w *mygoWindow) Invalidate()                 { w.win.Invalidate() }
