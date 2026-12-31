//go:build windows

package windows

import (
	"errors"
	"strconv"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	inputKeyboard = 1
	keyEventKeyUp = 0x0002

	vkControl = 0x11
	vkMenu    = 0x12
	vkShift   = 0x10
	vkLWin    = 0x5B
	vkRWin    = 0x5C
	vkC       = 0x43
)

type keyboardInput struct {
	Vk    uint16
	Scan  uint16
	Flags uint32
	Time  uint32
	Extra uintptr
}

type inputEvent struct {
	Type uint32
	_    uint32
	Ki   keyboardInput
	_    [8]byte
}

var (
	procSendInput     = user32.NewProc("SendInput")
	procClipboardSeq  = user32.NewProc("GetClipboardSequenceNumber")
	procSetForeground = user32.NewProc("SetForegroundWindow")
)

func defaultSendInput(events []inputEvent) error {
	if len(events) == 0 {
		return nil
	}
	n, _, callErr := procSendInput.Call(
		uintptr(len(events)),
		uintptr(unsafe.Pointer(&events[0])),
		unsafe.Sizeof(inputEvent{}),
	)
	if int(n) != len(events) {
		return errors.New("SendInput inserted " + strconv.Itoa(int(n)) + " of " + strconv.Itoa(len(events)) + " events: " + callErr.Error())
	}
	return nil
}

func copyKeyEvents() []inputEvent {
	key := func(vk uint16, up bool) inputEvent {
		var flags uint32
		if up {
			flags = keyEventKeyUp
		}
		return inputEvent{Type: inputKeyboard, Ki: keyboardInput{Vk: vk, Flags: flags}}
	}
	return []inputEvent{
		key(vkControl, false),
		key(vkC, false),
		key(vkC, true),
		key(vkControl, true),
	}
}

func defaultModifiersDown() bool {
	for _, vk := range []uintptr{vkControl, vkMenu, vkShift, vkLWin, vkRWin} {
		r, _, _ := procGetAsyncKeyState.Call(vk)
		if r&0x8000 != 0 {
			return true
		}
	}
	return false
}

func defaultForegroundWindow() uintptr {
	return uintptr(windows.GetForegroundWindow())
}

func defaultFocusWindow(target uintptr) bool {
	if target == 0 || windowOwnedByUs(target) {
		return false
	}
	r, _, _ := procSetForeground.Call(target)
	return r != 0 && uintptr(windows.GetForegroundWindow()) == target
}

var (
	sendInputFn        = defaultSendInput
	modifiersDownFn    = defaultModifiersDown
	foregroundWindowFn = defaultForegroundWindow
	focusWindowFn      = defaultFocusWindow
	ownedWindowFn      = windowOwnedByUs
)

// SendCopy sends Ctrl+C to the active target window. When our own toolbar
// is foreground it hands focus back to the target first; when another window
// is active it refuses instead of stealing focus.
func SendCopy(target uintptr) error {
	if modifiersDownFn() {
		return errors.New("selection: copy fallback refused, modifier key is held")
	}
	fg := foregroundWindowFn()
	if fg == 0 {
		return errors.New("selection: copy fallback refused, no foreground window")
	}
	if ownedWindowFn(fg) {
		if target == 0 || ownedWindowFn(target) || !focusWindowFn(target) {
			return errors.New("selection: copy fallback refused, cannot focus target")
		}
		fg = foregroundWindowFn()
	}
	if target != 0 && fg != target {
		return errors.New("selection: copy fallback refused, target is not foreground")
	}
	if ownedWindowFn(fg) {
		return errors.New("selection: copy fallback refused, own window is foreground")
	}
	return sendInputFn(copyKeyEvents())
}

func ModifiersDown() bool { return modifiersDownFn() }

func ClipboardSequence() uint32 {
	r, _, _ := procClipboardSeq.Call()
	return uint32(r)
}
