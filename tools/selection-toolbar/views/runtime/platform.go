package runtime

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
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
	SelectionMiss(fn func(selection.Miss))
	SelectionStop()
	SetGesture(on bool)
	SetMouseHook(on bool)
	OnRelease(fn func(selection.MouseRelease))
	ReadClipboard() string
	ClipboardSnapshot() (transfer.Data, error)
	RestoreClipboard(transfer.Data) error
	ClipboardSequence() uint32
	TargetProcessName(target uintptr) string
	SendCopy(target uintptr) error
	ModifiersDown() bool
	NewWindow(content func()) Window
}

// Window is the floating toolbar window surface.
type Window interface {
	Show()
	ShowInactive()
	Hide()
	Focus()
	Close()
	Destroy()
	Invalidate()
	IsVisible() bool
	Place(layout WindowLayout, anchor placement.Rect, hasAnchor bool)
	Contains(x, y int) bool
	OnBlur(fn func())
}

type mygoPlatform struct{}

func (mygoPlatform) Post(fn func()) {
	if fn == nil {
		return
	}
	mygo.RunOnMain(fn)
}
func (mygoPlatform) SelectionStart(fn func(selection.Selection)) {
	selection.Start(fn)
}
func (mygoPlatform) SelectionMiss(fn func(selection.Miss)) {
	selection.OnMiss(fn)
}
func (mygoPlatform) SelectionStop() {
	selection.Stop()
}
func (mygoPlatform) SetGesture(on bool)   { selection.SetGesture(on) }
func (mygoPlatform) SetMouseHook(on bool) { selection.SetMouseHook(on) }
func (mygoPlatform) OnRelease(fn func(selection.MouseRelease)) {
	selection.OnRelease(fn)
}
func (mygoPlatform) ReadClipboard() string { return mygo.Clipboard.ReadText() }
func (mygoPlatform) ClipboardSnapshot() (transfer.Data, error) {
	return mygo.Clipboard.Read()
}
func (mygoPlatform) RestoreClipboard(data transfer.Data) error {
	return mygo.Clipboard.Write(data)
}
func (mygoPlatform) ClipboardSequence() uint32 { return selection.ClipboardSequence() }
func (mygoPlatform) TargetProcessName(target uintptr) string {
	return selection.WindowProcessName(target)
}
func (mygoPlatform) SendCopy(target uintptr) error {
	return selection.SendCopy(target)
}
func (mygoPlatform) ModifiersDown() bool { return selection.ModifiersDown() }
func (mygoPlatform) NewWindow(content func()) Window {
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

func (w *mygoWindow) Show()         { w.win.Show() }
func (w *mygoWindow) ShowInactive() { w.win.ShowInactive() }
func (w *mygoWindow) Hide()         { w.win.Hide() }
func (w *mygoWindow) Focus()        { w.win.Focus() }
func (w *mygoWindow) Close() {
	w.win.Close()
}
func (w *mygoWindow) Destroy() {
	w.win.Destroy()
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
