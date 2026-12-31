package controller

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"my-tools/internal/tool"
)

const (
	ToolID        = "selection-toolbar"
	MaxItems      = 12
	maxLabelRunes = 40
	maxIconRunes  = 40
)

// Item is one button shown by the floating toolbar.
type Item struct {
	Action  string          `json:"action"`
	Label   string          `json:"label"`
	Icon    string          `json:"icon"`
	Config  json.RawMessage `json:"config"`
	Enabled bool            `json:"enabled"`
}

// Settings is the saved configuration of the selection toolbar.
type Settings struct {
	AutoTrigger       bool     `json:"autoTrigger"`
	ShowToolbarLabel  bool     `json:"showToolbarLabel"`
	FallbackWhitelist []string `json:"fallbackWhitelist"`
	Items             []Item   `json:"items"`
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
	AutoTrigger       *bool      `json:"autoTrigger"`
	ShowToolbarLabel  *bool      `json:"showToolbarLabel"`
	FallbackWhitelist []string   `json:"fallbackWhitelist"`
	Items             []itemWire `json:"items"`
}

type itemWire struct {
	Action  *string         `json:"action"`
	Label   *string         `json:"label"`
	Icon    *string         `json:"icon"`
	Config  json.RawMessage `json:"config"`
	Enabled *bool           `json:"enabled"`
}

// Defaults returns the initial configuration.
func Defaults() Settings {
	return Settings{
		AutoTrigger:       true,
		ShowToolbarLabel:  false,
		FallbackWhitelist: []string{},
		Items:             []Item{},
	}
}

func QuickSettingsCodec() tool.SettingsCodec[Settings] {
	return tool.SettingsCodec[Settings]{
		ID:       ToolID,
		Defaults: Defaults,
		Parse:    ParseQuickSettings,
		Encode: func(settings Settings) (json.RawMessage, error) {
			return MarshalQuickSettings(settings), nil
		},
		Normalize: QuickSettingsModel{}.Normalize,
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
	AutoTrigger       *bool    `json:"autoTrigger"`
	ShowToolbarLabel  *bool    `json:"showToolbarLabel"`
	FallbackWhitelist []string `json:"fallbackWhitelist"`
}

// ParseQuickSettings decodes and validates quick settings from app settings.
func ParseQuickSettings(raw json.RawMessage) (Settings, error) {
	return parseQuickSettings(raw)
}

// MarshalQuickSettings encodes quick settings without toolbar items.
func MarshalQuickSettings(settings Settings) json.RawMessage {
	whitelist := settings.FallbackWhitelist
	if whitelist == nil {
		whitelist = []string{}
	}
	wire := quickWire{
		AutoTrigger:       &settings.AutoTrigger,
		ShowToolbarLabel:  &settings.ShowToolbarLabel,
		FallbackWhitelist: whitelist,
	}
	raw, _ := json.Marshal(wire)
	return raw
}

func parseQuickSettings(raw json.RawMessage) (Settings, error) {
	defaults := Defaults()
	out := Settings{
		AutoTrigger:       defaults.AutoTrigger,
		ShowToolbarLabel:  defaults.ShowToolbarLabel,
		FallbackWhitelist: defaults.FallbackWhitelist,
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
	if wire.ShowToolbarLabel != nil {
		out.ShowToolbarLabel = *wire.ShowToolbarLabel
	}
	if wire.FallbackWhitelist != nil {
		out.FallbackWhitelist = append([]string{}, wire.FallbackWhitelist...)
	}
	normalized, err := NormalizeFallbackWhitelist(out.FallbackWhitelist)
	if err != nil {
		return Settings{}, err
	}
	out.FallbackWhitelist = normalized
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
	if wire.ShowToolbarLabel != nil {
		out.ShowToolbarLabel = *wire.ShowToolbarLabel
	}
	if wire.FallbackWhitelist != nil {
		out.FallbackWhitelist = append([]string{}, wire.FallbackWhitelist...)
	}
	if wire.Items != nil {
		out.Items = make([]Item, 0, len(wire.Items))
		for _, item := range wire.Items {
			next := Item{Enabled: true, Config: json.RawMessage(`{}`)}
			if item.Action != nil {
				next.Action = *item.Action
			}
			if item.Label != nil {
				next.Label = *item.Label
			}
			if item.Icon != nil {
				next.Icon = *item.Icon
			}
			if len(item.Config) > 0 {
				next.Config = append(json.RawMessage(nil), item.Config...)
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
	whitelist, err := NormalizeFallbackWhitelist(settings.FallbackWhitelist)
	if err != nil {
		return Settings{}, err
	}
	settings.FallbackWhitelist = whitelist
	if len(settings.Items) > MaxItems {
		return Settings{}, fieldError("items", "items-limit")
	}
	if settings.Items == nil {
		settings.Items = []Item{}
	}
	for i := range settings.Items {
		item := &settings.Items[i]
		item.Action = strings.TrimSpace(item.Action)
		item.Label = strings.Join(strings.Fields(item.Label), " ")
		item.Icon = strings.TrimSpace(item.Icon)
		if !validActionID(item.Action) {
			return Settings{}, itemError(i, "action", "action-invalid")
		}
		if len([]rune(item.Label)) > maxLabelRunes {
			return Settings{}, itemError(i, "label", "label-long")
		}
		if len([]rune(item.Icon)) > maxIconRunes {
			return Settings{}, itemError(i, "icon", "icon-long")
		}
		config, err := normalizeActionConfig(item.Action, item.Config)
		if err != nil {
			if fe, ok := errors.AsType[*FieldError](err); ok {
				fe.Index = i
				fe.Field = "config"
				return Settings{}, fe
			}
			return Settings{}, itemError(i, "config", err.Error())
		}
		item.Config = config
	}
	return settings, nil
}

func validActionID(id string) bool {
	parts := strings.Split(id, "/")
	if len(parts) == 3 && parts[0] == "tool" {
		return toolIDPattern.MatchString(parts[1]) && toolIDPattern.MatchString(parts[2])
	}
	if len(parts) == 2 && parts[0] == "system" {
		return toolIDPattern.MatchString(parts[1])
	}
	return false
}

func normalizeActionConfig(action string, raw json.RawMessage) (json.RawMessage, error) {
	trimmed := bytes.TrimSpace(raw)
	if action == DeepLinkActionID {
		template, err := decodeDeepLinkConfig(trimmed)
		if err != nil {
			return nil, err
		}
		if err := ValidateTemplate(template); err != nil {
			if fe, ok := errors.AsType[*FieldError](err); ok {
				fe.Field = "config"
				return nil, fe
			}
			return nil, err
		}
		encoded, _ := json.Marshal(deepLinkConfig{Template: strings.TrimSpace(template)})
		return encoded, nil
	}
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return json.RawMessage(`{}`), nil
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &obj); err != nil {
		return nil, fieldError("config", "config-invalid")
	}
	if len(obj) != 0 {
		return nil, fieldError("config", "config-unexpected")
	}
	return json.RawMessage(`{}`), nil
}
