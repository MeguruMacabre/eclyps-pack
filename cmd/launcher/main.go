package main

import (
	"context"
	"crypto/ed25519"
	"embed"
	"encoding/base64"
	"log"
	"net/url"
	"path/filepath"

	"github.com/MeguruMacabre/eclyps-pack/internal/desktopwindow"
	"github.com/MeguruMacabre/eclyps-pack/internal/launcher"
	"github.com/MeguruMacabre/eclyps-pack/internal/minecraft/mcladapter"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/updater"
	"github.com/wailsapp/wails/v3/pkg/updater/providers/endpoint"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	dataDir, err := dataDirectory()
	if err != nil {
		log.Fatal(err)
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
		Name:        "ECLYPS PACK",
		Description: "Minecraft modpack launcher",
		Services: []application.Service{
			application.NewService(desktop),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	if deployment.UpdateEndpoint != "" && deployment.UpdatePublicKey != "" {
		key, err := base64.StdEncoding.DecodeString(deployment.UpdatePublicKey)
		uri, uriErr := url.Parse(deployment.UpdateEndpoint)
		if err != nil || len(key) != ed25519.PublicKeySize || uriErr != nil || uri.Scheme != "https" || uri.Hostname() == "" {
			log.Println("Invalid signed update configuration; launcher update disabled")
		} else if provider, err := endpoint.New(endpoint.Config{URL: deployment.UpdateEndpoint}); err != nil {
			log.Println(err)
		} else if err := app.Updater.Init(updater.Config{CurrentVersion: appVersion, Providers: []updater.Provider{provider}, PublicKey: key, Window: updater.WindowNone}); err != nil {
			log.Println(err)
		} else {
			desktop.updater = app.Updater
		}
	}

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
