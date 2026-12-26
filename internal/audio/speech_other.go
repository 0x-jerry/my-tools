//go:build !windows

package audio

import "os/exec"

func hideCommandWindow(*exec.Cmd) {}
