package shell

// ReleaseTool unloads a clean foreground tool after its page has been left.
func (s *Shell) ReleaseTool(id string) {
	if s.registry == nil {
		return
	}
	s.unloadTool(id, false)
}

func (s *Shell) releaseIdleTools() {
	if s.registry == nil {
		return
	}
	for _, def := range s.registry.List() {
		s.unloadTool(def.ID, true)
	}
}

func (s *Shell) unloadTool(id string, includeCurrent bool) {
	def, ok := s.registry.Lookup(id)
	if !ok || def.Activate != nil {
		return
	}
	if !includeCurrent && s.router != nil && s.router.Path() == "/tools/"+id {
		return
	}
	ctrl, ok := s.registry.Loaded(id)
	if !ok || ctrl.Dirty() {
		return
	}
	_ = s.registry.Unload(id)
}
