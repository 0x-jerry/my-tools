package controller

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
)

const (
	ToolID = "input-visualizer"

	PositionTop         = "top"
	PositionTopRight    = "top-right"
	PositionRight       = "right"
	PositionBottomRight = "bottom-right"
	PositionBottom      = "bottom"
	PositionBottomLeft  = "bottom-left"
	PositionLeft        = "left"
	PositionTopLeft     = "top-left"
)

// Positions lists the selectable overlay anchors in display order.
func Positions() []string {
	return []string{
		PositionTop,
		PositionTopRight,
		PositionRight,
		PositionBottomRight,
		PositionBottom,
		PositionBottomLeft,
		PositionLeft,
		PositionTopLeft,
	}
}

// Settings are persisted under toolSettings["input-visualizer"].
type Settings struct {
	Enabled      bool   `json:"enabled"`
	ShowKeyboard bool   `json:"showKeyboard"`
	ShowMouse    bool   `json:"showMouse"`
	Position     string `json:"position"`
}

// Defaults returns the initial configuration: off for privacy.
func Defaults() Settings {
	return Settings{
		Enabled:      false,
		ShowKeyboard: true,
		ShowMouse:    true,
		Position:     PositionBottom,
	}
}

// SettingsModel validates and normalizes saved tool settings.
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
	return json.Marshal(s)
}

type settingsWire struct {
	Enabled        *bool   `json:"enabled"`
	ShowKeyboard   *bool   `json:"showKeyboard"`
	ShowMouse      *bool   `json:"showMouse"`
	Position       *string `json:"position"`
	KeyboardAnchor *string `json:"keyboardAnchor"`
}

// ParseSettings decodes partial settings, fills defaults and normalizes the position.
func ParseSettings(raw json.RawMessage) (Settings, error) {
	out := Defaults()
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) > 0 && !bytes.Equal(trimmed, []byte("null")) {
		var wire settingsWire
		if err := json.Unmarshal(trimmed, &wire); err != nil {
			return Settings{}, err
		}
		if wire.Enabled != nil {
			out.Enabled = *wire.Enabled
		}
		if wire.ShowKeyboard != nil {
			out.ShowKeyboard = *wire.ShowKeyboard
		}
		if wire.ShowMouse != nil {
			out.ShowMouse = *wire.ShowMouse
		}
		if wire.Position != nil {
			out.Position = *wire.Position
		} else if wire.KeyboardAnchor != nil {
			out.Position = *wire.KeyboardAnchor
		}
	}
	out.Position = normalizePosition(out.Position)
	return out, nil
}

func normalizePosition(position string) string {
	p := strings.ToLower(strings.TrimSpace(position))
	if slices.Contains(Positions(), p) {
		return p
	}
	return PositionBottom
}
