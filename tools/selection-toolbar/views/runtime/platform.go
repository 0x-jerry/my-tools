package runtime

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools/selection-toolbar/selection"
	"my-tools/tools/selection-toolbar/selection/placement"
)

// Platform owns the OS integrations used by the runtime.
type Platform interface {
	Post(fn func())
	SelectionStart(onSelect func(string))
	SelectionStop()
	SetGesture(on bool)
	ReadSelection(onText func(string))
	OnRelease(fn func(selection.MouseRelease))
	ClipboardWatch(fn func()) func()
	ReadClipboard() string
	RegisterShortcut(acc string, fn func()) error
	UnregisterShortcut(acc string)
	NewWindow(content func()) Window
}

// Window is the floating toolbar window surface.
type Window interface {
	Show()
	Hide()
	Focus()
	Close()
	Invalidate()
	IsVisible() bool
	Place(width, height, pad int, above bool)
	Contains(x, y int) bool
	OnBlur(fn func())
}

type mygoPlatform struct{}

func (mygoPlatform) Post(fn func()) {
	if fn == nil {
		log.Printf("selection-toolbar: Post ignored nil callback")
		return
	}
	mygo.RunOnMain(fn)
}
func (mygoPlatform) SelectionStart(fn func(string)) {
	log.Printf("selection-toolbar: platform selection start")
	selection.Start(fn)
}
func (mygoPlatform) SelectionStop() {
	log.Printf("selection-toolbar: platform selection stop")
	selection.Stop()
}
func (mygoPlatform) SetGesture(on bool) { selection.SetGesture(on) }
func (mygoPlatform) ReadSelection(fn func(string)) {
	selection.ReadSelection(fn)
}
func (mygoPlatform) OnRelease(fn func(selection.MouseRelease)) {
	selection.OnRelease(fn)
}
func (mygoPlatform) ClipboardWatch(fn func()) func() {
	log.Printf("selection-toolbar: clipboard watch registered")
	off := mygo.Clipboard.OnChanged(fn)
	return func() {
		log.Printf("selection-toolbar: clipboard watch removed")
		if off != nil {
			off()
		}
	}
}
func (mygoPlatform) ReadClipboard() string { return mygo.Clipboard.ReadText() }
func (mygoPlatform) RegisterShortcut(acc string, fn func()) error {
	return mygo.GlobalShortcut.Register(acc, fn)
}
func (mygoPlatform) UnregisterShortcut(acc string) {
	mygo.GlobalShortcut.Unregister(acc)
}
func (mygoPlatform) NewWindow(content func()) Window {
	log.Printf("selection-toolbar: creating toolbar window")
	win := mygo.NewWindow(mygo.WindowOptions{
		Title:           "Selection Toolbar",
		Width:           240,
		Height:          62,
		Hidden:          true,
		Panel:           true,
		Frameless:       true,
		Transparent:     true,
		AlwaysOnTop:     true,
		SkipTaskbar:     true,
		DisableResize:   true,
		DisableMove:     true,
		DisableShadow:   true,
		DisableMinimize: true,
		DisableMaximize: true,
		DisableClose:    true,
		Content: ui.View(func() {
			components.Install(ui.Current())
			content()
		}),
	})
	log.Printf("selection-toolbar: toolbar window created")
	return &mygoWindow{win: win}
}

type mygoWindow struct {
	win *mygo.Window
	pad int
}

func (w *mygoWindow) Show()  { w.win.Show() }
func (w *mygoWindow) Hide()  { w.win.Hide() }
func (w *mygoWindow) Focus() { w.win.Focus() }
func (w *mygoWindow) Close() {
	log.Printf("selection-toolbar: closing toolbar window")
	w.win.Close()
	log.Printf("selection-toolbar: toolbar window close returned")
}
func (w *mygoWindow) Invalidate()      { w.win.Invalidate() }
func (w *mygoWindow) IsVisible() bool  { return w.win.IsVisible() }
func (w *mygoWindow) OnBlur(fn func()) { w.win.OnBlur(fn) }

func (w *mygoWindow) Place(width, height, pad int, above bool) {
	w.pad = pad
	w.win.SetContentSize(width+2*pad, height+2*pad)
	cursor := mygo.Screen.CursorScreenPoint()
	area := mygo.Screen.DisplayNearestPoint(cursor).WorkArea
	pos := placement.PlaceAt(
		placement.Point{X: cursor.X, Y: cursor.Y},
		placement.Rect{X: area.X, Y: area.Y, Width: area.Width, Height: area.Height},
		width, height, above, pad,
	)
	w.win.SetPosition(pos.X, pos.Y)
	w.win.SetInputRegion([]mygo.Rectangle{{X: pad, Y: pad, Width: width, Height: height}})
}

func (w *mygoWindow) Contains(x, y int) bool {
	b := w.win.Bounds()
	inner := placement.Inset(placement.Rect{X: b.X, Y: b.Y, Width: b.Width, Height: b.Height}, w.pad)
	return placement.Contains(inner, x, y)
}
