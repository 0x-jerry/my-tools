package tool

import "encoding/json"

// SettingsCodec binds one tool's typed settings to the shared settings store.
type SettingsCodec[S any] struct {
	ID        string
	Defaults  func() S
	Parse     func(json.RawMessage) (S, error)
	Encode    func(S) (json.RawMessage, error)
	Normalize func(json.RawMessage) (json.RawMessage, error)
}

// Load returns the persisted settings, or defaults when missing or invalid.
func (c SettingsCodec[S]) Load(store Settings) S {
	if store == nil {
		return c.Defaults()
	}
	raw := store.ToolSettings(c.ID)
	if len(raw) == 0 {
		return c.Defaults()
	}
	value, err := c.Parse(raw)
	if err != nil {
		return c.Defaults()
	}
	return value
}

// Save encodes and persists the settings through the store's normalizer.
func (c SettingsCodec[S]) Save(store Settings, value S) error {
	if store == nil {
		return nil
	}
	var (
		raw json.RawMessage
		err error
	)
	if c.Encode != nil {
		raw, err = c.Encode(value)
	} else {
		raw, err = json.Marshal(value)
	}
	if err != nil {
		return err
	}
	return store.SetToolSettings(c.ID, raw, c.Normalize)
}

// Update loads the current settings, applies change, and saves them.
func (c SettingsCodec[S]) Update(store Settings, change func(*S)) error {
	value := c.Load(store)
	change(&value)
	return c.Save(store, value)
}
