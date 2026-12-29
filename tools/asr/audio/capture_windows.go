//go:build windows

package audio

import (
	"fmt"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	clsctxAll               = 0x17
	coinitMultithreaded     = 0x0
	audioShareShared        = 0
	eCapture                = 1
	eConsole                = 0
	streamFlagsAutoConvert  = 0x80000000
	streamFlagsSrcDefault   = 0x08000000
	bufferFlagsSilent       = 0x2
	waveFormatPCM           = 1
	sampleRate              = 16000
	channels                = 1
	bitsPerSample           = 16
	blockAlign              = channels * bitsPerSample / 8
	bytesPerSecond          = sampleRate * blockAlign
	vtableIUnknownRelease   = 2
	vtableEnumDefaultDevice = 4
	vtableDeviceActivate    = 3
	vtableClientInitialize  = 3
	vtableClientStart       = 10
	vtableClientStop        = 11
	vtableClientGetService  = 14
	vtableCaptureGetBuffer  = 3
	vtableCaptureRelease    = 4
	vtableCaptureNextPacket = 5
	captureQueueSize        = 32
)

var (
	modOle32     = windows.NewLazySystemDLL("ole32.dll")
	modAvrt      = windows.NewLazySystemDLL("avrt.dll")
	procCoInit   = modOle32.NewProc("CoInitializeEx")
	procCoCreate = modOle32.NewProc("CoCreateInstance")
	procCoUninit = modOle32.NewProc("CoUninitialize")

	clsidMMDeviceEnumerator = windows.GUID{Data1: 0xBCDE0395, Data2: 0xE52F, Data3: 0x467C, Data4: [8]byte{0x8E, 0x3D, 0xC4, 0x57, 0x92, 0x91, 0x69, 0x2E}}
	iidIMMDeviceEnumerator  = windows.GUID{Data1: 0xA95664D2, Data2: 0x9614, Data3: 0x4F35, Data4: [8]byte{0xA7, 0x46, 0xDE, 0x8D, 0xB6, 0x36, 0x17, 0xE6}}
	iidIAudioClient         = windows.GUID{Data1: 0x1CB9AD4C, Data2: 0xDBFA, Data3: 0x4C32, Data4: [8]byte{0xB1, 0x78, 0xC2, 0xF5, 0x68, 0xA7, 0x03, 0xB2}}
	iidIAudioCaptureClient  = windows.GUID{Data1: 0xC8ADBD64, Data2: 0xE71E, Data3: 0x48A0, Data4: [8]byte{0xA4, 0xDE, 0x18, 0x5C, 0x39, 0x5C, 0xD3, 0x17}}
)

// NewCapture returns the Windows microphone implementation.
func NewCapture() Capture { return wasapiCapture{} }

type wasapiCapture struct{}

type waveFormatEx struct {
	FormatTag      uint16
	Channels       uint16
	SamplesPerSec  uint32
	AvgBytesPerSec uint32
	BlockAlign     uint16
	BitsPerSample  uint16
	CBSize         uint16
}

type stream struct {
	chunks chan []int16
	stop   chan struct{}
	done   chan struct{}
	once   sync.Once
	mu     sync.RWMutex
	err    error
}

func (s *stream) Chunks() <-chan []int16 { return s.chunks }
func (s *stream) Stop() {
	s.once.Do(func() { close(s.stop) })
}
func (s *stream) Err() error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.err
}

func (s *stream) setErr(err error) {
	if err == nil {
		return
	}
	s.mu.Lock()
	if s.err == nil {
		s.err = err
	}
	s.mu.Unlock()
}

func comCall(obj unsafe.Pointer, index int, args ...uintptr) uintptr {
	vtable := *(**[64]uintptr)(obj)
	fn := vtable[index]
	r, _, _ := syscall.SyscallN(fn, append([]uintptr{uintptr(obj)}, args...)...)
	return r
}

func failed(hr uintptr) bool { return int32(uint32(hr)) < 0 }

func hrError(what string, hr uintptr) error {
	return fmt.Errorf("%s: HRESULT 0x%08X", what, uint32(hr))
}

func release(obj unsafe.Pointer) {
	if obj != nil {
		comCall(obj, vtableIUnknownRelease)
	}
}

func (wasapiCapture) Start() (Stream, error) {
	s := &stream{
		chunks: make(chan []int16, captureQueueSize),
		stop:   make(chan struct{}),
		done:   make(chan struct{}),
	}
	ready := make(chan error, 1)
	go s.run(ready)
	if err := <-ready; err != nil {
		_ = err
		<-s.done
		return nil, err
	}
	return s, nil
}

