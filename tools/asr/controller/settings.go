package controller

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"

	"my-tools/tools/asr/assets"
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
)

// Settings are persisted under toolSettings.asr.
type Settings struct {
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
type SettingsModel struct{}

func (SettingsModel) Defaults() json.RawMessage {
	data, _ := json.Marshal(Defaults())
	return data
}

func (SettingsModel) Normalize(raw json.RawMessage) (json.RawMessage, error) {
	s, err := ParseSettings(raw)
	if err != nil {
		return nil, err
	}
	data, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	return data, nil
}

type settingsWire struct {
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
	if out.Language != LanguageAuto {
		if _, ok := assets.DefaultCatalog().Models[out.Language]; !ok {
			return Settings{}, ErrInvalidLanguage
		}
	}
	chord, err := hotkey.Parse(out.Hotkey)
	if err != nil {
		return Settings{}, ErrInvalidHotkey
	}
	out.Hotkey = chord.String()
	return out, nil
}
