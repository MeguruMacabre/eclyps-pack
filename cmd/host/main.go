package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
)

func main() {
	ctx := context.Background()

	inst, err := pack.Open(".mc-test/host/ve-rune")
	if err != nil {
		log.Fatal(err)
	}

	manifest, err := pack.Scan(ctx, inst)
	if err != nil {
		log.Fatal(err)
	}

	if err := manifest.Validate(); err != nil {
		log.Fatalf("invalid manifest: %v", err)
	}

	fmt.Println("Manifest is valid")

	publicationPath := filepath.Join(inst.Dir, "publication.json")

	if err := pack.SaveManifest(publicationPath, manifest); err != nil {
		log.Fatal(err)
	}

	manifestPath := filepath.Join(inst.Dir, "manifest.json")

	previous, err := pack.LoadManifest(manifestPath)
	if errors.Is(err, os.ErrNotExist) {
		if err := pack.SaveManifest(manifestPath, manifest); err != nil {
			log.Fatal(err)
		}

		fmt.Println("Initial manifest saved")
		return
	}

	if err != nil {
		log.Fatal(err)
	}

	if err := previous.Validate(); err != nil {
		log.Fatalf("invalid previous manifest: %v", err)
	}

	if previous.Metadata.ID != manifest.Metadata.ID {
		log.Fatal("manifest pack ID mismatch")
	}

	changes := pack.Compare(previous, manifest)
	printChanges("Publication", changes)

	update := pack.PlanUpdate(previous, manifest)
	printChanges("Client update", update)
}

func printChanges(title string, changes pack.Changes) {
	fmt.Printf("\n%s:\n", title)

	fmt.Println("Added:", len(changes.Added))
	fmt.Println("Modified:", len(changes.Modified))
	fmt.Println("Removed:", len(changes.Removed))
	fmt.Println("Unchanged:", changes.Unchanged)

	for _, file := range changes.Added {
		fmt.Println("[+] ", file.Path)
	}

	for _, file := range changes.Modified {
		fmt.Println("[~] ", file.Current.Path)
	}

	for _, file := range changes.Removed {
		fmt.Println("[-] ", file.Path)
	}
}
