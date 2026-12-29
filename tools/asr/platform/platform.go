package platform

import "errors"

// ErrTargetChanged means the original foreground window is no longer focused.
var ErrTargetChanged = errors.New("asr: target window changed")

// KeyboardHook watches one push-to-talk chord globally.
type KeyboardHook interface {
	Close() error
}

// KeyboardCallbacks receive matched key transitions. OnDown gets the foreground
// window handle at the moment the chord completed.
type KeyboardCallbacks struct {
	OnDown func(target uintptr)
	OnUp   func()
}

// Injector types text into an existing foreground window without clipboard.
type Injector interface {
	Type(target uintptr, text string) error
}
