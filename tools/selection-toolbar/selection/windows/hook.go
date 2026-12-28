//go:build windows

// Package windows is the Windows half of the platform seam: a low-level mouse
// hook and a UI Automation event handler that notice selections, and the
// readers that turn one into text. It must not import internal/platform,
// which wires it.
package windows

import (
	"log"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"my-tools/tools/selection-toolbar/selection/placement"
)

const (
	whMouseLL        = 14
	wmLeftButtonDown = 0x0201
	wmLeftButtonUp   = 0x0202
)

var (
	procHook = user32.NewProc("SetWindowsHookExW")
	procNext = user32.NewProc("CallNextHookEx")
	procGet  = user32.NewProc("GetMessageW")
	procXlat = user32.NewProc("TranslateMessage")
	procDisp = user32.NewProc("DispatchMessageW")
	procPos  = user32.NewProc("GetCursorPos")
)

type mousePoint struct{ X, Y int32 }

type windowMessage struct {
	hwnd     uintptr
	message  uint32
	wParam   uintptr
	lParam   uintptr
	time     uint32
	pt       mousePoint
	lPrivate uint32
}

type release struct {
	x, y int
	at   time.Time
}

var (
	hookOnce      sync.Once
	enabled       atomic.Bool
	hookJobs      chan captureRequest
	hookOnText    func(captureResult)
	hookState     clickState
	hookMu        sync.Mutex
	hookCb        uintptr
	hookOnRelease func(x, y int, at time.Time)
	releaseJobs   chan release
	captureGate   gate

	// gesturesOff is the settings switch for the mouse trigger. The zero value
	// leaves gestures on, so nothing has to arm it before the first click.
	gesturesOff atomic.Bool
)

// SetGesture turns the mouse trigger on or off. The hook stays installed
// either way: the toolbar still needs the releases to dismiss itself.
func SetGesture(on bool) {
	if gesturesOff.Swap(!on) != !on {
		log.Printf("selection: gesture trigger=%v", on)
	}
}

// Start installs a low-level mouse hook that notices drag selections and
// reports selected text. The hook callback only classifies the gesture; every
// read runs on another goroutine so a slow app can never stall the mouse.
func Start(onSelect func(string, placement.Rect, bool)) {
	log.Printf("selection: hook start")
	var listener func(captureResult)
	if onSelect != nil {
		listener = func(result captureResult) {
			onSelect(result.text, result.bounds, result.hasBounds)
		}
	}
	hookMu.Lock()
	hookOnText = listener
	hookMu.Unlock()
	enabled.Store(true)
	hookOnce.Do(func() {
		hookJobs = make(chan captureRequest, 4)
		log.Printf("selection: hook starting worker and loop")
		go worker()
		go loop()
	})
}

func Stop() {
	log.Printf("selection: hook stop")
	enabled.Store(false)
	hookMu.Lock()
	hookOnText = nil
	hookOnRelease = nil
	hookMu.Unlock()
}

// requestCapture queues a read, replacing one already queued: only the newest
// gesture matters.
func requestCapture(req captureRequest) {
	jobs := hookJobs
	if jobs == nil {
		log.Printf("selection: capture dropped: hook not started reason=%s", req.reason)
		return
	}
	logVerbosef("request queued reason=%s explicit=%v", req.reason, req.explicit())
	select {
	case jobs <- req:
	default:
		logVerbosef("request queue full, replacing queued capture reason=%s", req.reason)
		select {
		case <-jobs:
		default:
		}
		select {
		case jobs <- req:
		default:
			log.Printf("selection: capture dropped: queue full reason=%s", req.reason)
		}
	}
}

// OnRelease reports every left-button release, wherever it happens, so a
// window shown at the cursor can tell a click on it from a click away.
func OnRelease(fn func(x, y int, at time.Time)) {
	if fn == nil {
		log.Printf("selection: release listener cleared")
	} else {
		log.Printf("selection: release listener set")
	}
	hookMu.Lock()
	defer hookMu.Unlock()
	hookOnRelease = fn
	if releaseJobs == nil {
		releaseJobs = make(chan release, 8)
		go releaseWorker(releaseJobs)
	}
}

func releaseWorker(jobs <-chan release) {
	for ev := range jobs {
		hookMu.Lock()
		fn := hookOnRelease
		hookMu.Unlock()
		if fn != nil {
			logVerbosef("release dispatch (%d,%d)", ev.x, ev.y)
			fn(ev.x, ev.y, ev.at)
		}
	}
}

func loop() {
	runtime.LockOSThread()
	thread := windows.GetCurrentThreadId()
	log.Printf("selection: hook loop thread=%d", thread)
	defer func() {
		log.Printf("selection: hook loop exit thread=%d", thread)
		runtime.UnlockOSThread()
	}()

	hookCb = syscall.NewCallback(mouseProc)
	h, _, err := procHook.Call(whMouseLL, hookCb, 0, 0)
	if h == 0 {
		log.Printf("selection: SetWindowsHookEx failed: %v", err)
		return
	}
	log.Printf("selection: hook installed handle=%#x cb=%#x thread=%d", h, hookCb, thread)

	var msg windowMessage
	for {
		ret, _, callErr := procGet.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(ret) <= 0 {
			log.Printf("selection: hook message loop end ret=%d err=%v thread=%d", int32(ret), callErr, thread)
			return
		}
		procXlat.Call(uintptr(unsafe.Pointer(&msg)))
		procDisp.Call(uintptr(unsafe.Pointer(&msg)))
	}
}

