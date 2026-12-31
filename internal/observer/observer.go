package observer

import "sync"

// Set tracks callbacks by ID and invokes snapshots outside its own lock.
type Set struct {
	mu   sync.Mutex
	next int
	fns  map[int]func()
}

func (s *Set) Add(fn func()) func() {
	if fn == nil {
		return func() {}
	}
	s.mu.Lock()
	if s.fns == nil {
		s.fns = map[int]func(){}
	}
	s.next++
	id := s.next
	s.fns[id] = fn
	s.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			s.mu.Lock()
			delete(s.fns, id)
			s.mu.Unlock()
		})
	}
}

func (s *Set) Notify() {
	for _, fn := range s.snapshot() {
		fn()
	}
}

func (s *Set) NotifyAsync() {
	fns := s.snapshot()
	if len(fns) == 0 {
		return
	}
	go func() {
		for _, fn := range fns {
			fn()
		}
	}()
}

func (s *Set) Clear() {
	s.mu.Lock()
	s.fns = nil
	s.mu.Unlock()
}

func (s *Set) snapshot() []func() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.fns) == 0 {
		return nil
	}
	fns := make([]func(), 0, len(s.fns))
	for _, fn := range s.fns {
		fns = append(fns, fn)
	}
	return fns
}
