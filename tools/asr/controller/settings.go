package controller

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"

	"my-tools/tools/asr/adapter"
	"my-tools/tools/asr/hotkey"
)

const (
	ToolID               = "asr"
	LanguageAuto         = "auto"
	DefaultUnloadMinutes = 5
)

var (
	ErrInvalidLanguage      = errors.New("asr: unsupported language")
	ErrInvalidHotkey        = errors.New("asr: invalid hotkey")
	ErrInvalidUnloadMinutes = errors.New("asr: invalid unload delay")
	ErrInvalidEngine        = errors.New("asr: unsupported engine")
)

// Settings are persisted under toolSettings.asr.
type Settings struct {
	Engine        string `json:"engine"`
	Language      string `json:"language"`
	Hotkey        string `json:"hotkey"`
	UnloadMinutes int    `json:"unload_minutes"`
}

// UnloadMinutesOptions returns the supported idle unload delays in minutes.
func UnloadMinutesOptions() []int { return []int{1, 5, 10, 30} }

func validUnloadMinutes(minutes int) bool {
	switch minutes {
	case 1, 5, 10, 30:
		return true
	}
	return false
}

// Defaults returns the initial configuration.
func Defaults() Settings {
	return Settings{Language: LanguageAuto, Hotkey: "Ctrl+Alt+Space", UnloadMinutes: DefaultUnloadMinutes}
}

// SettingsModel validates settings stored by the settings controller.
type SettingsModel struct {
	Adapters []adapter.Spec
}

func (m SettingsModel) Defaults() json.RawMessage {
	s := Defaults()
	if len(m.Adapters) > 0 {
		s.Engine = m.Adapters[0].ID
	}
	data, _ := json.Marshal(s)
	return data
}

func (m SettingsModel) Normalize(raw json.RawMessage) (json.RawMessage, error) {
	s, err := ParseSettings(raw)
	if err != nil {
		return nil, err
	}
	if len(m.Adapters) > 0 {
		if s.Engine == "" {
			s.Engine = m.Adapters[0].ID
		}
		spec, ok := findSpec(m.Adapters, s.Engine)
		if !ok {
			return nil, ErrInvalidEngine
		}
		if s.Language != LanguageAuto {
			if _, ok := spec.Language(s.Language); !ok {
				return nil, ErrInvalidLanguage
			}
		}
	}
	data, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func findSpec(specs []adapter.Spec, id string) (adapter.Spec, bool) {
	for _, spec := range specs {
		if spec.ID == id {
			return spec, true
		}
	}
	return adapter.Spec{}, false
}

type settingsWire struct {
	Engine        *string `json:"engine"`
	Language      *string `json:"language"`
	Hotkey        *string `json:"hotkey"`
	UnloadMinutes *int    `json:"unload_minutes"`
}

// ParseSettings decodes, defaults and canonicalizes tool settings.
func ParseSettings(raw json.RawMessage) (Settings, error) {
	out := Defaults()
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) > 0 && !bytes.Equal(trimmed, []byte("null")) {
		var wire settingsWire
		if err := json.Unmarshal(trimmed, &wire); err != nil {
			return Settings{}, err
		}
		if wire.Engine != nil {
			out.Engine = strings.TrimSpace(*wire.Engine)
		}
		if wire.Language != nil {
			out.Language = strings.TrimSpace(*wire.Language)
		}
		if wire.Hotkey != nil {
			out.Hotkey = strings.TrimSpace(*wire.Hotkey)
		}
		if wire.UnloadMinutes != nil {
			out.UnloadMinutes = *wire.UnloadMinutes
		}
	}
	if !validUnloadMinutes(out.UnloadMinutes) {
		return Settings{}, ErrInvalidUnloadMinutes
	}
	chord, err := hotkey.Parse(out.Hotkey)
	if err != nil {
		return Settings{}, ErrInvalidHotkey
	}
	out.Hotkey = chord.String()
	return out, nil
}
