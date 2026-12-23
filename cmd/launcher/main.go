package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/MeguruMacabre/eclyps-pack/internal/launcher"
	"github.com/MeguruMacabre/eclyps-pack/internal/minecraft/mcladapter"
)

func main() {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Minute,
	)
	defer cancel()

	dir := os.Getenv("ECLYPS_SERVICE_DIR")

	if dir == "" {
		log.Fatal("ECLYPS_SERVICE_DIR is not set")
	}

	service, err := launcher.NewService(
		launcher.ServiceOptions{
			InstancesDir:         ".mc-test/launcher/resume-instances",
			RuntimesDir:          "runtimes",
			SettingsPath:         filepath.Join(dir, "settings.json"),
			DefaultRepositoryURL: "http://127.0.0.1:8080",
		},
		mcladapter.Installer{},
		mcladapter.CommandBuilder{},
	)
	if err != nil {
		log.Fatal(err)
	}

	recovery, err := service.RecoverPending(ctx)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Recovery results:", recovery)

	config := service.Settings()
	config.Username = "Meguru"

	if err := service.SaveSettings(config); err != nil {
		log.Fatal(err)
	}

	logPath := filepath.Join(dir, "minecraft.log")

	gameLog, err := os.Create(logPath)
	if err != nil {
		log.Fatal(err)
	}
	defer gameLog.Close()

	status, err := service.Launch(
		ctx,
		"ve-rune",
		launcher.LaunchSession{
			Demo: true,
		},
		gameLog,
		gameLog,
		nil,
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Minecraft started:", status.PID)
	fmt.Println("Game log:", logPath)

	_, err = service.Verify(ctx, "ve-rune", nil)
	if err == nil {
		log.Fatal("verification allowed during gameplay")
	}

	fmt.Println("Operation correctly rejected:", err)
	fmt.Println("State:", service.State())

	status, err = service.WaitGame(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("\nMinecraft exited:", status.ExitCode)

	if status.ExitCode != 0 {
		log.Fatalf("game exited with error: %s", status.Error)
	}

	verification, err := service.Verify(ctx, "ve-rune", nil)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Verification completed:", verification.Valid)
	fmt.Println("\n=== ALL CHECKS PASSED ===")
}
