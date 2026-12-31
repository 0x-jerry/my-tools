package overlay

import (
	"sync"

	"github.com/egoist/mygo/ui"
)

type overlayState struct {
	mu      sync.Mutex
	version *ui.Signal[int]
	view    overlayView
}

func newOverlayState() *overlayState {
	return &overlayState{version: ui.NewSignal(0)}
}

func (s *overlayState) Set(view overlayView) {
	s.mu.Lock()
	s.view = view
	s.mu.Unlock()
	s.version.Set(s.version.Peek() + 1)
}

func (s *overlayState) Snapshot() overlayView {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.view
}
