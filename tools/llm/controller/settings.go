package controller

import (
	"bytes"
	"encoding/json"
)

const ToolID = "llm"

type Settings struct {
	PinChat bool `json:"pinChat"`
}

type SettingsModel struct{}

func DefaultSettings() Settings {
	return Settings{}
}

func (SettingsModel) Defaults() json.RawMessage {
	raw, _ := json.Marshal(DefaultSettings())
	return raw
}

func (SettingsModel) Normalize(raw json.RawMessage) (json.RawMessage, error) {
	settings, err := ParseSettings(raw)
	if err != nil {
		return nil, err
	}
	return json.Marshal(settings)
}

func ParseSettings(raw json.RawMessage) (Settings, error) {
	out := DefaultSettings()
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return out, nil
	}
	if err := json.Unmarshal(trimmed, &out); err != nil {
		return Settings{}, err
	}
	return out, nil
}
