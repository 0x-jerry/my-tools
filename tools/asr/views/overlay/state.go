// Package overlay shows a floating recognition progress card near the bottom
// of the screen.
package overlay

import (
	"sync"

	"github.com/egoist/mygo/ui"
)

// Stage is what the floating card currently reports.
type Stage int

const (
	StageNone Stage = iota
	StageLoading
	StageRecording
	StageTranscribing
	StageInjecting
	StageResult
	StageNoSpeech
	StageError
)

// ViewState is the immutable card content.
type ViewState struct {
	Stage   Stage
	Text    string
	Message string
}

// State publishes card changes to the overlay view.
type State struct {
	mu      sync.Mutex
	version *ui.Signal[int]
	view    ViewState
}

// NewState creates an empty overlay state.
func NewState() *State {
	return &State{version: ui.NewSignal(0)}
}

// Version increments whenever the card content changes.
func (s *State) Version() *ui.Signal[int] { return s.version }

// Set replaces the card content and notifies the view.
func (s *State) Set(view ViewState) {
	s.mu.Lock()
	s.view = view
	s.mu.Unlock()
	s.version.Set(s.version.Peek() + 1)
}

// Clear removes the card content.
func (s *State) Clear() {
	s.Set(ViewState{})
}

// Snapshot returns the current card content.
func (s *State) Snapshot() ViewState {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.view
}
