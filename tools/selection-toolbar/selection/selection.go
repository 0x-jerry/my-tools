package selection

import "my-tools/tools/selection-toolbar/selection/placement"

// Selection is captured text and its screen bounds when the provider exposes
// them.
type Selection struct {
	Text      string
	Bounds    placement.Rect
	HasBounds bool
}
