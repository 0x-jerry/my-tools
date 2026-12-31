//go:build !windows

package encoding

import "fmt"

func New(string, Options) (Encoder, error) {
	return nil, fmt.Errorf("%w: Media Foundation is only available on Windows", ErrUnsupported)
}
