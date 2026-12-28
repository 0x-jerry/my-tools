package controller

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

const (
	ToolID              = "selection-toolbar"
	MaxItems            = 12
	maxLabelRunes       = 40
	maxDescriptionRunes = 120
	maxIconRunes        = 40
	maxLinkLength       = 2048
)

// Item is one button shown by the floating toolbar.
type Item struct {
	Label       string `json:"label"`
	Icon        string `json:"icon"`
	Description string `json:"description"`
	Link        string `json:"link"`
	Enabled     bool   `json:"enabled"`
}

// Settings is the saved configuration of the selection toolbar.
type Settings struct {
	AutoTrigger      bool   `json:"autoTrigger"`
	ListenClipboard  bool   `json:"listenClipboard"`
	ShortcutEnabled  bool   `json:"shortcutEnabled"`
	Shortcut         string `json:"shortcut"`
	ShowToolbarLabel bool   `json:"showToolbarLabel"`
	Items            []Item `json:"items"`
}

// FieldError describes a validation failure in a stable, localizable form.
type FieldError struct {
	Field string
	Code  string
	Index int
}

func (e *FieldError) Error() string {
	if e.Index >= 0 {
		return fmt.Sprintf("%s[%d]: %s", e.Field, e.Index, e.Code)
	}
	return fmt.Sprintf("%s: %s", e.Field, e.Code)
}

func fieldError(field, code string) error {
	return &FieldError{Field: field, Code: code, Index: -1}
}

func itemError(index int, field, code string) error {
	return &FieldError{Field: field, Code: code, Index: index}
}

type settingsWire struct {
	AutoTrigger      *bool      `json:"autoTrigger"`
	ListenClipboard  *bool      `json:"listenClipboard"`
	ShortcutEnabled  *bool      `json:"shortcutEnabled"`
	Shortcut         *string    `json:"shortcut"`
	ShowToolbarLabel *bool      `json:"showToolbarLabel"`
	Items            []itemWire `json:"items"`
}

type itemWire struct {
	Label       *string `json:"label"`
	Icon        *string `json:"icon"`
	Description *string `json:"description"`
	Link        *string `json:"link"`
	Enabled     *bool   `json:"enabled"`
}

// Defaults returns the initial configuration.
func Defaults() Settings {
	return Settings{
		AutoTrigger:      true,
		ListenClipboard:  false,
		ShortcutEnabled:  true,
		Shortcut:         "Alt+Shift+Space",
		ShowToolbarLabel: false,
		Items: []Item{
			{
				Label:   "加入生词本",
				Icon:    "book",
				Link:    "mytools://tool/vocab?action=add&word={selection}",
				Enabled: true,
			},
		},
	}
}

// QuickSettingsModel validates and normalizes quick settings stored in app settings.
type QuickSettingsModel struct{}

func (QuickSettingsModel) Defaults() json.RawMessage {
	return MarshalQuickSettings(Defaults())
}

func (QuickSettingsModel) Normalize(raw json.RawMessage) (json.RawMessage, error) {
	quick, err := parseQuickSettings(raw)
	if err != nil {
		return nil, err
	}
	return MarshalQuickSettings(quick), nil
}

type quickWire struct {
	AutoTrigger      *bool   `json:"autoTrigger"`
	ListenClipboard  *bool   `json:"listenClipboard"`
	ShortcutEnabled  *bool   `json:"shortcutEnabled"`
	Shortcut         *string `json:"shortcut"`
	ShowToolbarLabel *bool   `json:"showToolbarLabel"`
}

// ParseQuickSettings decodes and validates quick settings from app settings.
func ParseQuickSettings(raw json.RawMessage) (Settings, error) {
	return parseQuickSettings(raw)
}

