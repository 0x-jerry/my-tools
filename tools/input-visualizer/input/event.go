// Package input captures raw keyboard and mouse events for the visualizer.
package input

import "time"

// Kind is what an event reports.
type Kind int

const (
	KeyDown Kind = iota
	KeyUp
	MouseDown
	MouseUp
	Wheel
)

// SpecialKey is a key that is translated by the UI.
type SpecialKey int

const (
	SpecialNone SpecialKey = iota
	SpecialUnknown
	SpecialCtrlLeft
	SpecialCtrlRight
	SpecialAltLeft
	SpecialAltRight
	SpecialShiftLeft
	SpecialShiftRight
	SpecialWinLeft
	SpecialWinRight
	SpecialEscape
	SpecialTab
	SpecialEnter
	SpecialBackspace
	SpecialSpace
	SpecialCapsLock
	SpecialUp
	SpecialDown
	SpecialLeft
	SpecialRight
	SpecialInsert
	SpecialDelete
	SpecialHome
	SpecialEnd
	SpecialPageUp
	SpecialPageDown
	SpecialPrintScreen
	SpecialPause
	SpecialMenu
	SpecialNumLock
	SpecialScrollLock
	SpecialNumpad0
	SpecialNumpad1
	SpecialNumpad2
	SpecialNumpad3
	SpecialNumpad4
	SpecialNumpad5
	SpecialNumpad6
	SpecialNumpad7
	SpecialNumpad8
	SpecialNumpad9
	SpecialNumpadMultiply
	SpecialNumpadPlus
	SpecialNumpadMinus
	SpecialNumpadDot
	SpecialNumpadDivide
	SpecialNumpadEnter
	SpecialF1
	SpecialF2
	SpecialF3
	SpecialF4
	SpecialF5
	SpecialF6
	SpecialF7
	SpecialF8
	SpecialF9
	SpecialF10
	SpecialF11
	SpecialF12
	SpecialF13
	SpecialF14
	SpecialF15
	SpecialF16
	SpecialF17
	SpecialF18
	SpecialF19
	SpecialF20
	SpecialF21
	SpecialF22
	SpecialF23
	SpecialF24
)

// KeyID identifies a physical key.
type KeyID struct {
	Scan     uint32
	Extended bool
}

// KeyLabel is either a character from the keyboard layout or a special key.
type KeyLabel struct {
	Special SpecialKey
	Text    string
}

// Key describes a keyboard event.
type Key struct {
	ID    KeyID
	VK    uint32
	Label KeyLabel
}

// Point is a screen position in physical pixels.
type Point struct {
	X int
	Y int
}

// Button identifies a mouse button.
type Button int

const (
	ButtonLeft Button = iota
	ButtonRight
	ButtonMiddle
)

// Event is one raw input event. DisplayID is assigned by the runtime.
type Event struct {
	At        time.Time
	DisplayID int64
	Kind      Kind
	Key       Key
	Button    Button
	Point     Point
	WheelX    int32
	WheelY    int32
}

// Mask selects which hooks to install.
type Mask uint8

const (
	MaskKeyboard Mask = 1 << iota
	MaskMouse
)
