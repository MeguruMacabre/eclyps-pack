package main

import (
	"embed"
	"github.com/MeguruMacabre/eclyps-pack/internal/desktopwindow"
	"github.com/wailsapp/wails/v3/pkg/application"
	"log"
	"os"
	"path/filepath"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	dir := os.Getenv("ECLYPS_HOST_DATA_DIR")
	if dir == "" {
		base, err := os.UserConfigDir()
		if err != nil {
			log.Fatal(err)
		}
		dir = filepath.Join(base, "ECLYPS HOST")
	}
	service, err := newHost(dir)
	if err != nil {
		log.Fatal(err)
	}
	app := application.New(application.Options{Name: "ECLYPS HOST", Description: "ECLYPS pack manager", Services: []application.Service{application.NewService(service)}, Assets: application.AssetOptions{Handler: application.AssetFileServerFS(assets)}, Mac: application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true}})
	win := app.Window.NewWithOptions(application.WebviewWindowOptions{Title: "ECLYPS HOST", Width: 1280, Height: 720, MinWidth: 1024, MinHeight: 576, Frameless: true, BackgroundColour: application.NewRGB(18, 18, 18), URL: "/"})
	service.ratio = desktopwindow.Attach(win)
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
