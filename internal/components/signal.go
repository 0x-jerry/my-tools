package components

import (
	"slices"

	"github.com/egoist/mygo/ui"
)

func SetSignal[T comparable](sig *ui.Signal[T], value T) {
	if sig.Peek() != value {
		sig.Set(value)
	}
}

func SetSlice[T comparable](sig *ui.Signal[[]T], value []T) {
	if !slices.Equal(sig.Peek(), value) {
		sig.Set(value)
	}
}
