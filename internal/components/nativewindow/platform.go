package nativewindow

type ManagedWindow interface {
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
	NewWindow(title func() string, width, height int, content func()) ManagedWindow
	Cursor() (x, y int)
	WorkArea(x, y int) Rect
}
