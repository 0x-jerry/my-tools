package controller

import "my-tools/tools/asr/hotkey"

func validateHotkey(raw string) error {
	_, err := hotkey.Parse(raw)
	if err != nil {
		return ErrInvalidHotkey
	}
	return nil
}

func normalizeHotkey(raw string) string {
	c, err := hotkey.Parse(raw)
	if err != nil {
		return raw
	}
	return c.String()
}
