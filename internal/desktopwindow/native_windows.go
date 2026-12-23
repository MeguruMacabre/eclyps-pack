//go:build windows && !server

package desktopwindow

import (
	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.org/x/sys/windows"
	"syscall"
	"unsafe"
)

type nativeRect struct{ Left, Top, Right, Bottom int32 }

var (
	user32          = windows.NewLazySystemDLL("user32.dll")
	comctl32        = windows.NewLazySystemDLL("comctl32.dll")
	windowRect      = user32.NewProc("GetWindowRect")
	clientRect      = user32.NewProc("GetClientRect")
	setSubclass     = comctl32.NewProc("SetWindowSubclass")
	removeSubclass  = comctl32.NewProc("RemoveWindowSubclass")
	defaultSubclass = comctl32.NewProc("DefSubclassProc")
	ratioCallback   uintptr
)

func init() { ratioCallback = syscall.NewCallback(ratioSubclass) }
func ratioSubclass(hwnd, msg, wparam, lparam, id, ref uintptr) uintptr {
	switch msg {
	case 0x0214:
		rc := (*nativeRect)(unsafe.Pointer(lparam))
		var outer, inner nativeRect
		windowRect.Call(hwnd, uintptr(unsafe.Pointer(&outer)))
		clientRect.Call(hwnd, uintptr(unsafe.Pointer(&inner)))
		fw := outer.Right - outer.Left - inner.Right
		fh := outer.Bottom - outer.Top - inner.Bottom
		width, height := rc.Right-rc.Left-fw, rc.Bottom-rc.Top-fh
		n := (width + 8) / 16
		if wparam == 3 || wparam == 6 {
			n = (height + 4) / 9
		} // top/bottom
		n = max(n, 64)
		width, height = n*16+fw, n*9+fh
		if wparam == 1 || wparam == 4 || wparam == 7 {
			rc.Left = rc.Right - width
		} else {
			rc.Right = rc.Left + width
		}
		if wparam == 3 || wparam == 4 || wparam == 5 {
			rc.Top = rc.Bottom - height
		} else {
			rc.Bottom = rc.Top + height
		}
		return 1
	case 0x0082:
		removeSubclass.Call(hwnd, ratioCallback, id)
	}
	r, _, _ := defaultSubclass.Call(hwnd, msg, wparam, lparam)
	return r
}
func nativeAspect(w *application.WebviewWindow) {
	application.InvokeAsync(func() {
		if handle := w.NativeWindow(); handle != nil {
			setSubclass.Call(uintptr(handle), ratioCallback, 1, 0)
		}
	})
}
