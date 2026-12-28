package runtime

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools/selection-toolbar/selection"
	"my-tools/tools/selection-toolbar/selection/placement"
	"my-tools/tools/selection-toolbar/views/toolbar"
)

// Platform owns the OS integrations used by the runtime.
type Platform interface {
	Post(fn func())
	SelectionStart(onSelect func(selection.Selection))
	SelectionStop()
	SetGesture(on bool)
	ReadSelection(onText func(selection.Selection))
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
	Place(layout WindowLayout, anchor placement.Rect, hasAnchor bool)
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
func (mygoPlatform) SelectionStart(fn func(selection.Selection)) {
	log.Printf("selection-toolbar: platform selection start")
	selection.Start(fn)
}
func (mygoPlatform) SelectionStop() {
	log.Printf("selection-toolbar: platform selection stop")
	selection.Stop()
}
func (mygoPlatform) SetGesture(on bool) { selection.SetGesture(on) }
func (mygoPlatform) ReadSelection(fn func(selection.Selection)) {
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
		Height:          toolbar.ItemHeight + 2*toolbar.Pad + toolbar.TooltipSpace,
		Hidden:          true,
		Panel:           true,
		Frameless:       true,
		Transparent:     true,
		AlwaysOnTop:     true,
		SkipTaskbar:     true,
		DisableResize:   true,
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

// WindowLayout is the window content size and the clickable toolbar pane
// inside it, in DIPs.
type WindowLayout struct {
	Width, Height int
	Pane          placement.Rect
}

type mygoWindow struct {
	win    *mygo.Window
	layout WindowLayout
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

func (w *mygoWindow) Place(layout WindowLayout, anchor placement.Rect, hasAnchor bool) {
	w.layout = layout
	w.win.SetContentSize(layout.Width, layout.Height)
	displayPoint := mygo.Point{}
	if hasAnchor {
		displayPoint = mygo.Point{X: anchor.X + anchor.Width/2, Y: anchor.Y + anchor.Height/2}
	} else {
		cursor := mygo.Screen.CursorScreenPoint()
		anchor = placement.Rect{X: cursor.X, Y: cursor.Y}
		displayPoint = mygo.Point{X: cursor.X, Y: cursor.Y}
	}
	area := mygo.Screen.DisplayNearestPoint(displayPoint).WorkArea
	pos := placement.PlaceAt(
		anchor,
		placement.Rect{X: area.X, Y: area.Y, Width: area.Width, Height: area.Height},
		layout.Width, layout.Height, layout.Pane,
	)
	w.win.SetPosition(pos.X, pos.Y)
	w.win.SetInputRegion([]mygo.Rectangle{{
		X: layout.Pane.X, Y: layout.Pane.Y, Width: layout.Pane.Width, Height: layout.Pane.Height,
	}})
}

func (w *mygoWindow) Contains(x, y int) bool {
	b := w.win.Bounds()
	pane := placement.Rect{
		X:      b.X + w.layout.Pane.X,
		Y:      b.Y + w.layout.Pane.Y,
		Width:  w.layout.Pane.Width,
		Height: w.layout.Pane.Height,
	}
	return placement.Contains(pane, x, y)
}
