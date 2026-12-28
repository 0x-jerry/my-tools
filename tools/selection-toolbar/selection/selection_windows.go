//go:build windows

package selection

import (
	"time"

	"my-tools/tools/selection-toolbar/selection/placement"
	"my-tools/tools/selection-toolbar/selection/windows"
)

type MouseRelease struct {
	X, Y int
	At   time.Time
}

func Start(onSelect func(Selection)) {
	if onSelect == nil {
		windows.Start(nil)
		return
	}
	windows.Start(func(text string, bounds placement.Rect, hasBounds bool) {
		onSelect(Selection{Text: text, Bounds: bounds, HasBounds: hasBounds})
	})
}

func Stop()                { windows.Stop() }
func SetGesture(on bool)   { windows.SetGesture(on) }
func SetMouseHook(on bool) { windows.SetMouseHook(on) }

func ReadSelection(onText func(Selection)) {
	if onText == nil {
		windows.ReadSelection(nil)
		return
	}
	windows.ReadSelection(func(text string, bounds placement.Rect, hasBounds bool) {
		onText(Selection{Text: text, Bounds: bounds, HasBounds: hasBounds})
	})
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
