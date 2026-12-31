package input

import (
	"errors"
	"time"
)

// ErrUnsupported is returned when this platform cannot capture input.
var ErrUnsupported = errors.New("input-visualizer: input capture is only supported on Windows")

// Session is a running capture. Stop rejects new events and releases hooks.
type Session interface {
	Stop()
}

// Start installs the hooks in mask and delivers events on the goroutine that
// runs the tasks posted through post. deliver is always called on that goroutine.
func Start(mask Mask, post func(func()), deliver func(Event)) (Session, error) {
	if mask == 0 {
		return nil, errors.New("input-visualizer: empty capture mask")
	}
	if post == nil || deliver == nil {
		return nil, errors.New("input-visualizer: missing callback")
	}
	return start(mask, post, deliver)
}

// Monitor is one display in physical pixels.
type Monitor struct {
	ID     int64
	Bounds Rect
	Work   Rect
	DPI    int
}

// Rect is a rectangle in physical pixels.
type Rect struct {
	X, Y, Width, Height int
}

// Now is replaceable in tests.
var Now = time.Now
