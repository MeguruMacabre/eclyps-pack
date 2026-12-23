//go:build windows

package minecraft

import (
	"fmt"
	"golang.org/x/sys/windows"
	"os"
	"syscall"
	"unsafe"
)

func requestClose(p *os.Process) error {
	user := windows.NewLazySystemDLL("user32.dll")
	enum := user.NewProc("EnumWindows")
	pidProc := user.NewProc("GetWindowThreadProcessId")
	post := user.NewProc("PostMessageW")
	visible := user.NewProc("IsWindowVisible")
	found := false
	cb := syscall.NewCallback(func(hwnd, lparam uintptr) uintptr {
		var pid uint32
		pidProc.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
		if int(pid) == p.Pid {
			v, _, _ := visible.Call(hwnd)
			if v != 0 {
				ok, _, _ := post.Call(hwnd, 0x0010, 0, 0)
				if ok != 0 {
					found = true
				}
			}
		}
		return 1
	})
	enum.Call(cb, 0)
	if !found {
		return fmt.Errorf("no game window")
	}
	return nil
}
