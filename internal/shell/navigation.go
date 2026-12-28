package shell

import (
	"net/url"
	"strings"
)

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
