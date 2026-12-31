package encoding

import (
	"errors"
	"image"
	"time"
)

var (
	ErrUnsupported = errors.New("screen-recorder: video encoding is unavailable")
	ErrNoCodec     = errors.New("screen-recorder: no H.264 encoder is available")
	ErrInvalid     = errors.New("screen-recorder: invalid encoder input")
)

type Options struct {
	Width     int
	Height    int
	FrameRate int
	Bitrate   int
}

type Encoder interface {
	WriteFrame(img *image.RGBA, crop image.Rectangle, at time.Duration) error
	Finish() error
	Abort() error
}

type Factory func(path string, opts Options) (Encoder, error)

func EvenSize(width, height int) (int, int) {
	return (width + 1) &^ 1, (height + 1) &^ 1
}

func DefaultBitrate(width, height, fps int) int {
	rate := width * height * fps / 8
	if rate < 2_000_000 {
		return 2_000_000
	}
	if rate > 40_000_000 {
		return 40_000_000
	}
	return rate
}
