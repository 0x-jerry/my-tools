package shell

import (
	"net/url"
	"strings"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
)

func (s *Shell) beforeNavigate(ev ui.NavigationEvent) bool {
	if s.skipPrompt {
		return true
	}
	if !s.dirtyAt(ev.From) {
		return true
	}
	m := components.Messages()
	s.confirm(components.ConfirmRequest{
		Title:   m.LeaveToolTitle(),
		Message: m.LeaveToolMessage(),
	}, func() {
		s.skipPrompt = true
		defer func() { s.skipPrompt = false }()
		switch ev.Kind {
		case ui.NavigateReplace:
			s.router.Replace(ev.To)
		case ui.NavigateBack:
			s.router.Go(-1)
		case ui.NavigateForward:
			s.router.Go(1)
		default:
			s.router.Push(ev.To)
		}
	})
	return false
}

func (s *Shell) dirtyAt(location string) bool {
	id, ok := toolIDFromLocation(location)
	if !ok {
		return false
	}
	s.mu.Lock()
	ctrl := s.opened[id]
	s.mu.Unlock()
	return ctrl != nil && ctrl.Dirty()
}

func toolIDFromLocation(location string) (string, bool) {
	path := location
	if i := strings.IndexByte(path, '?'); i >= 0 {
		path = path[:i]
	}
	const prefix = "/tools/"
	if !strings.HasPrefix(path, prefix) {
		return "", false
	}
	rest := strings.TrimPrefix(path, prefix)
	if rest == "" || strings.Contains(rest, "/") {
		return "", false
	}
	id, err := url.PathUnescape(rest)
	if err != nil {
		return "", false
	}
	return id, true
}
