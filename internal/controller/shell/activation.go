package shell

import "slices"

import "log"

// Start activates enabled tools that own background resources. It is
// idempotent and runs before pending deep links are dispatched.
func (s *Shell) Start() {
	s.life.mu.Lock()
	if s.life.started || s.life.closed {
		s.life.mu.Unlock()
		return
	}
	s.life.started = true
	s.life.mu.Unlock()

	if s.core.registry == nil {
		return
	}
	for _, def := range s.core.registry.List() {
		if def.Activate == nil || !s.core.registry.IsEnabled(def.ID) {
			continue
		}
		ctrl, err := s.core.registry.Load(s.core.env.Ctx, def.ID, s.core.env)
		if err != nil {
			log.Printf("tool %s: activate load failed: %v", def.ID, err)
			continue
		}
		stop, err := def.Activate(ctrl, s.core.host)
		if err != nil {
			log.Printf("tool %s: activate failed: %v", def.ID, err)
			continue
		}
		if stop != nil {
			s.life.mu.Lock()
			s.life.stops = append(s.life.stops, stop)
			s.life.mu.Unlock()
		}
	}
}

// Close stops background tool resources before closing controllers.
func (s *Shell) Close() error {
	s.life.mu.Lock()
	if s.life.closed {
		s.life.mu.Unlock()
		return nil
	}
	s.life.closed = true
	stops := append([]func(){}, s.life.stops...)
	s.life.stops = nil
	s.life.mu.Unlock()

	for _, stop := range slices.Backward(stops) {
		stop()
	}
	if s.core.registry == nil {
		return nil
	}
	return s.core.registry.Close()
}
