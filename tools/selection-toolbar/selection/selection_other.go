//go:build !windows

package selection

import "time"

type MouseRelease struct {
	X, Y int
	At   time.Time
}

func Start(func(string))           {}
func Stop()                        {}
func SetGesture(bool)              {}
func SetSelectionEvents(bool)      {}
func ReadSelection(func(string))   {}
func OnRelease(func(MouseRelease)) {}
