//go:build windows

package input

import (
	"errors"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	whKeyboardLL  = 13
	whMouseLL     = 14
	wmKeyDown     = 0x0100
	wmKeyUp       = 0x0101
	wmSysKeyDown  = 0x0104
	wmSysKeyUp    = 0x0105
	wmMouseWheel  = 0x020A
	wmMouseHWheel = 0x020E
	pmNoRemove    = 0x0000
	wmAppStop     = 0x8000 + 1
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	shcore   = windows.NewLazySystemDLL("shcore.dll")

	procSetHook           = user32.NewProc("SetWindowsHookExW")
	procUnhook            = user32.NewProc("UnhookWindowsHookEx")
	procCallNext          = user32.NewProc("CallNextHookEx")
	procGetMessage        = user32.NewProc("GetMessageW")
	procTranslate         = user32.NewProc("TranslateMessage")
	procDispatch          = user32.NewProc("DispatchMessageW")
	procPeekMessage       = user32.NewProc("PeekMessageW")
	procPostThread        = user32.NewProc("PostThreadMessageW")
	procGetForeground     = user32.NewProc("GetForegroundWindow")
	procMonitorFromWindow = user32.NewProc("MonitorFromWindow")
	procMonitorFromPoint  = user32.NewProc("MonitorFromPoint")
	procGetMonitorInfo    = user32.NewProc("GetMonitorInfoW")
	procGetKeyboardLayout = user32.NewProc("GetKeyboardLayout")
	procMapVirtualKeyEx   = user32.NewProc("MapVirtualKeyExW")
	procGetDpiForMonitor  = shcore.NewProc("GetDpiForMonitor")

	hookCallback     uintptr
	hookCallbackOnce sync.Once
	activeSession    atomic.Pointer[session]
)

type keyHookStruct struct {
	vkCode    uint32
	scanCode  uint32
	flags     uint32
	time      uint32
	extraInfo uintptr
}

type mouseHookStruct struct {
	pt        point
	mouseData uint32
	flags     uint32
	time      uint32
	extraInfo uintptr
}

type point struct{ X, Y int32 }

type message struct {
	hwnd     uintptr
	message  uint32
	wParam   uintptr
	lParam   uintptr
	time     uint32
	pt       point
	lPrivate uint32
}

type session struct {
	mask    Mask
	post    func(func())
	deliver func(Event)

	mu       sync.Mutex
	queue    []Event
	draining bool
	stopped  bool

	stopOnce sync.Once
	threadID uint32
	ready    chan error
	done     chan struct{}
}

func start(mask Mask, post func(func()), deliver func(Event)) (Session, error) {
	s := &session{
		mask:    mask,
		post:    post,
		deliver: deliver,
		ready:   make(chan error, 1),
		done:    make(chan struct{}),
	}
	if !activeSession.CompareAndSwap(nil, s) {
		return nil, errors.New("input-visualizer: capture already running")
	}
	go s.loop()
	if err := <-s.ready; err != nil {
		activeSession.CompareAndSwap(s, nil)
		<-s.done
		return nil, err
	}
	return s, nil
}

func (s *session) loop() {
	runtime.LockOSThread()
	defer func() {
		runtime.UnlockOSThread()
		close(s.done)
	}()
	s.threadID = windows.GetCurrentThreadId()

	hookCallbackOnce.Do(func() {
		hookCallback = syscall.NewCallback(hookProc)
	})

	var msg message
	procPeekMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0, pmNoRemove)

	var keyboardHook, mouseHook uintptr
	var installErr error
	if s.mask&MaskKeyboard != 0 {
		h, _, err := procSetHook.Call(whKeyboardLL, hookCallback, 0, 0)
		if h == 0 {
			installErr = err
		} else {
			keyboardHook = h
		}
	}
	if installErr == nil && s.mask&MaskMouse != 0 {
		h, _, err := procSetHook.Call(whMouseLL, hookCallback, 0, 0)
		if h == 0 {
			installErr = err
		} else {
			mouseHook = h
		}
	}
	if installErr != nil {
		if keyboardHook != 0 {
			procUnhook.Call(keyboardHook)
		}
		if mouseHook != 0 {
			procUnhook.Call(mouseHook)
		}
		s.ready <- installErr
		return
	}
	defer func() {
		if keyboardHook != 0 {
			procUnhook.Call(keyboardHook)
		}
		if mouseHook != 0 {
			procUnhook.Call(mouseHook)
		}
	}()
	s.ready <- nil

	for {
		ret, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(ret) <= 0 {
			return
		}
		if msg.message == wmAppStop {
			return
		}
		procTranslate.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatch.Call(uintptr(unsafe.Pointer(&msg)))
	}
}

func hookProc(nCode int32, wParam, lParam uintptr) uintptr {
	if nCode >= 0 {
		if s := activeSession.Load(); s != nil {
			s.handle(uint32(wParam), lParam)
		}
	}
	r, _, _ := procCallNext.Call(0, uintptr(nCode), wParam, lParam)
	return r
}

func readHookStruct(lParam uintptr, dst unsafe.Pointer, size uintptr) bool {
	var read uintptr
	err := windows.ReadProcessMemory(windows.CurrentProcess(), lParam, (*byte)(dst), size, &read)
	return err == nil && read >= size
}

