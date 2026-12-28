//go:build windows

package windows

import (
	"log"
	"os"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	ole32    = windows.NewLazySystemDLL("ole32.dll")
	oleaut32 = windows.NewLazySystemDLL("oleaut32.dll")

	procCoCreateInstance = ole32.NewProc("CoCreateInstance")
	procSysFreeString    = oleaut32.NewProc("SysFreeString")
	procVariantClear     = oleaut32.NewProc("VariantClear")

	procSafeArrayAccessData   = oleaut32.NewProc("SafeArrayAccessData")
	procSafeArrayUnaccessData = oleaut32.NewProc("SafeArrayUnaccessData")
	procSafeArrayDestroy      = oleaut32.NewProc("SafeArrayDestroy")
	procSafeArrayGetLBound    = oleaut32.NewProc("SafeArrayGetLBound")
	procSafeArrayGetUBound    = oleaut32.NewProc("SafeArrayGetUBound")

	// Kept for the process lifetime: releasing it drops the client-listening
	// state that lazy accessibility providers wait for.
	automation unsafe.Pointer
	// The control view walker, kept for the ancestor walk.
	controlWalker unsafe.Pointer

	focusHandlerVtable = [4]uintptr{
		syscall.NewCallback(handlerQueryInterface),
		syscall.NewCallback(handlerAddRef),
		syscall.NewCallback(handlerRelease),
		syscall.NewCallback(handlerFocusChanged),
	}
	focusHandler = struct{ vtable *[4]uintptr }{&focusHandlerVtable}
)

// verboseLog traces every COM step of the read. Set QTOOLBAR_DEBUG=1 to turn
// it on; the selection result is logged either way.
var verboseLog = os.Getenv("QTOOLBAR_DEBUG") != ""

func logVerbosef(format string, args ...any) {
	if verboseLog {
		log.Printf("selection: "+format, args...)
	}
}

const (
	clsctxInprocServer = 1
	coinitApartment    = 2
)

var (
	clsidCUIAutomation = windows.GUID{
		Data1: 0xFF48DBA4, Data2: 0x60EF, Data3: 0x4201,
		Data4: [8]byte{0xAA, 0x87, 0x54, 0x10, 0x3E, 0xEF, 0x59, 0x4E},
	}
	iidIUIAutomation = windows.GUID{
		Data1: 0x30CBE57D, Data2: 0xD9D0, Data3: 0x452A,
		Data4: [8]byte{0xAB, 0x13, 0x7A, 0xC5, 0xAC, 0x48, 0x25, 0xEE},
	}
	iidIUnknown = windows.GUID{
		Data4: [8]byte{0xC0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46},
	}
	iidIAgileObject = windows.GUID{
		Data1: 0x94EA2B94, Data2: 0xE9CC, Data3: 0x49E0,
		Data4: [8]byte{0xC0, 0xFF, 0xEE, 0x64, 0xCA, 0x8F, 0x5B, 0x90},
	}
	// IID_IUIAutomationFocusChangedEventHandler
	iidFocusChangedHandler = windows.GUID{
		Data1: 0xC270F6B5, Data2: 0x5C69, Data3: 0x4290,
		Data4: [8]byte{0x97, 0x45, 0x7A, 0x7F, 0x97, 0x16, 0x94, 0x68},
	}
)

const (
	sOK          = 0
	eNoInterface = 0x80004002
	ePointAddr   = 0x80004003
	eFail        = 0x80004005
)

// The handler is stateless, so it claims IAgileObject and COM calls it
// directly instead of marshalling events onto our non-pumping STA thread.
func handlerQueryInterface(this uintptr, riid *windows.GUID, ppv unsafe.Pointer) uintptr {
	if riid == nil || ppv == nil {
		log.Printf("selection: QI invalid args this=%#x riid=%p ppv=%p", this, riid, ppv)
		return eNoInterface
	}
	logVerbosef("uia: QI this=%#x riid=%v", this, *riid)
	if *riid != iidIUnknown && *riid != iidIAgileObject && *riid != iidFocusChangedHandler {
		logVerbosef("uia: QI rejected this=%#x riid=%v", this, *riid)
		return eNoInterface
	}
	*(*uintptr)(ppv) = this
	return sOK
}

