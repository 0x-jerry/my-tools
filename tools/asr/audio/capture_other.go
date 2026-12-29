//go:build !windows

package audio

import "errors"

// NewCapture returns an unsupported capture implementation.
func NewCapture() Capture { return unsupported{} }

type unsupported struct{}

func (unsupported) Start() (Stream, error) {
	return nil, errors.New("asr audio: microphone capture is only supported on Windows")
}
