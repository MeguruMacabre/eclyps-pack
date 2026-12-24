package main

import (
	"embed"
	deploymentconfig "github.com/MeguruMacabre/eclyps-pack/config"
	"github.com/MeguruMacabre/eclyps-pack/internal/appdata"
	"github.com/MeguruMacabre/eclyps-pack/internal/desktopwindow"
	"github.com/MeguruMacabre/eclyps-pack/internal/selfupdate"
	"github.com/wailsapp/wails/v3/pkg/application"
	"log"
	"path/filepath"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var appIcon []byte

var appVersion = "0.4.3"

func main() {
	dir, err := appdata.Directory(appdata.Host)
	if err != nil {
		appdata.ReportError(err)
		log.Fatal(err)
	}
	if err := appdata.CleanupLegacyProfiles(appdata.Host); err != nil {
		log.Println("Legacy WebView cleanup:", err)
	}
	if err := appdata.CleanupUpdates(appdata.Host, dir, appVersion); err != nil {
		log.Println("Update cache cleanup:", err)
	}
	service, err := newHost(dir)
	if err != nil {
		log.Fatal(err)
	}
	app := application.New(application.Options{Server: application.ServerOptions{Host: "127.0.0.1", Port: 9246}, Name: "ECLYPS HOST", Icon: appIcon, Description: "ECLYPS pack manager", Services: []application.Service{application.NewService(service)}, Assets: application.AssetOptions{Handler: application.AssetFileServerFS(assets)}, Windows: application.WindowsOptions{WebviewUserDataPath: filepath.Join(dir, "webview")}, Mac: application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true}})
	deployment, err := deploymentconfig.Load()
	if err != nil {
		log.Fatal(err)
	}
	service.updater, err = selfupdate.New(deployment.UpdateEndpoint, deployment.UpdatePublicKey, "host", appVersion, filepath.Join(dir, "updates"), deployment.UpdateLocalEndpoint)
	if err != nil {
		log.Println(err)
	}
	service.quit = app.Quit
	win := app.Window.NewWithOptions(application.WebviewWindowOptions{Title: "ECLYPS HOST", Width: 1280, Height: 720, MinWidth: 1024, MinHeight: 576, Frameless: true, BackgroundColour: application.NewRGB(18, 18, 18), URL: "/"})
	service.ratio = desktopwindow.Attach(win)
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
