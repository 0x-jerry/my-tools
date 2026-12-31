//go:build windows

package encoding

import (
	"fmt"
	"image"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

var (
	mfOnce sync.Once
	mfErr  error

	mfplat      = syscall.NewLazyDLL("mfplat.dll")
	mfreadwrite = syscall.NewLazyDLL("mfreadwrite.dll")
	ole32       = syscall.NewLazyDLL("ole32.dll")

	procMFStartup                 = mfplat.NewProc("MFStartup")
	procMFCreateAttributes        = mfplat.NewProc("MFCreateAttributes")
	procMFCreateMediaType         = mfplat.NewProc("MFCreateMediaType")
	procMFCreateSample            = mfplat.NewProc("MFCreateSample")
	procMFCreateMemoryBuffer      = mfplat.NewProc("MFCreateMemoryBuffer")
	procMFCreateSinkWriterFromURL = mfreadwrite.NewProc("MFCreateSinkWriterFromURL")
	procCoInitializeEx            = ole32.NewProc("CoInitializeEx")
	procCoUninitialize            = ole32.NewProc("CoUninitialize")
)

type guid struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

func mfGUID(fourcc uint32) guid {
	return guid{fourcc, 0, 0x10, [8]byte{0x80, 0, 0, 0xaa, 0, 0x38, 0x9b, 0x71}}
}

var (
	mfMTMajorType        = guid{0x48eba18e, 0xf8c9, 0x4687, [8]byte{0xbf, 0x11, 0x0a, 0x74, 0xc9, 0xf9, 0x6a, 0x8f}}
	mfMTSubtype          = guid{0xf7e34c9a, 0x42e8, 0x4714, [8]byte{0xb7, 0x4b, 0xcb, 0x29, 0xd7, 0x2c, 0x35, 0xe5}}
	mfMTAvgBitrate       = guid{0x20332624, 0xfb0d, 0x4d9e, [8]byte{0xbd, 0x0d, 0xcb, 0xf6, 0x78, 0x6c, 0x10, 0x2e}}
	mfMTInterlaceMode    = guid{0xe2724bb8, 0xe676, 0x4806, [8]byte{0xb4, 0xb2, 0xa8, 0xd6, 0xef, 0xb4, 0x4c, 0xcd}}
	mfMTFrameSize        = guid{0x1652c33d, 0xd6b2, 0x4012, [8]byte{0xb8, 0x34, 0x72, 0x03, 0x08, 0x49, 0xa3, 0x7d}}
	mfMTFrameRate        = guid{0xc459a2e8, 0x3d2c, 0x4e44, [8]byte{0xb1, 0x32, 0xfe, 0xe5, 0x15, 0x6c, 0x7b, 0xb0}}
	mfMTPixelAspectRatio = guid{0xc6376a1e, 0x8d0a, 0x4027, [8]byte{0xbe, 0x45, 0x6d, 0x9a, 0x0a, 0xd3, 0x9b, 0xb6}}
	mfMTDefaultStride    = guid{0x644b4e48, 0x1e02, 0x4516, [8]byte{0xb0, 0xeb, 0xc0, 0x1c, 0xa9, 0xd4, 0x9a, 0xc6}}
	mfMTMPEG2Profile     = guid{0xad76a80b, 0x2d5c, 0x4e0b, [8]byte{0xb3, 0x75, 0x64, 0xe5, 0x20, 0x13, 0x70, 0x36}}
	mfMTVideoPrimaries   = guid{0xdbfbe4d7, 0x0740, 0x4ee0, [8]byte{0x81, 0x92, 0x85, 0x0a, 0xb0, 0xe2, 0x19, 0x35}}
	mfMTTransferFunction = guid{0x5fb0fce9, 0xbe5c, 0x4935, [8]byte{0xa8, 0x11, 0xec, 0x83, 0x8f, 0x8e, 0xed, 0x93}}
	mfMTYUVMatrix        = guid{0x3e23d450, 0x2c75, 0x4d25, [8]byte{0xa0, 0x0e, 0xb9, 0x16, 0x70, 0xd1, 0x23, 0x27}}
	mfMTNominalRange     = guid{0xc21b8ee5, 0xb956, 0x4071, [8]byte{0x8d, 0xaf, 0x32, 0x5e, 0xdf, 0x5c, 0xab, 0x11}}
	mfReadwriteHardware  = guid{0xa634a91c, 0x822b, 0x41b9, [8]byte{0xa4, 0x94, 0x4d, 0xe4, 0x64, 0x36, 0x12, 0xb0}}
	mfTranscodeContainer = guid{0x150ff23f, 0x4abc, 0x478b, [8]byte{0xac, 0x4f, 0xe1, 0x91, 0x6f, 0xba, 0x1c, 0xca}}
	mfContainerMPEG4     = guid{0xdc6cd05d, 0xb9d0, 0x40ef, [8]byte{0xbd, 0x35, 0xfa, 0x62, 0x2c, 0x1a, 0xb2, 0x8a}}

	mfMediaTypeVideo  = mfGUID(0x73646976)
	mfVideoFormatH264 = mfGUID(0x34363248)
	mfVideoFormatNV12 = mfGUID(0x3231564e)
)

const (
	comRelease = 2

	attrSetUINT32 = 21
	attrSetUINT64 = 22
	attrSetGUID   = 24

	writerAddStream         = 3
	writerSetInputMediaType = 4
	writerBeginWriting      = 5
	writerWriteSample       = 6
	writerFinalize          = 11

	sampleSetTime     = 36
	sampleSetDuration = 38
	sampleAddBuffer   = 42

	bufferLock             = 3
	bufferUnlock           = 4
	bufferSetCurrentLength = 6

	mfCodecNotFound = 0xc00d5212
)

func failed(hr uintptr) bool { return int32(uint32(hr)) < 0 }

func cptr(a uintptr) unsafe.Pointer { return *(*unsafe.Pointer)(unsafe.Pointer(&a)) }

//go:uintptrescapes
func call(obj uintptr, i int, args ...uintptr) uintptr {
	vtbl := *(*uintptr)(cptr(obj))
	fn := *(*uintptr)(cptr(vtbl + uintptr(i)*unsafe.Sizeof(uintptr(0))))
	r, _, _ := syscall.SyscallN(fn, append([]uintptr{obj}, args...)...)
	return r
}

func free(p *uintptr) {
	if *p != 0 {
		call(*p, comRelease)
		*p = 0
	}
}

func loadMF() error {
	mfOnce.Do(func() {
		for _, p := range []*syscall.LazyProc{procMFStartup, procMFCreateAttributes, procMFCreateMediaType, procMFCreateSample,
			procMFCreateMemoryBuffer, procMFCreateSinkWriterFromURL, procCoInitializeEx, procCoUninitialize} {
			if err := p.Find(); err != nil {
				mfErr = fmt.Errorf("%w: %v", ErrUnsupported, err)
				return
			}
		}
		const mfVersion, mfStartupFull = 0x00020070, 0
		if hr, _, _ := procMFStartup.Call(mfVersion, mfStartupFull); failed(hr) {
			mfErr = fmt.Errorf("%w: MFStartup 0x%08X", ErrUnsupported, uint32(hr))
		}
	})
	return mfErr
}

type attr struct {
	key   *guid
	guid  *guid
	value uint64
	wide  bool
}

func setAttrs(obj uintptr, as ...attr) error {
	for _, a := range as {
		var hr uintptr
		switch {
		case a.guid != nil:
			hr = call(obj, attrSetGUID, uintptr(unsafe.Pointer(a.key)), uintptr(unsafe.Pointer(a.guid)))
		case a.wide:
			hr = call(obj, attrSetUINT64, uintptr(unsafe.Pointer(a.key)), uintptr(a.value))
		default:
			hr = call(obj, attrSetUINT32, uintptr(unsafe.Pointer(a.key)), uintptr(uint32(a.value)))
		}
		if failed(hr) {
			return fmt.Errorf("screen-recorder: Media Foundation attribute 0x%08X", uint32(hr))
		}
	}
	return nil
}

func mediaType(as ...attr) (uintptr, error) {
	var t uintptr
	if hr, _, _ := procMFCreateMediaType.Call(uintptr(unsafe.Pointer(&t))); failed(hr) {
		return 0, fmt.Errorf("screen-recorder: MFCreateMediaType 0x%08X", uint32(hr))
	}
	if err := setAttrs(t, as...); err != nil {
		free(&t)
		return 0, err
	}
	return t, nil
}

type mfEncoder struct {
	opts          Options
	writer        uintptr
	pendingSample uintptr
	pendingBuf    uintptr
	pendingAt     int64
	coInit        bool
	done          bool
}

func New(path string, opts Options) (Encoder, error) {
	if opts.Width <= 0 || opts.Height <= 0 || opts.Width%2 != 0 || opts.Height%2 != 0 ||
		opts.FrameRate <= 0 || opts.Bitrate <= 0 {
		return nil, fmt.Errorf("%w: %+v", ErrInvalid, opts)
	}
	if err := loadMF(); err != nil {
		return nil, err
	}
	const coinitMultithreaded = 0
	hr, _, _ := procCoInitializeEx.Call(0, coinitMultithreaded)
	if failed(hr) {
		return nil, fmt.Errorf("%w: CoInitializeEx 0x%08X", ErrUnsupported, uint32(hr))
	}
	s := &mfEncoder{opts: opts, coInit: true}
	if err := s.open(path); err != nil {
		s.Abort()
		return nil, err
	}
	return s, nil
}

func (e *mfEncoder) open(path string) error {
	var attrs uintptr
	if hr, _, _ := procMFCreateAttributes.Call(uintptr(unsafe.Pointer(&attrs)), 2); failed(hr) {
		return fmt.Errorf("screen-recorder: MFCreateAttributes 0x%08X", uint32(hr))
	}
	defer free(&attrs)
	if err := setAttrs(attrs, attr{key: &mfReadwriteHardware, value: 1}, attr{key: &mfTranscodeContainer, guid: &mfContainerMPEG4}); err != nil {
		return err
	}
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	if hr, _, _ := procMFCreateSinkWriterFromURL.Call(uintptr(unsafe.Pointer(p)), 0, attrs, uintptr(unsafe.Pointer(&e.writer))); failed(hr) {
		return fmt.Errorf("screen-recorder: cannot create MP4 writer: 0x%08X", uint32(hr))
	}
	const progressive, bt709Primaries, bt709Transfer, bt709Matrix, range16to235, h264High = 2, 2, 5, 1, 2, 100
	size := uint64(e.opts.Width)<<32 | uint64(e.opts.Height)
	rate := uint64(e.opts.FrameRate)<<32 | 1
	common := []attr{
		{key: &mfMTMajorType, guid: &mfMediaTypeVideo},
		{key: &mfMTInterlaceMode, value: progressive},
		{key: &mfMTFrameSize, value: size, wide: true},
		{key: &mfMTFrameRate, value: rate, wide: true},
		{key: &mfMTPixelAspectRatio, value: 1<<32 | 1, wide: true},
	}
	out, err := mediaType(append(common,
		attr{key: &mfMTSubtype, guid: &mfVideoFormatH264},
		attr{key: &mfMTAvgBitrate, value: uint64(e.opts.Bitrate)},
		attr{key: &mfMTMPEG2Profile, value: h264High},
		attr{key: &mfMTVideoPrimaries, value: bt709Primaries},
		attr{key: &mfMTTransferFunction, value: bt709Transfer},
		attr{key: &mfMTYUVMatrix, value: bt709Matrix},
		attr{key: &mfMTNominalRange, value: range16to235})...)
	if err != nil {
		return err
	}
	defer free(&out)
	var stream uint32
	if hr := call(e.writer, writerAddStream, out, uintptr(unsafe.Pointer(&stream))); failed(hr) {
		if uint32(hr) == mfCodecNotFound {
			return fmt.Errorf("%w: H.264 codec (0x%08X)", ErrNoCodec, uint32(hr))
		}
		return fmt.Errorf("screen-recorder: cannot add H.264 stream: 0x%08X", uint32(hr))
	}
	in, err := mediaType(append(common,
		attr{key: &mfMTSubtype, guid: &mfVideoFormatNV12},
		attr{key: &mfMTDefaultStride, value: uint64(e.opts.Width)},
		attr{key: &mfMTVideoPrimaries, value: bt709Primaries},
		attr{key: &mfMTTransferFunction, value: bt709Transfer},
		attr{key: &mfMTYUVMatrix, value: bt709Matrix},
		attr{key: &mfMTNominalRange, value: range16to235})...)
	if err != nil {
		return err
	}
	defer free(&in)
	if hr := call(e.writer, writerSetInputMediaType, uintptr(stream), in, 0); failed(hr) {
		if uint32(hr) == mfCodecNotFound {
			return fmt.Errorf("%w: H.264 codec (0x%08X)", ErrNoCodec, uint32(hr))
		}
		return fmt.Errorf("screen-recorder: H.264 encoder rejected %dx%d: 0x%08X", e.opts.Width, e.opts.Height, uint32(hr))
	}
	if hr := call(e.writer, writerBeginWriting); failed(hr) {
		return fmt.Errorf("screen-recorder: cannot begin writing: 0x%08X", uint32(hr))
	}
	return nil
}

func (e *mfEncoder) WriteFrame(img *image.RGBA, crop image.Rectangle, at time.Duration) error {
	if e.done {
		return fmt.Errorf("%w: encoder is closed", ErrInvalid)
	}
	if img == nil || crop.Empty() || crop.Dx() > e.opts.Width || crop.Dy() > e.opts.Height ||
		crop.Min.X < img.Rect.Min.X || crop.Min.Y < img.Rect.Min.Y || crop.Max.X > img.Rect.Max.X || crop.Max.Y > img.Rect.Max.Y {
		return fmt.Errorf("%w: crop %v image %v output %dx%d", ErrInvalid, crop, img.Rect, e.opts.Width, e.opts.Height)
	}
	pts := max(int64(at/100), 0)
	if e.pendingSample != 0 {
		if pts <= e.pendingAt {
			pts = e.pendingAt + 1
		}
		if err := e.writePending(pts - e.pendingAt); err != nil {
			return err
		}
	}
	size := e.opts.Width * e.opts.Height * 3 / 2
	var buf uintptr
	if hr, _, _ := procMFCreateMemoryBuffer.Call(uintptr(size), uintptr(unsafe.Pointer(&buf))); failed(hr) {
		return fmt.Errorf("screen-recorder: MFCreateMemoryBuffer 0x%08X", uint32(hr))
	}
	var p uintptr
	if hr := call(buf, bufferLock, uintptr(unsafe.Pointer(&p)), 0, 0); failed(hr) {
		free(&buf)
		return fmt.Errorf("screen-recorder: cannot lock frame buffer: 0x%08X", uint32(hr))
	}
	convertNV12(unsafe.Slice((*byte)(cptr(p)), size), img, crop, e.opts.Width, e.opts.Height)
	call(buf, bufferUnlock)
	if hr := call(buf, bufferSetCurrentLength, uintptr(size)); failed(hr) {
		free(&buf)
		return fmt.Errorf("screen-recorder: cannot set frame size: 0x%08X", uint32(hr))
	}
	var sample uintptr
	if hr, _, _ := procMFCreateSample.Call(uintptr(unsafe.Pointer(&sample))); failed(hr) {
		free(&buf)
		return fmt.Errorf("screen-recorder: MFCreateSample 0x%08X", uint32(hr))
	}
	call(sample, sampleAddBuffer, buf)
	call(sample, sampleSetTime, uintptr(pts))
	call(sample, sampleSetDuration, uintptr(int64(10_000_000/e.opts.FrameRate)))
	e.pendingSample = sample
	e.pendingBuf = buf
	e.pendingAt = pts
	return nil
}

func (e *mfEncoder) writePending(duration int64) error {
	if e.pendingSample == 0 {
		return nil
	}
	sample, buf := e.pendingSample, e.pendingBuf
	e.pendingSample, e.pendingBuf = 0, 0
	if duration <= 0 {
		duration = 1
	}
	call(sample, sampleSetDuration, uintptr(duration))
	hr := call(e.writer, writerWriteSample, uintptr(0), sample)
	free(&sample)
	free(&buf)
	if failed(hr) {
		return fmt.Errorf("screen-recorder: cannot write video sample: 0x%08X", uint32(hr))
	}
	return nil
}

func (e *mfEncoder) Finish() error {
	if e.done {
		return nil
	}
	if e.pendingSample != 0 {
		if err := e.writePending(max(int64(1), int64(10_000_000/e.opts.FrameRate))); err != nil {
			e.Abort()
			return err
		}
	}
	var finalErr error
	if e.writer != 0 {
		hr := call(e.writer, writerFinalize)
		if failed(hr) {
			finalErr = fmt.Errorf("screen-recorder: cannot finish the file: 0x%08X", uint32(hr))
		}
	}
	e.release()
	if e.coInit {
		procCoUninitialize.Call()
		e.coInit = false
	}
	e.done = true
	return finalErr
}

func (e *mfEncoder) Abort() error {
	if e.done {
		return nil
	}
	e.release()
	if e.coInit {
		procCoUninitialize.Call()
		e.coInit = false
	}
	e.done = true
	return nil
}

func (e *mfEncoder) release() {
	free(&e.pendingSample)
	free(&e.pendingBuf)
	free(&e.writer)
}
