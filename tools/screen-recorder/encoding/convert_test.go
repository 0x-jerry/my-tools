package encoding

import (
	"image"
	"image/color"
	"testing"
)

func TestConvertCropAndPadding(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for y := range 4 {
		for x := range 4 {
			img.SetRGBA(x, y, color.RGBA{255, 0, 0, 255})
		}
	}
	img.SetRGBA(1, 1, color.RGBA{0, 0, 255, 255})
	crop := image.Rect(1, 1, 3, 3)
	dst := make([]byte, 4*2*3/2)
	convertNV12(dst, img, crop, 4, 2)
	if dst[0] == dst[1] {
		t.Fatalf("first source pixel and padding should differ: %v", dst[:4])
	}
	if dst[1] == 0 || dst[2] == 0 {
		t.Fatalf("red luma missing: %v", dst[:4])
	}
	// The cropped pixel at (1,1) is blue and must affect chroma.
	if dst[8] == 128 && dst[9] == 128 {
		t.Fatalf("chroma did not change: %v", dst[8:12])
	}
}

func TestEvenSize(t *testing.T) {
	w, h := EvenSize(3, 4)
	if w != 4 || h != 4 {
		t.Fatalf("EvenSize = %d,%d", w, h)
	}
}