func (s *session) handle(msg uint32, lParam uintptr) {
	if s.mask&MaskKeyboard != 0 {
		if kind, ok := KeyboardMessageKind(msg); ok {
			var info keyHookStruct
			if !readHookStruct(lParam, unsafe.Pointer(&info), unsafe.Sizeof(info)) {
				return
			}
			if !IsInjected(info.flags, true) {
				s.enqueue(Event{
					At:   time.Now(),
					Kind: kind,
					Key:  Key{ID: KeyID{Scan: info.scanCode, Extended: info.flags&0x01 != 0}, VK: info.vkCode},
				})
			}
			return
		}
	}
	if s.mask&MaskMouse == 0 {
		return
	}
	if _, _, ok := MouseButtonMessage(msg); ok || isWheelMessage(msg) {
		var info mouseHookStruct
		if !readHookStruct(lParam, unsafe.Pointer(&info), unsafe.Sizeof(info)) {
			return
		}
		if IsInjected(info.flags, false) {
			return
		}
		if button, kind, ok := MouseButtonMessage(msg); ok {
			s.enqueue(Event{At: time.Now(), Kind: kind, Button: button, Point: Point{int(info.pt.X), int(info.pt.Y)}})
			return
		}
		horizontal, delta, ok := WheelMessage(msg, info.mouseData)
		if !ok {
			return
		}
		ev := Event{At: time.Now(), Kind: Wheel, Point: Point{int(info.pt.X), int(info.pt.Y)}}
		if horizontal {
			ev.WheelX = delta
		} else {
			ev.WheelY = delta
		}
		s.enqueue(ev)
	}
}

func isWheelMessage(msg uint32) bool {
	return msg == wmMouseWheel || msg == wmMouseHWheel
}

func (s *session) enqueue(ev Event) {
	s.mu.Lock()
	if s.stopped {
		s.mu.Unlock()
		return
	}
	s.queue = append(s.queue, ev)
	schedule := !s.draining
	if schedule {
		s.draining = true
	}
	s.mu.Unlock()
	if schedule {
		s.post(s.drain)
	}
}

func (s *session) drain() {
	s.mu.Lock()
	if s.stopped {
		s.draining = false
		s.queue = nil
		s.mu.Unlock()
		return
	}
	events := s.queue
	s.queue = nil
	s.draining = false
	s.mu.Unlock()
	for _, ev := range events {
		s.mu.Lock()
		stopped := s.stopped
		s.mu.Unlock()
		if stopped {
			return
		}
		if ev.Kind == KeyDown || ev.Kind == KeyUp {
			ev.Key = ResolveKeyFor(ev.Key.VK, ev.Key.ID.Scan, ev.Key.ID.Extended)
		}
		s.deliver(ev)
	}
}

func (s *session) Stop() {
	s.stopOnce.Do(func() {
		activeSession.CompareAndSwap(s, nil)
		s.mu.Lock()
		s.stopped = true
		s.queue = nil
		s.mu.Unlock()
		if s.threadID != 0 {
			procPostThread.Call(uintptr(s.threadID), wmAppStop, 0, 0)
		}
		<-s.done
	})
}

func layoutChar(vk uint32) string {
	hwnd, _, _ := procGetForeground.Call()
	var pid uint32
	tid, _ := windows.GetWindowThreadProcessId(windows.HWND(hwnd), &pid)
	layout, _, _ := procGetKeyboardLayout.Call(uintptr(tid))
	result, _, _ := procMapVirtualKeyEx.Call(uintptr(vk), 2, layout)
	if result == 0 || result&0x80000000 != 0 {
		return ""
	}
	return NormalizeChar(rune(result & 0xFFFF))
}

type rect32 struct{ Left, Top, Right, Bottom int32 }

type monitorInfo struct {
	size    uint32
	monitor rect32
	work    rect32
	flags   uint32
}

func monitorInfoFor(handle uintptr) (Monitor, bool) {
	if handle == 0 {
		return Monitor{}, false
	}
	var info monitorInfo
	info.size = uint32(unsafe.Sizeof(info))
	r, _, _ := procGetMonitorInfo.Call(handle, uintptr(unsafe.Pointer(&info)))
	if r == 0 {
		return Monitor{}, false
	}
	dpi := 96
	var dx, dy uint32
	if dr, _, _ := procGetDpiForMonitor.Call(handle, 0, uintptr(unsafe.Pointer(&dx)), uintptr(unsafe.Pointer(&dy))); dr == 0 && dx != 0 {
		dpi = int(dx)
	}
	return Monitor{
		ID: int64(handle),
		Bounds: Rect{
			X: int(info.monitor.Left), Y: int(info.monitor.Top),
			Width:  int(info.monitor.Right - info.monitor.Left),
			Height: int(info.monitor.Bottom - info.monitor.Top),
		},
		Work: Rect{
			X: int(info.work.Left), Y: int(info.work.Top),
			Width:  int(info.work.Right - info.work.Left),
			Height: int(info.work.Bottom - info.work.Top),
		},
		DPI: dpi,
	}, true
}

// ForegroundMonitor reports the monitor nearest the foreground window.
func ForegroundMonitor() (Monitor, bool) {
	hwnd, _, _ := procGetForeground.Call()
	h, _, _ := procMonitorFromWindow.Call(hwnd, 2) // MONITOR_DEFAULTTONEAREST
	return monitorInfoFor(h)
}

// MonitorAtPoint reports the monitor nearest a physical screen point.
func MonitorAtPoint(x, y int) (Monitor, bool) {
	packed := uintptr(uint32(int32(x))) | uintptr(uint32(int32(y)))<<32
	h, _, _ := procMonitorFromPoint.Call(packed, 2)
	return monitorInfoFor(h)
}

// MonitorByID returns physical details for a monitor handle.
func MonitorByID(id int64) (Monitor, bool) {
	return monitorInfoFor(uintptr(id))
}
