package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/MeguruMacabre/eclyps-pack/internal/download"
	"github.com/MeguruMacabre/eclyps-pack/internal/java"
	"github.com/MeguruMacabre/eclyps-pack/internal/minecraft"
	"github.com/MeguruMacabre/eclyps-pack/internal/minecraft/mcladapter"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())

	defer cancel()

	installation, err := java.Install(
		ctx,
		21,
		"runtimes",
		func(p download.Progress) {
			if p.Total <= 0 {
				return
			}

			percent := float64(p.Downloaded) / float64(p.Total) * 100

			fmt.Printf("\rDownloading Java: %.1f%%", percent)
		},
	)
	if err != nil {
		log.Fatalf("install java: %v", err)
	}

	var builder minecraft.CommandBuilder = mcladapter.CommandBuilder{}

	req := minecraft.LaunchRequest{
		ProfileID:      "neoforge-21.1.209",
		RuntimeDir:     ".mc-test/game",
		GameDir:        ".mc-test/pack",
		JavaExecutable: installation.Executable,
		Username:       "Meguru",
		Demo:           false,
		JVMArgs: []string{
			"-Xms1G",
			"-Xmx4G",
		},
	}

	command, err := builder.Build(req)
	if err != nil {
		log.Fatalf("build command: %v", err)
	}

	err = minecraft.Run(ctx, command, os.Stdout, os.Stderr)
	if err != nil {
		log.Fatalf("run command: %v", err)
	}

}
