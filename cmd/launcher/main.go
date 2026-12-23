package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/MeguruMacabre/eclyps-pack/internal/download"
	"github.com/MeguruMacabre/eclyps-pack/internal/launcher"
	"github.com/MeguruMacabre/eclyps-pack/internal/minecraft"
	"github.com/MeguruMacabre/eclyps-pack/internal/minecraft/mcladapter"
	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
	"github.com/MeguruMacabre/eclyps-pack/internal/settings"
)

func main() {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Minute,
	)
	defer cancel()

	instance, err := pack.Open(
		".mc-test/launcher/resume-instances/ve-rune",
	)
	if err != nil {
		log.Fatal(err)
	}

	total, err := settings.TotalMemory()
	if err != nil {
		log.Fatal(err)
	}

	config := settings.Defaults(
		total,
		"http://127.0.0.1:8080",
		"",
	)

	config.Username = "Meguru"

	var manager minecraft.ProcessManager

	status, err := launcher.StartGame(
		ctx,
		instance,
		mcladapter.CommandBuilder{},
		&manager,
		launcher.LaunchRequest{
			Settings:    config,
			RuntimesDir: "runtimes",
			Demo:        true,
		},
		os.Stdout,
		os.Stderr,
		func(p download.Progress) {
			if p.Total > 0 {
				fmt.Printf(
					"\rDownloading Java: %.1f%%",
					float64(p.Downloaded)/
						float64(p.Total)*100,
				)
			}
		},
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("\nMinecraft started")
	fmt.Println("Pack:", status.PackID)
	fmt.Println("PID:", status.PID)
	fmt.Println("RAM:", config.RAMGiB, "GiB")
	fmt.Println("JVM arguments:", config.JVMArgs)

	status, err = manager.Wait(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("\nMinecraft exited")
	fmt.Println("Exit code:", status.ExitCode)
	fmt.Println("Error:", status.Error)
}
