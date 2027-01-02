package controller

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"

	"my-tools/internal/tool"
)

const (
	ToolID               = "tts"
	DefaultVoice         = "suqing"
	DefaultSpeed         = 1.0
	DefaultUnloadMinutes = 5
	MinSpeed             = 0.5
	MaxSpeed             = 2.0
)

var (
	ErrInvalidVoice         = errors.New("tts: invalid voice")
	ErrInvalidSpeed         = errors.New("tts: invalid speed")
	ErrInvalidUnloadMinutes = errors.New("tts: invalid unload delay")
)

type VoiceOption struct {
	ID   string
	Name string
}

type Settings struct {
	Voice         string  `json:"voice"`
	Speed         float64 `json:"speed"`
	UnloadMinutes int     `json:"unload_minutes"`
}

func Defaults() Settings {
	return Settings{Voice: DefaultVoice, Speed: DefaultSpeed, UnloadMinutes: DefaultUnloadMinutes}
}

type SettingsModel struct {
	Voices       []VoiceOption
	DefaultVoice string
}

func (m SettingsModel) defaultVoice() string {
	if m.DefaultVoice != "" {
		for _, v := range m.Voices {
			if v.ID == m.DefaultVoice {
				return m.DefaultVoice
			}
		}
	}
	if len(m.Voices) > 0 {
		return m.Voices[0].ID
	}
	return DefaultVoice
}

func (m SettingsModel) hasVoice(id string) bool {
	if len(m.Voices) == 0 {
		return id == DefaultVoice || id == "linxi" || id == "luchuan"
	}
	for _, v := range m.Voices {
		if v.ID == id {
			return true
		}
	}
	return false
}

func (m SettingsModel) Defaults() json.RawMessage {
	s := Defaults()
	s.Voice = m.defaultVoice()
	data, _ := json.Marshal(s)
	return data
}

func (m SettingsModel) Normalize(raw json.RawMessage) (json.RawMessage, error) {
	s, err := ParseSettings(raw)
	if err != nil {
		return nil, err
	}
	if !m.hasVoice(s.Voice) {
		s.Voice = m.defaultVoice()
	}
	data, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	return data, nil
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

type settingsWire struct {
	Voice         *string  `json:"voice"`
	Speed         *float64 `json:"speed"`
	UnloadMinutes *int     `json:"unload_minutes"`
}

func ParseSettings(raw json.RawMessage) (Settings, error) {
	out := Defaults()
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) > 0 && !bytes.Equal(trimmed, []byte("null")) {
		var wire settingsWire
		if err := json.Unmarshal(trimmed, &wire); err != nil {
			return Settings{}, err
		}
		if wire.Voice != nil {
			out.Voice = strings.TrimSpace(*wire.Voice)
		}
		if wire.Speed != nil {
			out.Speed = *wire.Speed
		}
		if wire.UnloadMinutes != nil {
			out.UnloadMinutes = *wire.UnloadMinutes
		}
	}
	if out.Voice == "" {
		out.Voice = DefaultVoice
	}
	if out.Speed < MinSpeed || out.Speed > MaxSpeed {
		return Settings{}, ErrInvalidSpeed
	}
	if !tool.ValidUnloadMinutes(out.UnloadMinutes) {
		return Settings{}, ErrInvalidUnloadMinutes
	}
	return out, nil
}

func marshalSettings(s Settings) (json.RawMessage, error) {
	data, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	return data, nil
}
