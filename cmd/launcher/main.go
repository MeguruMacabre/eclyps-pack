package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/MeguruMacabre/eclyps-pack/internal/download"
	"github.com/MeguruMacabre/eclyps-pack/internal/java"
)

func main() {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Minute,
	)
	defer cancel()

	report := func(p download.Progress) {
		if p.Total <= 0 {
			return
		}

		percent := float64(p.Downloaded) / float64(p.Total) * 100

		fmt.Printf("\rDownloading: %.1f%%", percent)
	}

	installation, err := java.Install(ctx, 21, "runtimes", report)
	if err != nil {
		log.Fatalf("installation failed: %v", err)
	}

	fmt.Println(installation.Executable)
	fmt.Printf("%+v\n", installation.Info)

	release, available, err := java.CheckUpdate(ctx, installation.Info)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Installed:", installation.Info.RuntimeVersion)
	fmt.Println("Latest:", release.Version)
	fmt.Println("Update available:", available)

	ver, err := java.Update(ctx, 21, "runtimes", report)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(ver)

}
