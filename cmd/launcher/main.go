package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/MeguruMacabre/eclyps-pack/internal/download"
	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
	"github.com/MeguruMacabre/eclyps-pack/internal/repoapi"
)

func main() {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		time.Minute,
	)
	defer cancel()

	client, err := repoapi.NewClient(
		"http://127.0.0.1:8080",
		"",
	)
	if err != nil {
		log.Fatal(err)
	}

	manifest, err := client.Latest(ctx, "ve-rune")
	if err != nil {
		log.Fatal(err)
	}

	var entry pack.FileEntry

	for _, file := range manifest.Files {
		if file.Path == "config/new.txt" {
			entry = file
			break
		}
	}

	if entry.Path == "" {
		log.Fatal("file not found")
	}

	destination := ".mc-test/launcher/resume/config/new.txt"

	err = client.DownloadFile(
		ctx,
		entry,
		destination,
		func(p download.Progress) {
			fmt.Printf(
				"Downloaded: %d/%d bytes\n",
				p.Downloaded,
				p.Total,
			)
		},
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Download completed:", destination)
}
