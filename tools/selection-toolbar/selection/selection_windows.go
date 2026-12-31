//go:build windows

package selection

import (
	"time"

	"my-tools/tools/selection-toolbar/selection/placement"
	"my-tools/tools/selection-toolbar/selection/windows"
)

type MouseRelease struct {
	X, Y    int
	At      time.Time
	Trigger bool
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

func OnMiss(fn func(Miss)) {
	if fn == nil {
		windows.OnMiss(nil)
		return
	}
	windows.OnMiss(func(bounds placement.Rect, hasBounds bool, target uintptr) {
		fn(Miss{Bounds: bounds, HasBounds: hasBounds, Target: target})
	})
}

func OnRelease(fn func(MouseRelease)) {
	if fn == nil {
		windows.OnRelease(nil)
		return
	}
	windows.OnRelease(func(x, y int, at time.Time, trigger bool) {
		fn(MouseRelease{X: x, Y: y, At: at, Trigger: trigger})
	})
}

func SendCopy(target uintptr) error { return windows.SendCopy(target) }
func ModifiersDown() bool           { return windows.ModifiersDown() }
func ClipboardSequence() uint32     { return windows.ClipboardSequence() }
func WindowProcessName(target uintptr) string {
	return windows.WindowProcessName(target)
}
func ListRunningProcesses() []Process {
	entries := windows.ListRunningProcesses()
	out := make([]Process, 0, len(entries))
	for _, entry := range entries {
		out = append(out, Process{Name: entry.Name, Icon: entry.Icon})
	}
	return out
}