// MarshalQuickSettings encodes quick settings without toolbar items.
func MarshalQuickSettings(settings Settings) json.RawMessage {
	wire := quickWire{
		AutoTrigger:      &settings.AutoTrigger,
		ListenClipboard:  &settings.ListenClipboard,
		ShortcutEnabled:  &settings.ShortcutEnabled,
		Shortcut:         &settings.Shortcut,
		ShowToolbarLabel: &settings.ShowToolbarLabel,
	}
	raw, _ := json.Marshal(wire)
	return raw
}

func parseQuickSettings(raw json.RawMessage) (Settings, error) {
	defaults := Defaults()
	out := Settings{
		AutoTrigger:      defaults.AutoTrigger,
		ListenClipboard:  defaults.ListenClipboard,
		ShortcutEnabled:  defaults.ShortcutEnabled,
		Shortcut:         defaults.Shortcut,
		ShowToolbarLabel: defaults.ShowToolbarLabel,
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return out, nil
	}
	var wire quickWire
	if err := json.Unmarshal(trimmed, &wire); err != nil {
		return Settings{}, err
	}
	if wire.AutoTrigger != nil {
		out.AutoTrigger = *wire.AutoTrigger
	}
	if wire.ListenClipboard != nil {
		out.ListenClipboard = *wire.ListenClipboard
	}
	if wire.ShortcutEnabled != nil {
		out.ShortcutEnabled = *wire.ShortcutEnabled
	}
	if wire.Shortcut != nil {
		out.Shortcut = *wire.Shortcut
	}
	if wire.ShowToolbarLabel != nil {
		out.ShowToolbarLabel = *wire.ShowToolbarLabel
	}
	out.Shortcut = strings.TrimSpace(out.Shortcut)
	if out.ShortcutEnabled && out.Shortcut == "" {
		return Settings{}, fieldError("shortcut", "shortcut-empty")
	}
	return out, nil
}

// ParseSettings decodes and validates persisted settings.
func ParseSettings(raw json.RawMessage) (Settings, error) {
	settings, err := parseSettings(raw)
	if err != nil {
		return Settings{}, err
	}
	return normalize(settings)
}

func parseSettings(raw json.RawMessage) (Settings, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return Defaults(), nil
	}
	var wire settingsWire
	if err := json.Unmarshal(trimmed, &wire); err != nil {
		return Settings{}, err
	}
	defaults := Defaults()
	out := defaults
	if wire.AutoTrigger != nil {
		out.AutoTrigger = *wire.AutoTrigger
	}
	if wire.ListenClipboard != nil {
		out.ListenClipboard = *wire.ListenClipboard
	}
	if wire.ShortcutEnabled != nil {
		out.ShortcutEnabled = *wire.ShortcutEnabled
	}
	if wire.Shortcut != nil {
		out.Shortcut = *wire.Shortcut
	}
	if wire.ShowToolbarLabel != nil {
		out.ShowToolbarLabel = *wire.ShowToolbarLabel
	}
	if wire.Items != nil {
		out.Items = make([]Item, 0, len(wire.Items))
		for _, item := range wire.Items {
			next := Item{Enabled: true}
			if item.Label != nil {
				next.Label = *item.Label
			}
			if item.Icon != nil {
				next.Icon = *item.Icon
			}
			if item.Description != nil {
				next.Description = *item.Description
			}
			if item.Link != nil {
				next.Link = *item.Link
			}
			if item.Enabled != nil {
				next.Enabled = *item.Enabled
			}
			out.Items = append(out.Items, next)
		}
	}
	return out, nil
}

var toolIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

