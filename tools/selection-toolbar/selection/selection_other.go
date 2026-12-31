//go:build !windows

package selection

import (
	"errors"
	"time"
)

type MouseRelease struct {
	X, Y    int
	At      time.Time
	Trigger bool
}

func Start(func(Selection))        {}
func Stop()                        {}
func SetGesture(bool)              {}
func SetMouseHook(bool)            {}
func OnRelease(func(MouseRelease)) {}
func OnMiss(func(Miss))            {}
func SendCopy(uintptr) error {
	return errors.New("selection: copy fallback is only supported on Windows")
}
func ModifiersDown() bool              { return false }
func ClipboardSequence() uint32        { return 0 }
func WindowProcessName(uintptr) string { return "" }
func ListRunningProcesses() []Process  { return nil }
