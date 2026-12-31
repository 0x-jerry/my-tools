package selection

import "my-tools/tools/selection-toolbar/selection/placement"

// Selection is captured text and its screen bounds when the provider exposes
// them.
type Selection struct {
	Text      string
	Bounds    placement.Rect
	HasBounds bool
}

// Miss reports a trigger whose selection could not be read by any reader, so
// the runtime can try the clipboard fallback.
type Miss struct {
	Bounds    placement.Rect
	HasBounds bool
	Target    uintptr
}

// Process is a running application name with an optional PNG icon.
type Process struct {
	Name string
	Icon []byte
}