func normalize(settings Settings) (Settings, error) {
	settings.Shortcut = strings.TrimSpace(settings.Shortcut)
	if settings.ShortcutEnabled && settings.Shortcut == "" {
		return Settings{}, fieldError("shortcut", "shortcut-empty")
	}
	if len(settings.Items) > MaxItems {
		return Settings{}, fieldError("items", "items-limit")
	}
	if settings.Items == nil {
		settings.Items = []Item{}
	}
	for i := range settings.Items {
		item := &settings.Items[i]
		item.Label = strings.Join(strings.Fields(item.Label), " ")
		item.Icon = strings.TrimSpace(item.Icon)
		item.Description = strings.TrimSpace(item.Description)
		item.Link = strings.TrimSpace(item.Link)
		if item.Label == "" {
			return Settings{}, itemError(i, "label", "label-empty")
		}
		if len([]rune(item.Label)) > maxLabelRunes {
			return Settings{}, itemError(i, "label", "label-long")
		}
		if len([]rune(item.Description)) > maxDescriptionRunes {
			return Settings{}, itemError(i, "description", "description-long")
		}
		if len([]rune(item.Icon)) > maxIconRunes {
			return Settings{}, itemError(i, "icon", "icon-long")
		}
		if item.Link == "" {
			return Settings{}, itemError(i, "link", "link-empty")
		}
		if len(item.Link) > maxLinkLength {
			return Settings{}, itemError(i, "link", "link-long")
		}
		if err := ValidateTemplate(item.Link); err != nil {
			if fe, ok := errors.AsType[*FieldError](err); ok {
				fe.Index = i
				fe.Field = "link"
				return Settings{}, fe
			}
			return Settings{}, itemErrorWrap(i, err)
		}
	}
	return settings, nil
}

func itemErrorWrap(index int, err error) error {
	return &FieldError{Field: "link", Code: err.Error(), Index: index}
}

// ValidateTemplate checks that a link template is a safe tool deep link.
func ValidateTemplate(template string) error {
	prefix, _, _, err := splitTemplate(template)
	if err != nil {
		return err
	}
	if err := scanPlaceholders(template); err != nil {
		return err
	}
	if strings.Contains(prefix, "{selection}") {
		return &FieldError{Field: "link", Code: "placeholder-location", Index: -1}
	}
	sample := " a&b=c#d\n中文 "
	built := BuildLink(template, sample)
	parsed, err := url.Parse(built)
	if err != nil || parsed.Scheme != "mytools" || parsed.Host != "tool" || parsed.User != nil || parsed.Port() != "" || parsed.Fragment != "" {
		return &FieldError{Field: "link", Code: "template-invalid", Index: -1}
	}
	id := strings.TrimPrefix(parsed.Path, "/")
	if !strings.HasPrefix(parsed.Path, "/") || strings.Contains(id, "/") || !toolIDPattern.MatchString(id) {
		return &FieldError{Field: "link", Code: "template-invalid", Index: -1}
	}
	return nil
}

func splitTemplate(template string) (prefix, query string, hasQuery bool, err error) {
	if strings.Contains(template, "#") {
		return "", "", false, &FieldError{Field: "link", Code: "template-invalid", Index: -1}
	}
	if before, after, ok := strings.Cut(template, "?"); ok {
		return before, after, true, nil
	}
	return template, "", false, nil
}

func scanPlaceholders(value string) error {
	for i := 0; i < len(value); i++ {
		switch value[i] {
		case '{':
			end := strings.IndexByte(value[i:], '}')
			if end < 0 {
				return &FieldError{Field: "link", Code: "placeholder-invalid", Index: -1}
			}
			if value[i:i+end+1] != "{selection}" {
				return &FieldError{Field: "link", Code: "placeholder-unknown", Index: -1}
			}
			i += end
		case '}':
			return &FieldError{Field: "link", Code: "placeholder-invalid", Index: -1}
		}
	}
	return nil
}

// BuildLink replaces {selection} in the query with an escaped value.
func BuildLink(template, selection string) string {
	template = strings.TrimSpace(template)
	idx := strings.Index(template, "?")
	if idx < 0 {
		return template
	}
	prefix := template[:idx]
	query := template[idx+1:]
	query = strings.ReplaceAll(query, "{selection}", url.QueryEscape(selection))
	return prefix + "?" + query
}
