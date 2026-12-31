package controller

import (
	"bytes"
	"encoding/json"
	"strings"

	"my-tools/internal/tool"
)

const ToolID = "llm"

const (
	SendModeEnter    = "enter"
	SendModeAltEnter = "alt+enter"
)

type Settings struct {
	PinChat  bool   `json:"pinChat"`
	SendMode string `json:"sendMode"`
}

func SettingsCodec() tool.SettingsCodec[Settings] {
	return tool.SettingsCodec[Settings]{
		ID:        ToolID,
		Defaults:  DefaultSettings,
		Parse:     ParseSettings,
		Normalize: SettingsModel{}.Normalize,
	}
}

type SettingsModel struct{}

func DefaultSettings() Settings {
	return Settings{SendMode: SendModeEnter}
}

func NormalizeSendMode(mode string) string {
	if strings.TrimSpace(mode) == SendModeAltEnter {
		return SendModeAltEnter
	}
	return SendModeEnter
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
	out.SendMode = NormalizeSendMode(out.SendMode)
	return out, nil
}
