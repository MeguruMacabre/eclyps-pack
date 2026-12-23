package main

import (
	"context"
	"embed"
	"log"
	"os"
	"path/filepath"

	"github.com/MeguruMacabre/eclyps-pack/internal/launcher"
	"github.com/MeguruMacabre/eclyps-pack/internal/minecraft/mcladapter"
	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	dataDir := os.Getenv("ECLYPS_PACK_DATA_DIR")

	if dataDir == "" {
		log.Fatal("ECLYPS_PACK_DATA_DIR is not set")
	}

	dataDir, err := filepath.Abs(dataDir)
	if err != nil {
		log.Fatal(err)
	}

	core, err := launcher.NewService(
		launcher.ServiceOptions{
			InstancesDir:         filepath.Join(dataDir, "instances"),
			RuntimesDir:          filepath.Join(dataDir, "runtimes"),
			SettingsPath:         filepath.Join(dataDir, "settings.json"),
			DefaultRepositoryURL: "http://127.0.0.1:8080",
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
		core: core,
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

	app.Window.NewWithOptions(
		application.WebviewWindowOptions{
			Title:            "ECLYPS PACK",
			Width:            1280,
			Height:           720,
			BackgroundColour: application.NewRGB(18, 18, 18),
			URL:              "/",
		},
	)

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
