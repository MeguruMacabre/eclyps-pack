package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/MeguruMacabre/eclyps-pack/internal/host"
	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
	"github.com/MeguruMacabre/eclyps-pack/internal/repoapi"
)

func main() {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		20*time.Minute,
	)
	defer cancel()

	instance, err := pack.Open(".mc-test/host/ve-rune")
	if err != nil {
		log.Fatal(err)
	}

	client, err := repoapi.NewClient(
		"http://127.0.0.1:8080",
		os.Getenv("ECLYPS_ADMIN_KEY"),
	)
	if err != nil {
		log.Fatal(err)
	}

	report := func(p host.PublishProgress) {
		fmt.Printf(
			"[%s] %d/%d | Uploaded: %d | Reused: %d | %s\n",
			p.Stage,
			p.Processed,
			p.Total,
			p.Uploaded,
			p.Reused,
			p.File,
		)
	}

	start := time.Now()

	result, err := host.Publish(
		ctx,
		instance,
		client,
		report,
	)
	if err != nil {
		log.Fatalf("publication failed: %v", err)
	}

	fmt.Println("\nPublication completed")
	fmt.Println("Pack:", result.Manifest.Metadata.Name)
	fmt.Println("Version:", result.Manifest.Metadata.Version)
	fmt.Println("Files:", len(result.Manifest.Files))
	fmt.Println("Uploaded:", result.Uploaded)
	fmt.Println("Reused:", result.Reused)
	fmt.Println("Duration:", time.Since(start))
}
