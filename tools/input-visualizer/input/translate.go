package input

import "unicode"

// SpecialForKey maps a Windows virtual key to a special key, or SpecialNone
// for keys that get their label from the keyboard layout.
func SpecialForKey(vk uint32) SpecialKey {
	s, ok := specialKeys[vk]
	if ok {
		return s
	}
	return SpecialNone
}

var specialKeys = map[uint32]SpecialKey{
	0x11: SpecialCtrlLeft, 0xA2: SpecialCtrlLeft, 0xA3: SpecialCtrlRight,
	0x12: SpecialAltLeft, 0xA4: SpecialAltLeft, 0xA5: SpecialAltRight,
	0x10: SpecialShiftLeft, 0xA0: SpecialShiftLeft, 0xA1: SpecialShiftRight,
	0x5B: SpecialWinLeft, 0x5C: SpecialWinRight,
	0x1B: SpecialEscape, 0x09: SpecialTab, 0x0D: SpecialEnter,
	0x08: SpecialBackspace, 0x20: SpecialSpace, 0x14: SpecialCapsLock,
	0x26: SpecialUp, 0x28: SpecialDown, 0x25: SpecialLeft, 0x27: SpecialRight,
	0x2D: SpecialInsert, 0x2E: SpecialDelete, 0x24: SpecialHome, 0x23: SpecialEnd,
	0x21: SpecialPageUp, 0x22: SpecialPageDown, 0x2C: SpecialPrintScreen,
	0x13: SpecialPause, 0x5D: SpecialMenu, 0x90: SpecialNumLock, 0x91: SpecialScrollLock,
	0x60: SpecialNumpad0, 0x61: SpecialNumpad1, 0x62: SpecialNumpad2, 0x63: SpecialNumpad3,
	0x64: SpecialNumpad4, 0x65: SpecialNumpad5, 0x66: SpecialNumpad6, 0x67: SpecialNumpad7,
	0x68: SpecialNumpad8, 0x69: SpecialNumpad9,
	0x6A: SpecialNumpadMultiply, 0x6B: SpecialNumpadPlus, 0x6D: SpecialNumpadMinus,
	0x6E: SpecialNumpadDot, 0x6F: SpecialNumpadDivide,
	0x70: SpecialF1, 0x71: SpecialF2, 0x72: SpecialF3, 0x73: SpecialF4,
	0x74: SpecialF5, 0x75: SpecialF6, 0x76: SpecialF7, 0x77: SpecialF8,
	0x78: SpecialF9, 0x79: SpecialF10, 0x7A: SpecialF11, 0x7B: SpecialF12,
	0x7C: SpecialF13, 0x7D: SpecialF14, 0x7E: SpecialF15, 0x7F: SpecialF16,
	0x80: SpecialF17, 0x81: SpecialF18, 0x82: SpecialF19, 0x83: SpecialF20,
	0x84: SpecialF21, 0x85: SpecialF22, 0x86: SpecialF23, 0x87: SpecialF24,
}

// ResolveKey builds a key from raw hook fields, using currentLayoutChar for
// character labels. It never mutates the keyboard layout or dead-key state.
func ResolveKey(vk, scan uint32, extended bool, currentLayoutChar func(uint32) string) Key {
	id := KeyID{Scan: scan, Extended: extended}
	if special := SpecialForKey(vk); special != SpecialNone {
		return Key{ID: id, VK: vk, Label: KeyLabel{Special: special}}
	}
	if currentLayoutChar != nil {
		if text := currentLayoutChar(vk); text != "" {
			return Key{ID: id, VK: vk, Label: KeyLabel{Text: text}}
		}
	}
	return Key{ID: id, VK: vk, Label: KeyLabel{Special: SpecialUnknown}}
}

// NormalizeChar makes layout characters uppercase and drops control characters.
func NormalizeChar(r rune) string {
	if r < 0x20 || r == 0x7F {
		return ""
	}
	return string(unicode.ToUpper(r))
}

// IsInjected reports whether raw hook flags mark an injected event.
// keyboardFlags selects the keyboard bit (0x10) over the mouse bit (0x01).
func IsInjected(flags uint32, keyboardFlags bool) bool {
	if keyboardFlags {
		return flags&0x10 != 0
	}
	return flags&0x01 != 0
}

// WheelDirection turns horizontal and vertical deltas into the dominant axis
// and sign: axis 0 is vertical, 1 horizontal, direction -1/0/1.
func WheelDirection(vertical, horizontal int) (axis, direction int) {
	if vertical == 0 && horizontal == 0 {
		return 0, 0
	}
	if abs(horizontal) > abs(vertical) {
		return 1, sign(horizontal)
	}
	return 0, sign(vertical)
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func sign(v int) int {
	switch {
	case v > 0:
		return 1
	case v < 0:
		return -1
	}
	return 0
}

// ResolveKeyFor resolves a key with the current foreground layout.
func ResolveKeyFor(vk, scan uint32, extended bool) Key {
	return ResolveKey(vk, scan, extended, layoutChar)
}

// KeyboardMessageKind maps a keyboard hook message to a press or release.
func KeyboardMessageKind(msg uint32) (Kind, bool) {
	switch msg {
	case 0x0100, 0x0104:
		return KeyDown, true
	case 0x0101, 0x0105:
		return KeyUp, true
	}
	return 0, false
}

// MouseButtonMessage maps a mouse button message to a button and direction.
func MouseButtonMessage(msg uint32) (Button, Kind, bool) {
	switch msg {
	case 0x0201:
		return ButtonLeft, MouseDown, true
	case 0x0202:
		return ButtonLeft, MouseUp, true
	case 0x0204:
		return ButtonRight, MouseDown, true
	case 0x0205:
		return ButtonRight, MouseUp, true
	case 0x0207:
		return ButtonMiddle, MouseDown, true
	case 0x0208:
		return ButtonMiddle, MouseUp, true
	}
	return 0, 0, false
}

// WheelMessage reports whether msg is a vertical or horizontal wheel event
// and returns its signed delta from the high word of mouseData.
func WheelMessage(msg, mouseData uint32) (horizontal bool, delta int32, ok bool) {
	switch msg {
	case 0x020A:
		return false, int32(int16(uint16(mouseData >> 16))), true
	case 0x020E:
		return true, int32(int16(uint16(mouseData >> 16))), true
	}
	return false, 0, false
}
