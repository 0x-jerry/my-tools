package overlay

import "github.com/egoist/mygo"

// WindowKind selects a window's default size.
type WindowKind int

const (
	WindowOverlay WindowKind = iota
)

// windowOptions keeps the overlay click-through and focusless.
func windowOptions(WindowKind) mygo.WindowOptions {
	return mygo.WindowOptions{
		Title:             "My Tools Input Visualizer",
		Width:             overlayWidth,
		Height:            overlayHeight,
		Hidden:            true,
		Panel:             true,
		Frameless:         true,
		Transparent:       true,
		AlwaysOnTop:       true,
		SkipTaskbar:       true,
		DisableFocus:      true,
		IgnoreMouseEvents: true,
		DisableResize:     true,
		// DisableMove rejects programmatic SetPosition too.
		DisableMinimize:   true,
		DisableMaximize:   true,
		DisableClose:      true,
		DisableFullScreen: true,
		DisableShadow:     true,
	}
}
