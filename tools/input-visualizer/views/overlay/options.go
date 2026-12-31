package overlay

import "my-tools/internal/components/nativewindow"

func windowOptions() nativewindow.Options {
	return nativewindow.Options{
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
		DisableMinimize:   true,
		DisableMaximize:   true,
		DisableClose:      true,
		DisableFullScreen: true,
		DisableShadow:     true,
	}
}
