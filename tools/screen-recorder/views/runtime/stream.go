package runtime

import (
	"errors"
	"image"
)

var ErrSource = errors.New("screen-recorder: unsupported capture source")

type Frame struct {
	Image *image.RGBA
	Time  int64
}

type Stream interface {
	Frames() <-chan Frame
	Stop() error
	Err() error
}
