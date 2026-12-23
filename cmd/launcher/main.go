package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/MeguruMacabre/eclyps-pack/internal/java"
	"github.com/MeguruMacabre/eclyps-pack/internal/launcher"
	"github.com/MeguruMacabre/eclyps-pack/internal/minecraft"
	"github.com/MeguruMacabre/eclyps-pack/internal/minecraft/mcladapter"
	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
)

func main() {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		20*time.Minute,
	)
	defer cancel()

	instance, err := pack.Open(
		".mc-test/launcher/parallel-instances/ve-rune",
	)
	if err != nil {
		log.Fatal(err)
	}

	installation, err := java.Install(
		ctx,
		instance.Metadata.JavaMajor,
		"runtimes",
		nil,
	)
	if err != nil {
		log.Fatal(err)
	}

	err = launcher.PrepareGame(
		ctx,
		instance,
		mcladapter.Installer{},
		installation.Executable,
		func(p minecraft.Progress) {
			fmt.Printf(
				"\r%s: %d/%d",
				p.Stage,
				p.Current,
				p.Total,
			)

			if p.Current == p.Total {
				fmt.Println()
			}
		},
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("\nGame preparation completed")
}
