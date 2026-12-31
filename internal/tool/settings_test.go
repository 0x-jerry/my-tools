package tool

import (
	"encoding/json"
	"testing"
)

type memorySettings struct {
	raw map[string]json.RawMessage
}

func (m *memorySettings) ToolSettings(id string) json.RawMessage { return m.raw[id] }
func (m *memorySettings) SetToolSettings(id string, raw json.RawMessage, normalize func(json.RawMessage) (json.RawMessage, error)) error {
	normalized, err := normalize(raw)
	if err != nil {
		return err
	}
	m.raw[id] = normalized
	return nil
}
func (m *memorySettings) Watch(func()) func() { return func() {} }

type codecSettings struct {
	Value string `json:"value"`
}

func TestSettingsCodec(t *testing.T) {
	store := &memorySettings{raw: map[string]json.RawMessage{}}
	codec := SettingsCodec[codecSettings]{
		ID:       "demo",
		Defaults: func() codecSettings { return codecSettings{Value: "default"} },
		Parse: func(raw json.RawMessage) (codecSettings, error) {
			var value codecSettings
			err := json.Unmarshal(raw, &value)
			return value, err
		},
		Normalize: func(raw json.RawMessage) (json.RawMessage, error) {
			return raw, nil
		},
	}
	if got := codec.Load(store); got.Value != "default" {
		t.Fatalf("missing load = %q", got.Value)
	}
	if err := codec.Save(store, codecSettings{Value: "saved"}); err != nil {
		t.Fatal(err)
	}
	if err := codec.Update(store, func(value *codecSettings) { value.Value = "updated" }); err != nil {
		t.Fatal(err)
	}
	if got := codec.Load(store); got.Value != "updated" {
		t.Fatalf("load = %q", got.Value)
	}
	store.raw["demo"] = json.RawMessage("{")
	if got := codec.Load(store); got.Value != "default" {
		t.Fatalf("invalid load = %q", got.Value)
	}
}
