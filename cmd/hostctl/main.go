package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/MeguruMacabre/eclyps-pack/internal/host"
	"github.com/MeguruMacabre/eclyps-pack/internal/minecraft/mcladapter"
	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
	"github.com/MeguruMacabre/eclyps-pack/internal/repoapi"
)

func main() {
	dir := flag.String("instance", ".mc-test/host/ve-rune", "pack instance directory")
	repository := flag.String("repository", "http://127.0.0.1:8080", "repository URL")
	prepare := flag.Bool("prepare", false, "prepare runtime locally before publication")
	flag.Parse()
	ctx, cancel := context.WithTimeout(
		context.Background(),
		20*time.Minute,
	)
	defer cancel()

	instance, err := pack.Open(*dir)
	if err != nil {
		log.Fatal(err)
	}

	if *prepare {
		if err := host.PrepareBundle(ctx, &instance, mcladapter.Installer{}, "runtimes", func(s string, n, t int64) { fmt.Printf("%s %d/%d\n", s, n, t) }); err != nil {
			log.Fatal(err)
		}
	}
	client, err := repoapi.NewClient(
		*repository,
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
