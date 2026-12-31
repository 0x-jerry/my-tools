package runtime

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"

	"my-tools/internal/components/nativewindow"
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
	Close()
	Destroy()
	Invalidate()
	IsVisible() bool
	Place(layout WindowLayout, anchor placement.Rect, hasAnchor bool)
	Contains(x, y int) bool
	OnBlur(fn func())
}

type mygoPlatform struct{}

func (mygoPlatform) Post(fn func()) { nativewindow.Post(fn) }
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
	return &mygoWindow{Window: nativewindow.NewWindow(nativewindow.Options{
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
	}, content)}
}

// WindowLayout is the window content size and the clickable toolbar pane
// inside it, in DIPs.
type WindowLayout struct {
	Width, Height int
	Pane          placement.Rect
}

type mygoWindow struct {
	*nativewindow.Window
	layout WindowLayout
}

func (w *mygoWindow) Place(layout WindowLayout, anchor placement.Rect, hasAnchor bool) {
	w.layout = layout
	w.SetContentSize(layout.Width, layout.Height)
	displayPoint := mygo.Point{}
	if hasAnchor {
		displayPoint = mygo.Point{X: anchor.X + anchor.Width/2, Y: anchor.Y + anchor.Height/2}
	} else {
		cursorX, cursorY := nativewindow.Cursor()
		anchor = placement.Rect{X: cursorX, Y: cursorY}
		displayPoint = mygo.Point{X: cursorX, Y: cursorY}
	}
	area := nativewindow.WorkAreaAt(displayPoint.X, displayPoint.Y)
	pos := placement.PlaceAt(
		anchor,
		placement.Rect{X: area.X, Y: area.Y, Width: area.Width, Height: area.Height},
		layout.Width, layout.Height, layout.Pane,
	)
	w.SetPosition(pos.X, pos.Y)
	w.SetInputRegion([]mygo.Rectangle{{
		X: layout.Pane.X, Y: layout.Pane.Y, Width: layout.Pane.Width, Height: layout.Pane.Height,
	}})
}

func (w *mygoWindow) Contains(x, y int) bool {
	b := w.Bounds()
	pane := placement.Rect{
		X:      b.X + w.layout.Pane.X,
		Y:      b.Y + w.layout.Pane.Y,
		Width:  w.layout.Pane.Width,
		Height: w.layout.Pane.Height,
	}
	return placement.Contains(pane, x, y)
}
