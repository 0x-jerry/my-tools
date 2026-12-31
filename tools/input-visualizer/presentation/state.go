package presentation

import (
	"time"

	"my-tools/tools/input-visualizer/input"
)

const (
	MaxCompleted      = 3
	MaxEffects        = 4
	CompletedDuration = 2000 * time.Millisecond
	ClickDuration     = 500 * time.Millisecond
	ScrollIdle        = 500 * time.Millisecond
	FrameInterval     = 16 * time.Millisecond
)

// Axis identifies a scroll direction axis.
type Axis int

const (
	AxisVertical Axis = iota
	AxisHorizontal
)

// CompletedGroup is a released key combination that stays visible briefly.
type CompletedGroup struct {
	Keys      []input.KeyLabel
	IDs       []int
	Count     int
	ExpiresAt time.Time
}

// KeyboardView is the keyboard part of a snapshot.
type KeyboardView struct {
	DisplayID  int64
	Current    []input.KeyLabel
	CurrentIDs []int
	Completed  []CompletedGroup
}

// MouseEffect is one click ring.
type MouseEffect struct {
	ID         int
	DisplayID  int64
	Point      input.Point
	Button     input.Button
	Pressed    bool
	ReleasedAt time.Time
	Duration   time.Duration
}

// ScrollHint is the merged wheel direction hint.
type ScrollHint struct {
	DisplayID int64
	ID        int
	Point     input.Point
	Axis      Axis
	Direction int
	ExpiresAt time.Time
}

// Snapshot is an immutable view of everything that should be displayed.
type Snapshot struct {
	DisplayID int64
	Keyboard  KeyboardView
	Effects   []MouseEffect
	Scroll    *ScrollHint
}

// Empty reports whether there is nothing to draw.
func (s Snapshot) Empty() bool {
	return len(s.Keyboard.Current) == 0 && len(s.Keyboard.Completed) == 0 &&
		len(s.Effects) == 0 && s.Scroll == nil
}

// Progress is how far a released ring has expanded, in [0,1].
func (e MouseEffect) Progress(now time.Time) float64 {
	if e.Pressed || e.Duration <= 0 {
		return 0
	}
	elapsed := now.Sub(e.ReleasedAt)
	if elapsed < 0 {
		return 0
	}
	if elapsed >= e.Duration {
		return 1
	}
	return float64(elapsed) / float64(e.Duration)
}
