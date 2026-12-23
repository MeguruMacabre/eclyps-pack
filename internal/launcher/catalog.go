package launcher

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
	"github.com/MeguruMacabre/eclyps-pack/internal/repoapi"
)

type PackStatus string

const (
	StatusNotInstalled    PackStatus = "not_installed"
	StatusInstalled       PackStatus = "installed"
	StatusUpdateAvailable PackStatus = "update_available"
	StatusRepairRequired  PackStatus = "repair_required"
)

type CatalogItem struct {
	Remote           pack.CatalogEntry
	InstalledVersion string
	Status           PackStatus
	Problem          string
}

func Catalog(
	ctx context.Context,
	client *repoapi.Client,
	instancesDir string,
) ([]CatalogItem, error) {
	entries, err := client.Catalog(ctx)
	if err != nil {
		return nil, err
	}

	items := make([]CatalogItem, 0, len(entries))

	for _, entry := range entries {
		if !pack.ValidID(entry.Metadata.ID) {
			return nil, fmt.Errorf(
				"invalid pack ID: %s",
				entry.Metadata.ID,
			)
		}

		dir := filepath.Join(
			instancesDir,
			entry.Metadata.ID,
		)

		status, version, err := inspectLocal(
			dir,
			entry.Metadata,
		)

		item := CatalogItem{
			Remote:           entry,
			InstalledVersion: version,
			Status:           status,
		}

		if err != nil {
			item.Problem = err.Error()
		}

		items = append(items, item)
	}

	return items, nil
}

func inspectLocal(
	dir string,
	remote pack.Metadata,
) (PackStatus, string, error) {
	info, err := os.Lstat(dir)

	if errors.Is(err, os.ErrNotExist) {
		return StatusNotInstalled, "", nil
	}

	if err != nil {
		return StatusRepairRequired, "", err
	}

	if !info.IsDir() {
		return StatusRepairRequired, "", fmt.Errorf(
			"invalid instance directory: %s",
			dir,
		)
	}

	_, err = os.Lstat(filepath.Join(dir, updateMarker))

	if err == nil {
		return StatusRepairRequired, "", fmt.Errorf(
			"interrupted update detected",
		)
	}

	if !errors.Is(err, os.ErrNotExist) {
		return StatusRepairRequired, "", err
	}

	manifest, err := pack.LoadManifest(
		filepath.Join(dir, "manifest.json"),
	)
	if err != nil {
		return StatusRepairRequired, "", err
	}

	if err := manifest.Validate(); err != nil {
		return StatusRepairRequired, "", err
	}

	if manifest.Metadata.ID != remote.ID {
		return StatusRepairRequired, "", fmt.Errorf(
			"pack ID mismatch",
		)
	}

	version := manifest.Metadata.Version

	if version != remote.Version {
		return StatusUpdateAvailable, version, nil
	}

	return StatusInstalled, version, nil
}
