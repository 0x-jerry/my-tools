package overlay

import (
	"slices"
	"sync"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/inputvisual"
)

type mouseVisual struct {
	Active bool
	State  inputvisual.MouseIconState
}

type overlayState struct {
	mu        sync.Mutex
	view      overlayView
	keys      *ui.Store[[]keyItem]
	mouse     *ui.Signal[mouseVisual]
	position  *ui.Signal[string]
	highlight *ui.Signal[string]
	leaveSeq  *ui.Signal[uint64]
	nextID    int
}

func newOverlayState() *overlayState {
	return &overlayState{
		keys:      ui.NewStore([]keyItem(nil)),
		mouse:     ui.NewSignal(mouseVisual{}),
		position:  ui.NewSignal(""),
		highlight: ui.NewSignal(""),
		leaveSeq:  ui.NewSignal(uint64(0)),
	}
}

func (s *overlayState) Set(view overlayView) {
	active := make([]keyItem, len(view.Keys))
	for i, item := range view.Keys {
		if item.ID == 0 {
			s.nextID--
			item.ID = s.nextID
		}
		item.Leaving = false
		active[i] = item
	}
	var mouse mouseVisual
	if view.Mouse != nil {
		mouse.Active = true
		mouse.State = *view.Mouse
	}
	s.mu.Lock()
	s.view = view
	s.mu.Unlock()

	activeIDs := make(map[int]bool, len(active))
	for _, item := range active {
		activeIDs[item.ID] = true
	}
	previous := s.keys.Peek()
	combined := make([]keyItem, 0, len(active)+len(previous))
	addedLeaving := false
	for _, item := range previous {
		if activeIDs[item.ID] {
			continue
		}
		if !item.Leaving {
			item.Leaving = true
			addedLeaving = true
		}
		combined = append(combined, item)
	}
	combined = append(combined, active...)
	if !slices.Equal(previous, combined) {
		s.keys.Set(combined)
	}
	if addedLeaving {
		s.leaveSeq.Set(s.leaveSeq.Peek() + 1)
	}
	if s.mouse.Peek() != mouse {
		s.mouse.Set(mouse)
	}
	if view.Position != "" && s.position.Peek() != view.Position {
		s.position.Set(view.Position)
	}
	s.SetColor(view.HighlightColor)
}

func (s *overlayState) SetColor(color string) {
	if s.highlight.Peek() != color {
		s.highlight.Set(color)
	}
}

func (s *overlayState) Snapshot() overlayView {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.view
}

func (s *overlayState) purgeLeaving() {
	previous := s.keys.Peek()
	kept := make([]keyItem, 0, len(previous))
	for _, item := range previous {
		if !item.Leaving {
			kept = append(kept, item)
		}
	}
	if len(kept) != len(previous) {
		s.keys.Set(kept)
	}
}
