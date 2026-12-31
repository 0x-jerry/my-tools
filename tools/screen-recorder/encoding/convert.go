package encoding

import (
	"image"
	"runtime"
	"sync"
)

const (
	yR, yG, yB    = 11966, 40254, 4064
	cbR, cbG, cbB = -6596, -22189, 28784
	crR, crG, crB = 28784, -26145, -2639
)

// convertNV12 converts the crop of an RGBA image into w×h limited-range BT.709 NV12.
// w and h must be even and at least the crop's dimensions; extra pixels are black.
func convertNV12(dst []byte, img *image.RGBA, crop image.Rectangle, w, h int) {
	workers := min(max(runtime.GOMAXPROCS(0), 1), h/2)
	var wg sync.WaitGroup
	pairs := h / 2
	for k := range workers {
		from, to := pairs*k/workers, pairs*(k+1)/workers
		wg.Go(func() {
			for p := from; p < to; p++ {
				nv12Rows(dst, img, crop, w, h, p)
			}
		})
	}
	wg.Wait()
}

func nv12Rows(dst []byte, img *image.RGBA, crop image.Rectangle, w, h, p int) {
	cw, ch := crop.Dx(), crop.Dy()
	sy0, sy1 := 2*p, 2*p+1
	var row0, row1 []byte
	if sy0 < ch {
		off := img.PixOffset(crop.Min.X, crop.Min.Y+sy0)
		row0 = img.Pix[off : off+4*cw]
	}
	if sy1 < ch {
		off := img.PixOffset(crop.Min.X, crop.Min.Y+sy1)
		row1 = img.Pix[off : off+4*cw]
	}
	l0 := dst[(2*p)*w : (2*p+1)*w]
	l1 := dst[(2*p+1)*w : (2*p+2)*w]
	c := dst[w*h+p*w : w*h+(p+1)*w]
	for x := 0; x < w; x += 2 {
		r00, g00, b00 := pixel(row0, x, cw)
		r01, g01, b01 := pixel(row0, x+1, cw)
		r10, g10, b10 := pixel(row1, x, cw)
		r11, g11, b11 := pixel(row1, x+1, cw)
		l0[x], l0[x+1] = luma(r00, g00, b00), luma(r01, g01, b01)
		l1[x], l1[x+1] = luma(r10, g10, b10), luma(r11, g11, b11)
		sr := r00 + r01 + r10 + r11
		sg := g00 + g01 + g10 + g11
		sb := b00 + b01 + b10 + b11
		c[x] = byte(clamp8((128<<18 + cbR*sr + cbG*sg + cbB*sb + 1<<17) >> 18))
		c[x+1] = byte(clamp8((128<<18 + crR*sr + crG*sg + crB*sb + 1<<17) >> 18))
	}
}

func pixel(row []byte, x, width int) (int32, int32, int32) {
	if row == nil || x >= width {
		return 0, 0, 0
	}
	i := 4 * x
	return int32(row[i]), int32(row[i+1]), int32(row[i+2])
}

func luma(r, g, b int32) byte {
	return byte((16<<16 + yR*r + yG*g + yB*b + 1<<15) >> 16)
}

func clamp8(v int32) int32 { return min(max(v, 0), 255) }
