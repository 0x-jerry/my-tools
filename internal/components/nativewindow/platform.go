package nativewindow

type Platform interface {
	Post(fn func())
	NewWindow(title func() string, width, height int, content func()) ManagedWindow
	Cursor() (x, y int)
	WorkArea(x, y int) Rect
}
