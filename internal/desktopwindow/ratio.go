package desktopwindow

import (
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"math"
	"sync"
)

type Ratio struct {
	window        *application.WebviewWindow
	mu            sync.Mutex
	width, height int
	previous      *application.Rect
}

func Attach(w *application.WebviewWindow) *Ratio {
	r := &Ratio{window: w, width: 1280, height: 720}
	w.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) { nativeAspect(w) })
	w.OnWindowEvent(events.Common.WindowDidResize, func(*application.WindowEvent) {
		width, height := w.Size()
		if width <= 0 || height <= 0 {
			return
		}
		r.mu.Lock()
		if width*9 == height*16 {
			r.width, r.height = width, height
			r.mu.Unlock()
			return
		}
		scale := float64(width) / 16
		if math.Abs(float64(height-r.height))/9 > math.Abs(float64(width-r.width))/16 {
			scale = float64(height) / 9
		}
		n := max(64, int(math.Round(scale)))
		r.width, r.height = n*16, n*9
		targetW, targetH := r.width, r.height
		r.mu.Unlock()
		w.SetSize(targetW, targetH)
	})
	return r
}
func (r *Ratio) ToggleFit() error {
	screen, err := r.window.GetScreen()
	if err != nil {
		return err
	}
	r.mu.Lock()
	if r.previous != nil {
		b := *r.previous
		r.previous = nil
		r.mu.Unlock()
		r.window.SetSize(b.Width, b.Height)
		r.window.SetPosition(b.X, b.Y)
		return nil
	}
	b := r.window.Bounds()
	r.previous = &b
	r.mu.Unlock()
	a := screen.WorkArea
	n := min(a.Width/16, a.Height/9)
	if n < 64 {
		return nil
	}
	w, h := n*16, n*9
	r.window.SetSize(w, h)
	r.window.SetPosition(a.X+(a.Width-w)/2, a.Y+(a.Height-h)/2)
	return nil
}
