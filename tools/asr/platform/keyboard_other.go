//go:build !windows

package platform

import (
	"errors"

	"my-tools/tools/asr/hotkey"
)

func InstallKeyboardHook(hotkey.Chord, KeyboardCallbacks) (KeyboardHook, error) {
	return nil, errors.New("asr: keyboard hook is only supported on Windows")
}
