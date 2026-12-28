package runtime

import (
	"sync"

	"github.com/egoist/mygo/ui"

	"my-tools/tools/selection-toolbar/controller"
)

// State holds the toolbar content shown by the floating window.
type State struct {
	mu               sync.Mutex
	version          *ui.Signal[int]
	items            []controller.Item
	selection        string
	index            int
	message          string
	showToolbarLabel bool
	onOpen           func(index int, item controller.Item) string
	onHide           func()
	onLayout         func()
}

func NewState() *State {
	return &State{version: ui.NewSignal(0), index: -1}
}

func (s *State) Version() *ui.Signal[int] { return s.version }

func (s *State) SetCallbacks(onOpen func(int, controller.Item) string, onHide, onLayout func()) {
	s.mu.Lock()
	s.onOpen, s.onHide, s.onLayout = onOpen, onHide, onLayout
	s.mu.Unlock()
}

func (s *State) notify() {
	s.version.Set(s.version.Peek() + 1)
}

func (s *State) layout() {
	s.mu.Lock()
	fn := s.onLayout
	s.mu.Unlock()
	if fn != nil {
		fn()
	}
}

func (s *State) Show(items []controller.Item, selection string, showToolbarLabel bool) {
	s.mu.Lock()
	s.items = append([]controller.Item(nil), items...)
	if len(s.items) > controller.MaxItems {
		s.items = s.items[:controller.MaxItems]
	}
	s.selection = selection
	s.index = -1
	s.message = ""
	s.showToolbarLabel = showToolbarLabel
	s.mu.Unlock()
	s.notify()
	s.layout()
}

func (s *State) Refresh(items []controller.Item, showToolbarLabel bool) {
	s.mu.Lock()
	s.items = append([]controller.Item(nil), items...)
	if len(s.items) > controller.MaxItems {
		s.items = s.items[:controller.MaxItems]
	}
	if s.index >= len(s.items) {
		s.index = -1
	}
	s.message = ""
	s.showToolbarLabel = showToolbarLabel
	s.mu.Unlock()
	s.notify()
	s.layout()
}

func (s *State) Snapshot() ([]controller.Item, int, string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]controller.Item(nil), s.items...), s.index, s.message, s.showToolbarLabel
}

func (s *State) Selection() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.selection
}

func (s *State) SetMessage(message string) {
	s.mu.Lock()
	s.message = message
	s.mu.Unlock()
	s.notify()
	s.layout()
}

func (s *State) Move(delta int) {
	s.mu.Lock()
	n := len(s.items)
	if n == 0 {
		s.mu.Unlock()
		return
	}
	if s.index < 0 {
		if delta < 0 {
			s.index = n - 1
		} else {
			s.index = 0
		}
	} else {
		s.index = (s.index + delta + n) % n
	}
	s.mu.Unlock()
	s.notify()
}

func (s *State) Open(index int) {
	s.mu.Lock()
	if index < 0 || index >= len(s.items) {
		s.mu.Unlock()
		return
	}
	item := s.items[index]
	open := s.onOpen
	hide := s.onHide
	s.mu.Unlock()
	if open != nil {
		if message := open(index, item); message != "" {
			s.SetMessage(message)
			return
		}
	}
	if hide != nil {
		hide()
	}
}