func handlerAddRef(this uintptr) uintptr {
	logVerbosef("uia: AddRef this=%#x", this)
	return 2
}

func handlerRelease(this uintptr) uintptr {
	logVerbosef("uia: Release this=%#x", this)
	return 1
}

// handlerFocusChanged is a no-op callback. Registering it is what makes
// UiaClientsAreListening report true, which in turn makes Chromium, Electron,
// Firefox and Qt build their accessibility tree for selection reads.
func handlerFocusChanged(this, element uintptr) uintptr {
	logVerbosef("uia: focus changed this=%#x element=%#x", this, element)
	return sOK
}

// initAutomation creates the UIA client once and registers a focus handler so
// it counts as a listener. Registering any handler is what makes
// UiaClientsAreListening() true, which in turn makes Chromium, Electron,
// Firefox and Qt build their accessibility tree; without it those apps expose
// no TextPattern at all.
func initAutomation() bool {
	if automation != nil {
		return true
	}

	thread := windows.GetCurrentThreadId()
	log.Printf("selection: UIA init thread=%d", thread)
	var p unsafe.Pointer
	hr, _, _ := procCoCreateInstance.Call(
		uintptr(unsafe.Pointer(&clsidCUIAutomation)), 0, clsctxInprocServer,
		uintptr(unsafe.Pointer(&iidIUIAutomation)), uintptr(unsafe.Pointer(&p)),
	)
	logVerbosef("CoCreateInstance IUIAutomation hr=%#x ok=%v", uint32(hr), p != nil)
	if failed(hr) || p == nil {
		log.Printf("selection: CoCreateInstance failed hr=%#x thread=%d", uint32(hr), thread)
		return false
	}
	automation = p
	log.Printf("selection: UIA automation ready ptr=%p thread=%d", p, thread)

	hr = comCall(automation, automationAddFocusChangedEventHandler, 0, uintptr(unsafe.Pointer(&focusHandler)))
	if failed(hr) {
		// Without the handler lazily enabled providers stay dark; already
		// enabled apps still work, so this is not fatal.
		log.Printf("selection: AddFocusChangedEventHandler hr=%#x thread=%d", uint32(hr), thread)
		return true
	}
	log.Printf("selection: UIA focus handler registered thread=%d", thread)
	return true
}

func comCall(obj unsafe.Pointer, index int, args ...uintptr) uintptr {
	if obj == nil {
		log.Printf("selection: COM call with nil object index=%d", index)
		return ePointAddr
	}
	vtable := *(**[64]uintptr)(obj)
	if vtable == nil {
		log.Printf("selection: COM call with nil vtable obj=%p index=%d", obj, index)
		return ePointAddr
	}
	if index < 0 || index >= len(vtable) {
		log.Printf("selection: COM call bad index=%d obj=%p", index, obj)
		return eFail
	}
	fn := vtable[index]
	if fn == 0 {
		log.Printf("selection: COM call nil method obj=%p index=%d", obj, index)
		return eFail
	}
	if verboseLog {
		logVerbosef("uia: COM call obj=%p index=%d fn=%#x args=%d thread=%d", obj, index, fn, len(args), windows.GetCurrentThreadId())
	}
	r, _, _ := syscall.SyscallN(fn, append([]uintptr{uintptr(obj)}, args...)...)
	if verboseLog {
		logVerbosef("uia: COM call obj=%p index=%d hr=%#x thread=%d", obj, index, uint32(r), windows.GetCurrentThreadId())
	}
	return r
}

func failed(hr uintptr) bool { return int32(uint32(hr)) < 0 }
