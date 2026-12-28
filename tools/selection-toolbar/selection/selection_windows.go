//go:build windows

package selection

import (
	"time"

	"my-tools/tools/selection-toolbar/selection/windows"
)

type MouseRelease struct {
	X, Y int
	At   time.Time
}

func Start(onSelect func(string)) { windows.Start(onSelect) }
func Stop()                       { windows.Stop() }
func SetGesture(on bool)          { windows.SetGesture(on) }
func SetSelectionEvents(on bool)  { windows.SetSelectionEvents(on) }
func ReadSelection(onText func(string)) {
	windows.ReadSelection(onText)
}
func OnRelease(fn func(MouseRelease)) {
	if fn == nil {
		windows.OnRelease(nil)
		return
	}
	windows.OnRelease(func(x, y int, at time.Time) {
		fn(MouseRelease{X: x, Y: y, At: at})
	})
}
