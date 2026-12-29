//go:build windows

package platform

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	inputKeyboard    = 1
	keyEventUnicode  = 0x0004
	keyEventKeyUp    = 0x0002
	vkReturn         = 0x0D
	inputChunkEvents = 64
)

type keyboardInput struct {
	Vk    uint16
	Scan  uint16
	Flags uint32
	Time  uint32
	Extra uintptr
}

type input struct {
	Type uint32
	_    uint32
	Ki   keyboardInput
	_    [8]byte
}

var (
	modUser32Input = windows.NewLazySystemDLL("user32.dll")
	procSendInput  = modUser32Input.NewProc("SendInput")
	procGetFgInput = modUser32Input.NewProc("GetForegroundWindow")
	procIsWindow   = modUser32Input.NewProc("IsWindow")
)

type sendInputInjector struct{}

// NewInjector returns the Windows Unicode input injector.
func NewInjector() Injector { return sendInputInjector{} }

func currentForeground() uintptr {
	h, _, _ := procGetFgInput.Call()
	return h
}

func targetValid(target uintptr) bool {
	if target == 0 || currentForeground() != target {
		return false
	}
	r, _, _ := procIsWindow.Call(target)
	return r != 0
}

func flushInput(events []input) error {
	if len(events) == 0 {
		return nil
	}
	n, _, callErr := procSendInput.Call(uintptr(len(events)), uintptr(unsafe.Pointer(&events[0])), unsafe.Sizeof(input{}))
	if int(n) != len(events) {
		return fmt.Errorf("SendInput inserted %d of %d events: %v", int(n), len(events), callErr)
	}
	return nil
}

func (sendInputInjector) Type(target uintptr, text string) error {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	if text == "" {
		return nil
	}
	events := make([]input, 0, inputChunkEvents)
	flush := func() error {
		if len(events) == 0 {
			return nil
		}
		if !targetValid(target) {
			return ErrTargetChanged
		}
		if err := flushInput(events); err != nil {
			return err
		}
		events = events[:0]
		return nil
	}
	appendUnit := func(scan uint16, flags uint32) error {
		events = append(events, input{Type: inputKeyboard, Ki: keyboardInput{Scan: scan, Flags: flags}})
		events = append(events, input{Type: inputKeyboard, Ki: keyboardInput{Scan: scan, Flags: flags | keyEventKeyUp}})
		if len(events) >= inputChunkEvents {
			return flush()
		}
		return nil
	}
	for _, r := range text {
		if r == '\n' {
			events = append(events, input{Type: inputKeyboard, Ki: keyboardInput{Vk: vkReturn, Scan: 0x1C}})
			events = append(events, input{Type: inputKeyboard, Ki: keyboardInput{Vk: vkReturn, Scan: 0x1C, Flags: keyEventKeyUp}})
			if len(events) >= inputChunkEvents {
				if err := flush(); err != nil {
					return err
				}
			}
			continue
		}
		for _, unit := range utf16.Encode([]rune{r}) {
			if err := appendUnit(unit, keyEventUnicode); err != nil {
				return err
			}
		}
	}
	return flush()
}

var errUnsupportedInjector = errors.New("asr: text injection is only supported on Windows")
