package shell

import (
	"net/url"
	"strings"

	"my-tools/internal/tool"
)

// OpenLink validates the app scheme and routes the link to its tool ID.
func (s *Shell) OpenLink(raw string) bool {
	toolID, query, ok := parseLink(raw)
	if !ok {
		return false
	}
	return s.core.registry.DispatchLink(toolID, tool.LinkRequest{Query: query}, s.core.host)
}

func parseLink(raw string) (string, url.Values, bool) {
	u, err := url.Parse(raw)
	if err != nil || !strings.EqualFold(u.Scheme, "mytools") || u.Opaque != "" {
		return "", nil, false
	}
	if u.User != nil || u.Port() != "" || !strings.EqualFold(u.Hostname(), "tool") || u.Fragment != "" {
		return "", nil, false
	}
	if !strings.HasPrefix(u.Path, "/") {
		return "", nil, false
	}
	toolID := strings.TrimPrefix(u.Path, "/")
	if toolID == "" || strings.Contains(toolID, "/") {
		return "", nil, false
	}
	query, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return "", nil, false
	}
	return toolID, query, true
}
