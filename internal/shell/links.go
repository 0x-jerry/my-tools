package shell

import (
	"net/url"
	"strings"
)

// OpenLink validates the app scheme and lets enabled tools handle a deep link.
func (s *Shell) OpenLink(raw string) {
	u, err := url.Parse(raw)
	if err != nil || !strings.EqualFold(u.Scheme, "mytools") || u.Opaque != "" {
		return
	}
	s.registry.DispatchLink(raw, s.host)
}
