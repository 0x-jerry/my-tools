package floatingwindow

import "my-tools/internal/components/nativewindow"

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
	WorkArea(x, y int) nativewindow.Rect
}
