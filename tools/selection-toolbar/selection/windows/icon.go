//go:build windows

package windows

import (
	"bytes"
	"image"
	"image/png"
	"strings"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	shgfiIcon      = 0x000000100
	shgfiSmallIcon = 0x000000001
	dibRgbColors   = 0
)

var (
	shell32 = windows.NewLazySystemDLL("shell32.dll")
	gdi32   = windows.NewLazySystemDLL("gdi32.dll")

	procSHGetFileInfoW = shell32.NewProc("SHGetFileInfoW")
	procGetIconInfo    = user32.NewProc("GetIconInfo")
	procDestroyIcon    = user32.NewProc("DestroyIcon")
	procGetDC          = user32.NewProc("GetDC")
	procReleaseDC      = user32.NewProc("ReleaseDC")
	procGetObjectW     = gdi32.NewProc("GetObjectW")
	procDeleteObject   = gdi32.NewProc("DeleteObject")
	procGetDIBits      = gdi32.NewProc("GetDIBits")
)

type shFileInfo struct {
	hIcon         uintptr
	iIcon         int32
	dwAttributes  uint32
	szDisplayName [260]uint16
	szTypeName    [80]uint16
}

type iconInfo struct {
	fIcon    int32
	xHotspot uint32
	yHotspot uint32
	hbmMask  uintptr
	hbmColor uintptr
}

type bitmap struct {
	bmType       int32
	bmWidth      int32
	bmHeight     int32
	bmWidthBytes int32
	bmPlanes     uint16
	bmBitsPixel  uint16
	bmBits       uintptr
}

type bitmapInfoHeader struct {
	biSize          uint32
	biWidth         int32
	biHeight        int32
	biPlanes        uint16
	biBitCount      uint16
	biCompression   uint32
	biSizeImage     uint32
	biXPelsPerMeter int32
	biYPelsPerMeter int32
	biClrUsed       uint32
	biClrImportant  uint32
}

type rgbQuad struct {
	blue, green, red, reserved byte
}

type bitmapInfo struct {
	header bitmapInfoHeader
	colors [1]rgbQuad
}

var (
	processIconMu    sync.Mutex
	processIconCache = map[string][]byte{}
)

func processIcon(path string) []byte {
	key := strings.ToLower(path)
	processIconMu.Lock()
	if data, ok := processIconCache[key]; ok {
		processIconMu.Unlock()
		return data
	}
	processIconMu.Unlock()

	data := extractProcessIcon(path)
	processIconMu.Lock()
	processIconCache[key] = data
	processIconMu.Unlock()
	return data
}

func extractProcessIcon(path string) []byte {
	pathPtr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil
	}
	var info shFileInfo
	r, _, _ := procSHGetFileInfoW.Call(
		uintptr(unsafe.Pointer(pathPtr)),
		0,
		uintptr(unsafe.Pointer(&info)),
		unsafe.Sizeof(info),
		shgfiIcon|shgfiSmallIcon,
	)
	if r == 0 || info.hIcon == 0 {
		return nil
	}
	defer procDestroyIcon.Call(info.hIcon)
	return iconPNG(info.hIcon)
}

func iconPNG(hicon uintptr) []byte {
	var ii iconInfo
	if r, _, _ := procGetIconInfo.Call(hicon, uintptr(unsafe.Pointer(&ii))); r == 0 {
		return nil
	}
	if ii.hbmColor != 0 {
		defer procDeleteObject.Call(ii.hbmColor)
	}
	if ii.hbmMask != 0 {
		defer procDeleteObject.Call(ii.hbmMask)
	}
	if ii.hbmColor == 0 {
		return nil
	}
	var bm bitmap
	if r, _, _ := procGetObjectW.Call(ii.hbmColor, unsafe.Sizeof(bm), uintptr(unsafe.Pointer(&bm))); r == 0 {
		return nil
	}
	w, h := int(bm.bmWidth), int(bm.bmHeight)
	if w <= 0 || h <= 0 || w > 256 || h > 256 {
		return nil
	}
	hdc, _, _ := procGetDC.Call(0)
	if hdc == 0 {
		return nil
	}
	defer procReleaseDC.Call(0, hdc)

	bgra := make([]byte, w*h*4)
	info := bitmapInfo{header: bitmapInfoHeader{
		biSize:        uint32(unsafe.Sizeof(bitmapInfoHeader{})),
		biWidth:       int32(w),
		biHeight:      -int32(h),
		biPlanes:      1,
		biBitCount:    32,
		biCompression: 0,
	}}
	if r, _, _ := procGetDIBits.Call(
		hdc, ii.hbmColor, 0, uintptr(h),
		uintptr(unsafe.Pointer(&bgra[0])),
		uintptr(unsafe.Pointer(&info)),
		dibRgbColors,
	); r == 0 {
		return nil
	}

	hasAlpha := false
	for i := 3; i < len(bgra); i += 4 {
		if bgra[i] != 0 {
			hasAlpha = true
			break
		}
	}
	var mask []byte
	if !hasAlpha && ii.hbmMask != 0 {
		mask = make([]byte, w*h*4)
		maskInfo := bitmapInfo{header: info.header}
		if r, _, _ := procGetDIBits.Call(
			hdc, ii.hbmMask, 0, uintptr(h),
			uintptr(unsafe.Pointer(&mask[0])),
			uintptr(unsafe.Pointer(&maskInfo)),
			dibRgbColors,
		); r == 0 {
			mask = nil
		}
	}

	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < w*h; i++ {
		alpha := bgra[i*4+3]
		if !hasAlpha {
			alpha = 255
			if mask != nil && (mask[i*4] != 0 || mask[i*4+1] != 0 || mask[i*4+2] != 0) {
				alpha = 0
			}
		}
		img.Pix[i*4] = bgra[i*4+2]
		img.Pix[i*4+1] = bgra[i*4+1]
		img.Pix[i*4+2] = bgra[i*4]
		img.Pix[i*4+3] = alpha
	}
	var out bytes.Buffer
	encoder := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := encoder.Encode(&out, img); err != nil {
		return nil
	}
	return out.Bytes()
}