func mouseProc(nCode int32, wParam uintptr, lParam uintptr) uintptr {
	if nCode < 0 {
		r, _, _ := procNext.Call(0, uintptr(nCode), wParam, lParam)
		return r
	}

	if p, ok := cursorPos(); ok {
		switch wParam {
		case wmLeftButtonDown:
			now := time.Now()
			hookMu.Lock()
			hookState.Press(p, now)
			hookMu.Unlock()
			logVerbosef("hook left down (%d,%d)", p.X, p.Y)
		case wmLeftButtonUp:
			now := time.Now()
			hookMu.Lock()
			trigger := hookState.Release(p, now)
			down, _ := hookState.Gesture()
			releases := releaseJobs
			hookMu.Unlock()
			logVerbosef("hook left up (%d,%d) trigger=%v gesture=%v", p.X, p.Y, trigger, !gesturesOff.Load())
			if trigger && !gesturesOff.Load() {
				log.Printf("selection: gesture trigger (%d,%d)", p.X, p.Y)
				requestCapture(captureRequest{
					point:    p,
					start:    down,
					hasPoint: true,
					hasStart: true,
					reason:   reasonGesture,
					at:       now,
				})
			}
			if releases != nil {
				select {
				case releases <- release{x: p.X, y: p.Y, at: now}:
					logVerbosef("release queued (%d,%d)", p.X, p.Y)
				default:
					log.Printf("selection: release queue full (%d,%d)", p.X, p.Y)
				}
			}
		}
	}

	r, _, _ := procNext.Call(0, uintptr(nCode), wParam, lParam)
	return r
}

func cursorPos() (point, bool) {
	var p mousePoint
	r, _, _ := procPos.Call(uintptr(unsafe.Pointer(&p)))
	return point{int(p.X), int(p.Y)}, r != 0
}

func worker() {
	runtime.LockOSThread()
	thread := windows.GetCurrentThreadId()
	log.Printf("selection: worker thread=%d", thread)
	defer func() {
		log.Printf("selection: worker exit thread=%d", thread)
		runtime.UnlockOSThread()
	}()

	if err := windows.CoInitializeEx(0, coinitApartment); err != nil {
		log.Printf("selection: CoInitializeEx: %v", err)
		return
	}
	logVerbosef("CoInitializeEx ok thread=%d", thread)
	initAutomation()

	for req := range hookJobs {
		if !enabled.Load() {
			logVerbosef("selection: request skipped, disabled (%s)", req.reason)
			continue
		}
		if !admit(req, time.Now()) {
			logVerbosef("selection: skipped, suppressed (%s)", req.reason)
			continue
		}
		if ownWindowFocused() {
			logVerbosef("selection: skipped, own window focused (%s)", req.reason)
			continue
		}
		log.Printf("selection: capture start reason=%s thread=%d", req.reason, thread)

		result, tier, err := readSelectionAt(req)
		if err != nil && req.reason == reasonGesture {
			// A lazily enabled provider builds its tree asynchronously; the
			// click that woke it up usually finds nothing yet.
			logVerbosef("selection: retrying gesture read after 150ms: %v", err)
			time.Sleep(150 * time.Millisecond)
			result, tier, err = readSelectionAt(req)
		}
		if err != nil {
			// "Nothing selected" is the ordinary outcome of a click or a caret move;
			// anything else is a reader that should have worked and did not.
			if err == errNoTextPattern || err == errNoSelection {
				logVerbosef("selection: nothing selected (%s)", req.reason)
			} else {
				log.Printf("selection: %v (%s)", err, req.reason)
			}
			continue
		}
		if !result.hasBounds && req.hasStart {
			if bounds, ok := gestureBounds(req.start, req.point); ok {
				result.bounds, result.hasBounds = bounds, true
			}
		}
		if result.text == "" {
			logVerbosef("selection: skipped, empty text (%s)", req.reason)
			continue
		}
		if !req.explicit() && !captureGate.Allow(result.text, time.Now()) {
			logVerbosef("selection: skipped, repeat (%s)", req.reason)
			continue
		}

		suppressFor(emitWindow)
		logVerbosef("selection: read in %s (%s)", time.Since(req.at).Round(time.Millisecond), req.reason)
		logSelectionResult(tier, req.reason, result.text)
		if req.reply != nil {
			logVerbosef("selection: replying to explicit request len=%d", len(result.text))
			req.reply(result)
			continue
		}
		hookMu.Lock()
		cb := hookOnText
		hookMu.Unlock()
		if cb != nil {
			logVerbosef("selection: emitting to listener len=%d", len(result.text))
			cb(result)
		} else {
			log.Printf("selection: text dropped, no listener len=%d", len(result.text))
		}
	}
}

func ownWindowFocused() bool {
	hwnd := windows.GetForegroundWindow()
	if hwnd == 0 {
		return false
	}
	var pid uint32
	windows.GetWindowThreadProcessId(hwnd, &pid)
	return pid == windows.GetCurrentProcessId()
}
