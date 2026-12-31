package floatingwindow

import "my-tools/internal/components/nativewindow"

type Platform interface {
	Post(fn func())
	NewWindow(title func() string, width, height int, content func()) nativewindow.ManagedWindow
	Cursor() (x, y int)
	WorkArea(x, y int) nativewindow.Rect
}
