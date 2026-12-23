//go:build darwin && cgo && !server

package desktopwindow

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa
#import <Cocoa/Cocoa.h>
static void setRatio(void *ptr) {
 NSWindow *window = (__bridge NSWindow *)ptr;
 [window setContentAspectRatio:NSMakeSize(16, 9)];
}
*/
import "C"
import "github.com/wailsapp/wails/v3/pkg/application"

func nativeAspect(w *application.WebviewWindow) {
	application.InvokeAsync(func() {
		if handle := w.NativeWindow(); handle != nil {
			C.setRatio(handle)
		}
	})
}
