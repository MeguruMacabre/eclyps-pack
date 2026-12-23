//go:build !windows

package minecraft

import (
	"os"
	"syscall"
)

func requestClose(p *os.Process) error { return p.Signal(syscall.SIGTERM) }
