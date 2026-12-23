//go:build !windows

package processutil

import "os/exec"

func HideConsole(cmd *exec.Cmd) {}
