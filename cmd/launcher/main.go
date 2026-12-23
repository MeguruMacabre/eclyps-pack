package main

import (
	"context"
	"embed"
	"log"
	"path/filepath"

	"github.com/MeguruMacabre/eclyps-pack/internal/appdata"
	"github.com/MeguruMacabre/eclyps-pack/internal/desktopwindow"
	"github.com/MeguruMacabre/eclyps-pack/internal/launcher"
	"github.com/MeguruMacabre/eclyps-pack/internal/minecraft/mcladapter"
	"github.com/MeguruMacabre/eclyps-pack/internal/selfupdate"
	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var appIcon []byte

func main() {
	dataDir, err := dataDirectory()
	if err != nil {
		appdata.ReportError(err)
		log.Fatal(err)
	}
	if err := appdata.CleanupLegacyProfiles(appdata.Launcher); err != nil {
		log.Println("Legacy WebView cleanup:", err)
	}
	if err := appdata.CleanupUpdates(appdata.Launcher, dataDir, appVersion); err != nil {
		log.Println("Update cache cleanup:", err)
	}
	deployment, err := loadDeployment(dataDir)
	if err != nil {
		log.Fatal(err)
	}

	core, err := launcher.NewService(
		launcher.ServiceOptions{
			InstancesDir:              filepath.Join(dataDir, "instances"),
			RuntimesDir:               filepath.Join(dataDir, "runtimes"),
			SettingsPath:              filepath.Join(dataDir, "settings.json"),
			DefaultRepositoryURL:      deployment.RepositoryURL,
			DefaultLocalRepositoryURL: deployment.LocalRepositoryURL,
		},
		mcladapter.Installer{},
		mcladapter.CommandBuilder{},
	)
	if err != nil {
		log.Fatal(err)
	}

	recovery, err := core.RecoverPending(context.Background())
	if err != nil {
		log.Println("Recovery failed:", err)
	}

	for _, result := range recovery {
		log.Printf("Recovery: %+v", result)
	}

	desktop := &DesktopService{
		core: core, dataDir: dataDir, deployment: deployment,
	}

	app := application.New(application.Options{
		Server:      application.ServerOptions{Host: "127.0.0.1", Port: 9245},
		Name:        "ECLYPS PACK",
		Icon:        appIcon,
		Description: "Minecraft modpack launcher",
		Services: []application.Service{
			application.NewService(desktop),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Windows: application.WindowsOptions{WebviewUserDataPath: filepath.Join(dataDir, "webview")},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	desktop.updater, err = selfupdate.New(deployment.UpdateEndpoint, deployment.UpdatePublicKey, "launcher", appVersion, filepath.Join(dataDir, "updates"), deployment.UpdateLocalEndpoint)
	if err != nil {
		log.Println(err)
	}
	desktop.quit = app.Quit

	window := app.Window.NewWithOptions(
		application.WebviewWindowOptions{
			Title:    "ECLYPS PACK",
			Width:    1280,
			Height:   720,
			MinWidth: 1024, MinHeight: 576, Frameless: true,
			BackgroundColour: application.NewRGB(18, 18, 18),
			URL:              "/",
		},
	)

	desktop.ratio = desktopwindow.Attach(window)
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
