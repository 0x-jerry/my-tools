//go:build !windows

package selection

import "time"

type MouseRelease struct {
	X, Y int
	At   time.Time
}

func Start(func(Selection))         {}
func Stop()                         {}
func SetGesture(bool)               {}
func SetMouseHook(bool)             {}
func ReadSelection(func(Selection)) {}
func OnRelease(func(MouseRelease))  {}
