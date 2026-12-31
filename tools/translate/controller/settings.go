package controller

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"

	"my-tools/internal/tool"
	"my-tools/tools/translate/adapter"
)

const (
	ToolID               = "translate"
	DefaultUnloadMinutes = 5
)

var ErrInvalidUnloadMinutes = errors.New("translate: invalid unload delay")

type Settings struct {
	Engine        string `json:"engine"`
	From          string `json:"from"`
	To            string `json:"to"`
	UnloadMinutes int    `json:"unload_minutes"`
	PinFloating   bool   `json:"pin_floating"`
}

func SettingsCodec(model SettingsModel) tool.SettingsCodec[Settings] {
	return tool.SettingsCodec[Settings]{
		ID: ToolID,
		Defaults: func() Settings {
			s, err := ParseSettings(model.Defaults())
			if err != nil {
				return Defaults()
			}
			return s
		},
		Parse:     ParseSettings,
		Normalize: model.Normalize,
	}
}

type SettingsModel struct {
	Registry *adapter.Registry
}

func Defaults() Settings {
	return Settings{From: "en", To: "zh", UnloadMinutes: DefaultUnloadMinutes}
}

func (m SettingsModel) Defaults() json.RawMessage {
	s := Defaults()
	if m.Registry != nil {
		if f, ok := m.Registry.Default(); ok {
			s.Engine = f.Spec().ID
			s.From, s.To = defaultPair(f)
		}
	}
	data, _ := json.Marshal(s)
	return data
}

func (m SettingsModel) Normalize(raw json.RawMessage) (json.RawMessage, error) {
	s, err := ParseSettings(raw)
	if err != nil {
		return nil, err
	}
	if m.Registry != nil {
		if _, ok := m.Registry.Get(s.Engine); !ok {
			if f, ok := m.Registry.Default(); ok {
				s.Engine = f.Spec().ID
				s.From, s.To = defaultPair(f)
			} else {
				s = Defaults()
			}
		} else {
			f, _ := m.Registry.Get(s.Engine)
			if !f.Supports(s.From, s.To) {
				s.From, s.To = defaultPair(f)
			}
		}
	}
	data, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func defaultPair(f adapter.Factory) (string, string) {
	spec := f.Spec()
	if f.Supports("en", "zh") {
		return "en", "zh"
	}
	for _, from := range spec.Languages {
		for _, to := range spec.Languages {
			if from.Code != to.Code && f.Supports(from.Code, to.Code) {
				return from.Code, to.Code
			}
		}
	}
	return "", ""
}

type settingsWire struct {
	Engine        *string `json:"engine"`
	From          *string `json:"from"`
	To            *string `json:"to"`
	UnloadMinutes *int    `json:"unload_minutes"`
	PinFloating   *bool   `json:"pin_floating"`
}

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
		if wire.From != nil {
			out.From = strings.TrimSpace(*wire.From)
		}
		if wire.To != nil {
			out.To = strings.TrimSpace(*wire.To)
		}
		if wire.UnloadMinutes != nil {
			out.UnloadMinutes = *wire.UnloadMinutes
		}
		if wire.PinFloating != nil {
			out.PinFloating = *wire.PinFloating
		}
	}
	if !tool.ValidUnloadMinutes(out.UnloadMinutes) {
		return Settings{}, ErrInvalidUnloadMinutes
	}
	return out, nil
}
