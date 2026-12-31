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
	nextID    int
}

func newOverlayState() *overlayState {
	return &overlayState{
		keys:      ui.NewStore([]keyItem(nil)),
		mouse:     ui.NewSignal(mouseVisual{}),
		position:  ui.NewSignal(""),
		highlight: ui.NewSignal(""),
	}
}

func (s *overlayState) Set(view overlayView) {
	previous := s.keys.Peek()
	usedPrevious := make([]bool, len(previous))
	active := make([]keyItem, len(view.Keys))
	for i, item := range view.Keys {
		if item.ID == 0 {
			for j, prev := range previous {
				if usedPrevious[j] || prev.ID >= 0 || prev.Label != item.Label {
					continue
				}
				usedPrevious[j] = true
				item.ID = prev.ID
				break
			}
			if item.ID == 0 {
				s.nextID--
				item.ID = s.nextID
			}
		}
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

	if !slices.Equal(previous, active) {
		s.keys.Set(active)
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
