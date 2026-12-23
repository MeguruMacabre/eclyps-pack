package main

import (
	"context"
	"time"

	"github.com/MeguruMacabre/eclyps-pack/internal/launcher"
	"github.com/MeguruMacabre/eclyps-pack/internal/settings"
)

type DesktopService struct {
	core *launcher.Service
}

func (s *DesktopService) GetSettings() settings.Settings {
	return s.core.Settings()
}

func (s *DesktopService) GetState() launcher.ServiceState {
	return s.core.State()
}

func (s *DesktopService) GetCatalog() (launcher.CatalogResult, error) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		15*time.Second,
	)
	defer cancel()

	return s.core.Catalog(ctx)
}
