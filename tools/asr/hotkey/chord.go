package hotkey

import (
	"errors"
	"fmt"
	"strings"
)

type Modifier uint8

const (
	Ctrl Modifier = 1 << iota
	Alt
	Shift
)

// Chord is a modifier mask plus one non-modifier key.
type Chord struct {
	Modifiers Modifier
	Key       uint32
	KeyName   string
}

var (
	ErrEmpty       = errors.New("hotkey: shortcut is empty")
	ErrModifier    = errors.New("hotkey: a non-modifier key is required")
	ErrUnsupported = errors.New("hotkey: unsupported key")
)

var keyCodes = map[string]uint32{
	"SPACE": 0x20, "ENTER": 0x0D, "TAB": 0x09, "BACKSPACE": 0x08,
	"ESC": 0x1B, "ESCAPE": 0x1B, "DELETE": 0x2E, "INSERT": 0x2D,
	"HOME": 0x24, "END": 0x23, "PAGEUP": 0x21, "PAGEDOWN": 0x22,
	"UP": 0x26, "DOWN": 0x28, "LEFT": 0x25, "RIGHT": 0x27,
	"MINUS": 0xBD, "=": 0xBB, ",": 0xBC, ".": 0xBE, "/": 0xBF,
	";": 0xBA, "'": 0xDE, "[": 0xDB, "]": 0xDD, "\\": 0xDC, "`": 0xC0,
}

func init() {
	for i := 1; i <= 24; i++ {
		keyCodes[fmt.Sprintf("F%d", i)] = uint32(0x6F + i)
	}
	for c := 'A'; c <= 'Z'; c++ {
		keyCodes[string(c)] = uint32(c)
	}
	for c := '0'; c <= '9'; c++ {
		keyCodes[string(c)] = uint32(c)
	}
}

func keyLabel(key string) string {
	if len(key) == 1 {
		return strings.ToUpper(key)
	}
	switch key {
	case "ESC":
		return "Escape"
	case "PAGEUP":
		return "PageUp"
	case "PAGEDOWN":
		return "PageDown"
	case "UP", "DOWN", "LEFT", "RIGHT", "SPACE", "ENTER", "TAB", "BACKSPACE", "DELETE", "INSERT", "HOME", "END":
		return strings.Title(strings.ToLower(key))
	}
	return key
}

// Parse accepts the accelerator format produced by ShortcutRecorder.
func Parse(raw string) (Chord, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return Chord{}, ErrEmpty
	}
	var mods Modifier
	var key string
	var code uint32
	for part := range strings.SplitSeq(raw, "+") {
		token := strings.ToUpper(strings.TrimSpace(part))
		if token == "" {
			continue
		}
		switch token {
		case "CTRL", "CONTROL":
			mods |= Ctrl
			continue
		case "ALT":
			mods |= Alt
			continue
		case "SHIFT":
			mods |= Shift
			continue
		case "WIN", "META", "CMD", "COMMAND":
			return Chord{}, fmt.Errorf("%w: %s", ErrUnsupported, part)
		}
		if key != "" {
			return Chord{}, fmt.Errorf("%w: multiple keys", ErrUnsupported)
		}
		vk, ok := keyCodes[token]
		if !ok {
			return Chord{}, fmt.Errorf("%w: %s", ErrUnsupported, part)
		}
		key = token
		code = vk
	}
	if key == "" {
		return Chord{}, ErrModifier
	}
	if mods == 0 {
		return Chord{}, fmt.Errorf("%w: modifier required", ErrUnsupported)
	}
	return Chord{Modifiers: mods, Key: code, KeyName: keyLabel(key)}, nil
}

func (c Chord) String() string {
	parts := make([]string, 0, 4)
	if c.Modifiers&Ctrl != 0 {
		parts = append(parts, "Ctrl")
	}
	if c.Modifiers&Alt != 0 {
		parts = append(parts, "Alt")
	}
	if c.Modifiers&Shift != 0 {
		parts = append(parts, "Shift")
	}
	parts = append(parts, c.KeyName)
	return strings.Join(parts, "+")
}
