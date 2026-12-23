package main

import (
	"errors"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/MeguruMacabre/eclyps-pack/internal/repository"
)

func main() {
	adminKey := os.Getenv("ECLYPS_ADMIN_KEY")
	if adminKey == "" {
		slog.Error("ECLYPS_ADMIN_KEY environment variable not set")
		os.Exit(1)
	}

	data := os.Getenv("ECLYPS_REPOSITORY_DATA_DIR")
	if data == "" {
		data = "data"
	}
	addr := os.Getenv("ECLYPS_REPOSITORY_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	files, err := repository.NewFileStore(data)
	if err != nil {
		slog.Error("initialize file store", "error", err)
		os.Exit(1)
	}

	packs, err := repository.NewPackStore(data, files)
	if err != nil {
		slog.Error("initialize pack store", "error", err)
		os.Exit(1)
	}

	router := repository.NewRouter(adminKey, files, packs)
	if updates := os.Getenv("ECLYPS_UPDATES_DIR"); updates != "" {
		router.StaticFS("/updates", http.Dir(updates))
	}

	server := &http.Server{
		Addr:              addr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	slog.Info("repository started", "address", server.Addr)

	if err := server.ListenAndServe(); err != nil &&
		!errors.Is(err, http.ErrServerClosed) {
		slog.Error("repository failed", "error", err)
		os.Exit(1)
	}
}
