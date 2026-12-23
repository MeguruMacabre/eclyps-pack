package main

import (
	"fmt"
	"log"
	"os"
	"reflect"

	"github.com/MeguruMacabre/eclyps-pack/internal/settings"
)

func main() {
	path := os.Getenv("ECLYPS_SETTINGS_PATH")

	if path == "" {
		log.Fatal("ECLYPS_SETTINGS_PATH is not set")
	}

	total, err := settings.TotalMemory()
	if err != nil {
		log.Fatal(err)
	}

	defaults := settings.Defaults(
		total,
		"http://127.0.0.1:8080",
		"",
	)

	config, err := settings.Load(path, defaults)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf(
		"Total memory: %.2f GiB\n",
		float64(total)/float64(settings.GiB),
	)

	fmt.Println("Recommended RAM:", defaults.RAMGiB)

	config.Username = "Meguru"
	config.RepositoryURL = "http://127.0.0.1:9090"

	if err := settings.Save(path, config); err != nil {
		log.Fatal(err)
	}

	loaded, err := settings.Load(path, defaults)
	if err != nil {
		log.Fatal(err)
	}

	if !reflect.DeepEqual(config, loaded) {
		log.Fatal("settings mismatch")
	}

	fmt.Printf("\nLoaded settings:\n%+v\n", loaded)

	loaded.ResetRepository(defaults)

	if err := settings.Save(path, loaded); err != nil {
		log.Fatal(err)
	}

	fmt.Println("\nReset repository:", loaded.RepositoryURL)
	fmt.Println("Username preserved:", loaded.Username)
	fmt.Println("RAM preserved:", loaded.RAMGiB)
}
