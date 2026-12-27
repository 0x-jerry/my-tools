//go:build windows

package desktop

import "syscall"

var freeConsole = syscall.NewLazyDLL("kernel32.dll").NewProc("FreeConsole")

func DetachConsole(args []string) {
	if !launchedByLink(args) && !hasExtensionOriginArg(args) {
		return
	}
	// Protocol launches of console-subsystem dev builds must not leave a terminal window behind.
	_, _, _ = freeConsole.Call()
}
