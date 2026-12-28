package tool

import (
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"unicode"
)

// ErrActionUnavailable means no enabled tool owns the requested action.
var ErrActionUnavailable = errors.New("tool: toolbar action unavailable")

// ActionRequest is the toolbar state passed to an action.
type ActionRequest struct {
	Selection string
	Config    json.RawMessage
}

// ToolbarAction is an action a tool contributes to the selection toolbar.
type ToolbarAction struct {
	ID          string
	Name        func() string
	Description func() string
	Run         func(ActionRequest, Host) error
}

// ActionInfo is the read-only description of an available toolbar action.
type ActionInfo struct {
	ID          string
	Name        func() string
	Description func() string
}

// ActionCatalog lists available actions and invokes them by ID.
type ActionCatalog interface {
	Actions() []ActionInfo
	Invoke(id string, req ActionRequest) error
}

// ValidateExternalURL checks a URL opened through the system handler.
func ValidateExternalURL(raw string) error {
	if raw == "" {
		return errors.New("invalid external URL")
	}
	for _, r := range raw {
		if unicode.IsControl(r) || unicode.IsSpace(r) {
			return errors.New("invalid external URL")
		}
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme == "" {
		return errors.New("invalid external URL")
	}
	switch strings.ToLower(parsed.Scheme) {
	case "file", "javascript", "data", "vbscript", "mytools":
		return errors.New("unsupported external URL scheme")
	}
	return nil
}
