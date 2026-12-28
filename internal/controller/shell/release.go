package shell

// ReleaseTool unloads a clean foreground tool after its page has been left.
func (s *Shell) ReleaseTool(id string) {
	if s.core.registry == nil {
		return
	}
	s.unloadTool(id, false)
}

func (s *Shell) releaseIdleTools() {
	if s.core.registry == nil {
		return
	}
	for _, def := range s.core.registry.List() {
		s.unloadTool(def.ID, true)
	}
}

func (s *Shell) unloadTool(id string, includeCurrent bool) {
	def, ok := s.core.registry.Lookup(id)
	if !ok || def.Activate != nil {
		return
	}
	if !includeCurrent && s.core.router != nil && s.core.router.Path() == "/tools/"+id {
		return
	}
	ctrl, ok := s.core.registry.Loaded(id)
	if !ok || ctrl.Dirty() {
		return
	}
	_ = s.core.registry.Unload(id)
}
