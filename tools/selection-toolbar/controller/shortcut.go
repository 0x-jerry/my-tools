package controller

import (
	"reflect"
	"sync"
)

type shortcutStatus struct {
	mu        sync.RWMutex
	message   string
	observers map[int]func()
	next      int
}

func newShortcutStatus() *shortcutStatus {
	return &shortcutStatus{observers: map[int]func(){}}
}

func (s *shortcutStatus) get() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.message
}

func (s *shortcutStatus) set(message string) {
	s.mu.Lock()
	if s.message == message {
		s.mu.Unlock()
		return
	}
	s.message = message
	fns := make([]func(), 0, len(s.observers))
	for _, fn := range s.observers {
		fns = append(fns, fn)
	}
	s.mu.Unlock()
	for _, fn := range fns {
		fn()
	}
}

func (s *shortcutStatus) subscribe(fn func()) func() {
	s.mu.Lock()
	s.next++
	id := s.next
	s.observers[id] = fn
	s.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			s.mu.Lock()
			delete(s.observers, id)
			s.mu.Unlock()
		})
	}
}

var shortcutStatuses sync.Map

func shortcutStatusFor(store Store) *shortcutStatus {
	if store != nil && reflect.TypeOf(store).Comparable() {
		actual, _ := shortcutStatuses.LoadOrStore(store, newShortcutStatus())
		return actual.(*shortcutStatus)
	}
	return newShortcutStatus()
}