func (s *stream) run(ready chan<- error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(s.done)
	defer close(s.chunks)

	hr, _, _ := procCoInit.Call(coinitMultithreaded, 0)
	if failed(hr) {
		err := hrError("CoInitializeEx", hr)
		ready <- err
		return
	}
	defer procCoUninit.Call()

	var enum unsafe.Pointer
	hr, _, _ = procCoCreate.Call(
		uintptr(unsafe.Pointer(&clsidMMDeviceEnumerator)), 0, clsctxAll,
		uintptr(unsafe.Pointer(&iidIMMDeviceEnumerator)), uintptr(unsafe.Pointer(&enum)),
	)
	runtime.KeepAlive(&clsidMMDeviceEnumerator)
	if failed(hr) || enum == nil {
		ready <- hrError("create audio device enumerator", hr)
		return
	}
	defer release(enum)

	var device unsafe.Pointer
	hr = comCall(enum, vtableEnumDefaultDevice, eCapture, eConsole, uintptr(unsafe.Pointer(&device)))
	if failed(hr) || device == nil {
		ready <- hrError("find default microphone", hr)
		return
	}
	defer release(device)

	var client unsafe.Pointer
	hr = comCall(device, vtableDeviceActivate,
		uintptr(unsafe.Pointer(&iidIAudioClient)), clsctxAll, 0, uintptr(unsafe.Pointer(&client)))
	if failed(hr) || client == nil {
		ready <- hrError("activate audio client", hr)
		return
	}
	defer release(client)

	format := waveFormatEx{
		FormatTag:      waveFormatPCM,
		Channels:       channels,
		SamplesPerSec:  sampleRate,
		AvgBytesPerSec: bytesPerSecond,
		BlockAlign:     blockAlign,
		BitsPerSample:  bitsPerSample,
	}
	flags := uintptr(streamFlagsAutoConvert | streamFlagsSrcDefault)
	hr = comCall(client, vtableClientInitialize, audioShareShared, flags, 0, 0, uintptr(unsafe.Pointer(&format)), 0)
	runtime.KeepAlive(&format)
	if failed(hr) {
		ready <- hrError("initialize shared capture client", hr)
		return
	}

	var capture unsafe.Pointer
	hr = comCall(client, vtableClientGetService,
		uintptr(unsafe.Pointer(&iidIAudioCaptureClient)), uintptr(unsafe.Pointer(&capture)))
	if failed(hr) || capture == nil {
		ready <- hrError("open audio capture service", hr)
		return
	}
	defer release(capture)

	hr = comCall(client, vtableClientStart)
	if failed(hr) {
		ready <- hrError("start microphone capture", hr)
		return
	}
	defer comCall(client, vtableClientStop)

	ready <- nil
	for {
		stopped := false
		select {
		case <-s.stop:
			stopped = true
		default:
		}
		if err := drainPackets(capture, s.chunks, s.stop); err != nil {
			s.setErr(err)
			return
		}
		if stopped {
			return
		}
		select {
		case <-s.stop:
			_ = drainPackets(capture, s.chunks, s.stop)
			return
		case <-time.After(10 * time.Millisecond):
		}
	}
}

func drainPackets(capture unsafe.Pointer, out chan<- []int16, stop <-chan struct{}) error {
	for {
		var frames uint32
		hr := comCall(capture, vtableCaptureNextPacket, uintptr(unsafe.Pointer(&frames)))
		if failed(hr) {
			return hrError("read capture packet size", hr)
		}
		if frames == 0 {
			return nil
		}
		var data unsafe.Pointer
		var got uint32
		var flags uint32
		var devPos, qpc uint64
		hr = comCall(capture, vtableCaptureGetBuffer,
			uintptr(unsafe.Pointer(&data)), uintptr(unsafe.Pointer(&got)),
			uintptr(unsafe.Pointer(&flags)),
			uintptr(unsafe.Pointer(&devPos)), uintptr(unsafe.Pointer(&qpc)))
		if failed(hr) {
			return hrError("read capture buffer", hr)
		}
		var samples []int16
		if got > 0 {
			samples = make([]int16, got)
			if data != nil && flags&bufferFlagsSilent == 0 {
				copy(samples, unsafe.Slice((*int16)(data), int(got)))
			}
		}
		hr = comCall(capture, vtableCaptureRelease, uintptr(got))
		if failed(hr) {
			return hrError("release capture buffer", hr)
		}
		if got > 0 {
			select {
			case out <- samples:
			case <-stop:
				return nil
			}
		}
	}
}
