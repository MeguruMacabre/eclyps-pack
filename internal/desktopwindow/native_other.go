//go:build server || (!windows && !darwin) || (darwin && !cgo)

package desktopwindow

import "github.com/wailsapp/wails/v3/pkg/application"

func nativeAspect(w *application.WebviewWindow) {}
