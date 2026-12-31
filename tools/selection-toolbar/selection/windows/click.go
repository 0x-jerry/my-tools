//go:build windows

package windows

import (
	"math"
	"time"

	"my-tools/tools/selection-toolbar/selection/placement"
)

type point struct{ X, Y int }

type clickState struct {
	down      point
	up        point
	downAt    time.Time
	lastClick time.Time
	lastPoint point
	clicks    int
}

const (
	dragThreshold = 5
	clickDelay    = 500 * time.Millisecond
)

func distance(a, b point) float64 {
	dx, dy := float64(a.X-b.X), float64(a.Y-b.Y)
	return math.Sqrt(dx*dx + dy*dy)
}

func (s *clickState) Press(p point, now time.Time) {
	s.down = p
	s.downAt = now
}

// Release reports whether the gesture was a text selection: a drag, or the
// second and later clicks of a rapid click chain. The release point is kept
// either way, so the read can hit-test where the selection was made.
func (s *clickState) Release(p point, now time.Time) bool {
	s.up = p

	if distance(s.down, p) >= dragThreshold {
		s.lastClick = time.Time{}
		s.clicks = 0
		return true
	}

	if !s.lastClick.IsZero() &&
		now.Sub(s.lastClick) < clickDelay &&
		distance(s.lastPoint, p) < dragThreshold {
		s.clicks++
	} else {
		s.clicks = 1
	}

	s.lastClick = now
	s.lastPoint = p
	return s.clicks >= 2
}

// Gesture returns the points of the last press and release.
func (s *clickState) Gesture() (down, up point) { return s.down, s.up }

// gestureBounds is the drag rectangle used when a provider reports text but no
// visual range, such as legacy edit and accessibility bridges.
func gestureBounds(start, end point) (placement.Rect, bool) {
	left, right := min(start.X, end.X), max(start.X, end.X)
	top, bottom := min(start.Y, end.Y), max(start.Y, end.Y)
	if left == right && top == bottom {
		return placement.Rect{}, false
	}
	return placement.Rect{X: left, Y: top, Width: right - left, Height: bottom - top}, true
}
