package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/MeguruMacabre/eclyps-pack/internal/launcher"
	"github.com/MeguruMacabre/eclyps-pack/internal/repoapi"
)

func main() {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		20*time.Minute,
	)
	defer cancel()

	client, err := repoapi.NewClient(
		"http://127.0.0.1:8080",
		"",
	)
	if err != nil {
		log.Fatal(err)
	}

	report := func(p launcher.InstallProgress) {
		percent := 0.0

		if p.FileTotal > 0 {
			percent = float64(p.FileDownloaded) /
				float64(p.FileTotal) * 100
		}

		fmt.Printf(
			"[%s] %d/%d | %.1f%% | %s\n",
			p.Stage,
			p.Processed,
			p.Total,
			percent,
			p.File,
		)
	}

	start := time.Now()

	instance, err := launcher.Install(
		ctx,
		client,
		".mc-test/launcher/instances",
		"ve-rune",
		report,
	)
	if err != nil {
		log.Fatalf("installation failed: %v", err)
	}

	fmt.Println("\nInstallation completed")
	fmt.Println("Pack:", instance.Metadata.Name)
	fmt.Println("Version:", instance.Metadata.Version)
	fmt.Println("Instance:", instance.Dir)
	fmt.Println("Game directory:", instance.GameDir())
	fmt.Println("Pack directory:", instance.PackDir())
	fmt.Println("Duration:", time.Since(start))
}
