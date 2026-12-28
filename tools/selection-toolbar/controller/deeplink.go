package controller

import (
	"bytes"
	"encoding/json"
	"io"
	"net/url"
	"strings"

	"my-tools/internal/tool"
)

// DeepLinkActionID is the selection toolbar's own external-link action.
const DeepLinkActionID = "tool/selection-toolbar/deeplink"

const (
	maxTemplateLength = 2048
	selectionToken    = "{selection}"
)

type deepLinkConfig struct {
	Template string `json:"template"`
}

// DeepLinkTemplate returns the configured template, or an empty string.
func DeepLinkTemplate(raw json.RawMessage) string {
	var cfg deepLinkConfig
	if json.Unmarshal(raw, &cfg) != nil {
		return ""
	}
	return cfg.Template
}

// DeepLinkConfig encodes a template for an item action configuration.
func DeepLinkConfig(template string) json.RawMessage {
	raw, _ := json.Marshal(deepLinkConfig{Template: strings.TrimSpace(template)})
	return raw
}

func decodeDeepLinkConfig(raw json.RawMessage) (string, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return "", fieldError("config", "template-empty")
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.DisallowUnknownFields()
	var cfg deepLinkConfig
	if err := dec.Decode(&cfg); err != nil {
		return "", fieldError("config", "config-invalid")
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return "", fieldError("config", "config-invalid")
	}
	template := strings.TrimSpace(cfg.Template)
	if template == "" {
		return "", fieldError("config", "template-empty")
	}
	return template, nil
}

// ValidateTemplate checks a configured external URL template.
func ValidateTemplate(template string) error {
	template = strings.TrimSpace(template)
	if template == "" {
		return &FieldError{Field: "config", Code: "template-empty", Index: -1}
	}
	if len([]rune(template)) > maxTemplateLength {
		return &FieldError{Field: "config", Code: "template-long", Index: -1}
	}
	if strings.ContainsAny(template, "\r\n\t\x00 ") {
		return &FieldError{Field: "config", Code: "template-invalid", Index: -1}
	}
	positions, err := scanSelectionTokens(template)
	if err != nil {
		return err
	}
	queryStart := strings.IndexByte(template, '?')
	fragmentStart := strings.IndexByte(template, '#')
	queryEnd := len(template)
	if fragmentStart >= 0 {
		queryEnd = fragmentStart
	}
	for _, pos := range positions {
		if queryStart < 0 || pos < queryStart || pos >= queryEnd {
			return &FieldError{Field: "config", Code: "placeholder-location", Index: -1}
		}
		before := template[queryStart+1 : pos]
		if strings.LastIndexByte(before, '=') <= strings.LastIndexByte(before, '&') {
			return &FieldError{Field: "config", Code: "placeholder-location", Index: -1}
		}
	}
	sample := strings.ReplaceAll(template, selectionToken, "selection")
	if _, err := url.Parse(sample); err != nil || tool.ValidateExternalURL(sample) != nil {
		return &FieldError{Field: "config", Code: "template-invalid", Index: -1}
	}
	return nil
}

func scanSelectionTokens(template string) ([]int, error) {
	var positions []int
	for i := 0; i < len(template); {
		switch template[i] {
		case '{':
			end := strings.IndexByte(template[i:], '}')
			if end < 0 {
				return nil, &FieldError{Field: "config", Code: "placeholder-invalid", Index: -1}
			}
			end += i
			if template[i:end+1] != selectionToken {
				return nil, &FieldError{Field: "config", Code: "placeholder-unknown", Index: -1}
			}
			positions = append(positions, i)
			i = end + 1
		case '}':
			return nil, &FieldError{Field: "config", Code: "placeholder-invalid", Index: -1}
		default:
			i++
		}
	}
	return positions, nil
}

// BuildExternalURL expands the selected text inside a validated template's query.
func BuildExternalURL(template, selection string) (string, error) {
	if err := ValidateTemplate(template); err != nil {
		return "", err
	}
	template = strings.TrimSpace(template)
	queryStart := strings.IndexByte(template, '?')
	if queryStart < 0 {
		return template, nil
	}
	end := len(template)
	if fragment := strings.IndexByte(template[queryStart+1:], '#'); fragment >= 0 {
		end = queryStart + 1 + fragment
	}
	query := strings.ReplaceAll(template[queryStart+1:end], selectionToken, url.QueryEscape(selection))
	return template[:queryStart+1] + query + template[end:], nil
}
