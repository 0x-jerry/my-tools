package shell

import "log"

// Start activates enabled tools that own background resources. It is
// idempotent and runs before pending deep links are dispatched.
func (s *Shell) Start() {
	s.lifeMu.Lock()
	if s.started || s.closed {
		s.lifeMu.Unlock()
		return
	}
	s.started = true
	s.lifeMu.Unlock()

	if s.registry == nil {
		return
	}
	for _, def := range s.registry.List() {
		if def.Activate == nil || !s.registry.IsEnabled(def.ID) {
			continue
		}
		ctrl, err := s.registry.Load(s.env.Ctx, def.ID, s.env)
		if err != nil {
			log.Printf("tool %s: activate load failed: %v", def.ID, err)
			continue
		}
		stop, err := def.Activate(ctrl, s.host)
		if err != nil {
			log.Printf("tool %s: activate failed: %v", def.ID, err)
			continue
		}
		if stop != nil {
			s.lifeMu.Lock()
			s.stops = append(s.stops, stop)
			s.lifeMu.Unlock()
		}
	}
}

// Close stops background tool resources before closing controllers.
func (s *Shell) Close() error {
	s.lifeMu.Lock()
	if s.closed {
		s.lifeMu.Unlock()
		return nil
	}
	s.closed = true
	stops := append([]func(){}, s.stops...)
	s.stops = nil
	s.lifeMu.Unlock()

	for i := len(stops) - 1; i >= 0; i-- {
		stops[i]()
	}
	if s.registry == nil {
		return nil
	}
	return s.registry.Close()
}
