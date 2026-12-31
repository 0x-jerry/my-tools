package controller

import (
	"bytes"
	"encoding/json"
	"errors"

	"my-tools/internal/tool"
)

const ToolID = "screen-recorder"

var ErrInvalidSettings = errors.New("screen-recorder: invalid settings")

type Settings struct {
	FrameRate  int  `json:"frameRate"`
	ShowCursor bool `json:"showCursor"`
}

func Defaults() Settings {
	return Settings{FrameRate: 30, ShowCursor: true}
}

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
	data, _ := json.Marshal(s)
	return data, nil
}

type settingsWire struct {
	FrameRate  *int  `json:"frameRate"`
	ShowCursor *bool `json:"showCursor"`
}

func ParseSettings(raw json.RawMessage) (Settings, error) {
	out := Defaults()
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) > 0 && !bytes.Equal(trimmed, []byte("null")) {
		var w settingsWire
		if err := json.Unmarshal(trimmed, &w); err != nil {
			return Settings{}, err
		}
		if w.FrameRate != nil {
			out.FrameRate = *w.FrameRate
		}
		if w.ShowCursor != nil {
			out.ShowCursor = *w.ShowCursor
		}
	}
	switch out.FrameRate {
	case 15, 30, 60:
	default:
		return Settings{}, ErrInvalidSettings
	}
	return out, nil
}

func SettingsCodec() tool.SettingsCodec[Settings] {
	return tool.SettingsCodec[Settings]{
		ID:        ToolID,
		Defaults:  Defaults,
		Parse:     ParseSettings,
		Normalize: SettingsModel{}.Normalize,
	}
}

type SettingsSource interface {
	ToolSettings(id string) json.RawMessage
	SetToolSettings(id string, raw json.RawMessage, normalize func(json.RawMessage) (json.RawMessage, error)) error
	Watch(func()) func()
}
