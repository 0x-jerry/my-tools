//go:build windows

package platform

import (
	"errors"
	"fmt"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"my-tools/tools/asr/hotkey"
)

const (
	whKeyboardLL  = 13
	wmKeyDown     = 0x0100
	wmKeyUp       = 0x0101
	wmSysKeyDown  = 0x0104
	wmSysKeyUp    = 0x0105
	wmQuit        = 0x0012
	pmNoRemove    = 0x0000
	llkhfInjected = 0x10
)

var (
	modUser32Kb       = windows.NewLazySystemDLL("user32.dll")
	procSetHook       = modUser32Kb.NewProc("SetWindowsHookExW")
	procUnhook        = modUser32Kb.NewProc("UnhookWindowsHookEx")
	procCallNext      = modUser32Kb.NewProc("CallNextHookEx")
	procGetMessage    = modUser32Kb.NewProc("GetMessageW")
	procPeekMessage   = modUser32Kb.NewProc("PeekMessageW")
	procPostThread    = modUser32Kb.NewProc("PostThreadMessageW")
	procTranslate     = modUser32Kb.NewProc("TranslateMessage")
	procDispatch      = modUser32Kb.NewProc("DispatchMessageW")
	procGetForeground = modUser32Kb.NewProc("GetForegroundWindow")
	procGetWindowPID  = modUser32Kb.NewProc("GetWindowThreadProcessId")

	kbCallbackOnce sync.Once
	kbCallback     uintptr
	kbMu           sync.Mutex
	activeKB       *keyboardHook
)

type windowMessage struct {
	hwnd     uintptr
	message  uint32
	wParam   uintptr
	lParam   uintptr
	time     uint32
	pt       struct{ X, Y int32 }
	lPrivate uint32
}

type kbdLLHookStruct struct {
	VkCode      uint32
	ScanCode    uint32
	Flags       uint32
	Time        uint32
	DwExtraInfo uintptr
}

type keyboardHook struct {
	chord hotkey.Chord
	cb    KeyboardCallbacks

	ready chan error
	done  chan struct{}
	tid   uint32

	closeOnce sync.Once
	active    bool
	mainDown  bool
	down      map[uint32]bool
}

// InstallKeyboardHook installs a low-level keyboard hook on its own thread.
func InstallKeyboardHook(chord hotkey.Chord, cb KeyboardCallbacks) (KeyboardHook, error) {
	h := &keyboardHook{chord: chord, cb: cb, ready: make(chan error, 1), done: make(chan struct{}), down: map[uint32]bool{}}
	go h.loop()
	if err := <-h.ready; err != nil {
		<-h.done
		return nil, err
	}
	return h, nil
}

func (h *keyboardHook) loop() {
	runtimeLockOSThread()
	defer runtimeUnlockOSThread()
	defer close(h.done)
	h.tid = windows.GetCurrentThreadId()

	kbCallbackOnce.Do(func() { kbCallback = syscall.NewCallback(keyboardProc) })

	var msg windowMessage
	procPeekMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0, pmNoRemove)
	kbMu.Lock()
	activeKB = h
	kbMu.Unlock()
	hook, _, callErr := procSetHook.Call(whKeyboardLL, kbCallback, 0, 0)
	if hook == 0 {
		kbMu.Lock()
		if activeKB == h {
			activeKB = nil
		}
		kbMu.Unlock()
		h.ready <- fmt.Errorf("keyboard hook: %v", callErr)
		return
	}
	defer func() {
		procUnhook.Call(hook)
		kbMu.Lock()
		if activeKB == h {
			activeKB = nil
		}
		kbMu.Unlock()
	}()
	h.ready <- nil
	for {
		r, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			return
		}
		procTranslate.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatch.Call(uintptr(unsafe.Pointer(&msg)))
	}
}

func (h *keyboardHook) Close() error {
	h.closeOnce.Do(func() {
		kbMu.Lock()
		if h.active {
			h.active = false
			up := h.cb.OnUp
			kbMu.Unlock()
			if up != nil {
				up()
			}
			kbMu.Lock()
		}
		kbMu.Unlock()
		procPostThread.Call(uintptr(h.tid), wmQuit, 0, 0)
		<-h.done
	})
	return nil
}

func keyboardProc(nCode int32, wParam, lParam uintptr) uintptr {
	if nCode < 0 {
		r, _, _ := procCallNext.Call(0, uintptr(nCode), wParam, lParam)
		return r
	}
	kbMu.Lock()
	h := activeKB
	var swallow bool
	if h != nil {
		swallow = h.handle(wParam, lParam)
	}
	kbMu.Unlock()
	if swallow {
		return 1
	}
	r, _, _ := procCallNext.Call(0, uintptr(nCode), wParam, lParam)
	return r
}

func modifierVK(vk uint32) bool {
	switch vk {
	case 0x10, 0x11, 0x12, 0xA0, 0xA1, 0xA2, 0xA3, 0xA4, 0xA5:
		return true
	}
	return false
}

func (h *keyboardHook) modifiers() hotkey.Modifier {
	var m hotkey.Modifier
	if h.down[0x11] || h.down[0xA2] || h.down[0xA3] {
		m |= hotkey.Ctrl
	}
	if h.down[0x12] || h.down[0xA4] || h.down[0xA5] {
		m |= hotkey.Alt
	}
	if h.down[0x10] || h.down[0xA0] || h.down[0xA1] {
		m |= hotkey.Shift
	}
	return m
}

func (h *keyboardHook) handle(wParam, lParam uintptr) bool {
	var info kbdLLHookStruct
	var read uintptr
	err := windows.ReadProcessMemory(windows.CurrentProcess(), lParam,
		(*byte)(unsafe.Pointer(&info)), unsafe.Sizeof(info), &read)
	if err != nil || read < unsafe.Sizeof(info) || info.Flags&llkhfInjected != 0 {
		return false
	}
	vk := info.VkCode
	down := wParam == wmKeyDown || wParam == wmSysKeyDown
	up := wParam == wmKeyUp || wParam == wmSysKeyUp

	if modifierVK(vk) {
		if down {
			h.down[vk] = true
		} else if up {
			delete(h.down, vk)
			if h.active && h.mainDown {
				h.active = false
				if h.cb.OnUp != nil {
					h.cb.OnUp()
				}
			}
		}
		return false
	}

	if down {
		if h.mainDown && vk == h.chord.Key {
			return true
		}
		if h.active {
			return vk == h.chord.Key
		}
		if vk != h.chord.Key {
			return false
		}
		if h.modifiers() != h.chord.Modifiers {
			return false
		}
		fg, own := foregroundWindow()
		if fg == 0 || own {
			return false
		}
		h.active = true
		h.mainDown = true
		if h.cb.OnDown != nil {
			h.cb.OnDown(fg)
		}
		return true
	}

	if up && vk == h.chord.Key && h.mainDown {
		wasActive := h.active
		h.active = false
		h.mainDown = false
		if wasActive && h.cb.OnUp != nil {
			h.cb.OnUp()
		}
		return true
	}
	return false
}

func foregroundWindow() (uintptr, bool) {
	fg, _, _ := procGetForeground.Call()
	if fg == 0 {
		return 0, false
	}
	var pid uint32
	procGetWindowPID.Call(fg, uintptr(unsafe.Pointer(&pid)))
	return fg, pid == windows.GetCurrentProcessId()
}

var errNoKeyboardHook = errors.New("asr: keyboard hook unavailable")
