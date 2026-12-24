package launcher

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/MeguruMacabre/eclyps-pack/internal/fsops"
	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
	"github.com/MeguruMacabre/eclyps-pack/internal/repoapi"
)

type PackStatus string

const (
	StatusNotInstalled    PackStatus = "not_installed"
	StatusInstalled       PackStatus = "installed"
	StatusUpdateAvailable PackStatus = "update_available"
	StatusRepairRequired  PackStatus = "repair_required"
	StatusUnpublished     PackStatus = "unpublished"
)

type CatalogItem struct {
	Remote           pack.CatalogEntry
	InstalledVersion string
	Status           PackStatus
	Problem          string
	Compatible       bool
	InstalledAt      int64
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
	seen := map[string]bool{}

	for _, entry := range entries {
		if !entry.Prepared {
			continue
		}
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
			Compatible:       entry.Prepared && entry.Metadata.Platform == pack.Platform(),
		}

		if err != nil {
			item.Problem = err.Error()
		}

		if !item.Compatible {
			item.Problem = "Несовместимая платформа: " + entry.Metadata.Platform
		}
		item.InstalledAt = installedAt(dir)
		items = append(items, item)
		seen[entry.Metadata.ID] = true
	}
	local, err := localCatalogItems(instancesDir)
	if err != nil {
		return nil, err
	}
	for _, item := range local {
		if seen[item.Remote.Metadata.ID] {
			continue
		}
		item.Status = StatusUnpublished
		item.Problem = "Сборка удалена из репозитория"
		items = append(items, item)
	}

	sortCatalog(items)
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

	if err := fsops.CheckPending(dir); err != nil {
		return StatusRepairRequired, "", err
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
	i, err := pack.Open(dir)
	if err != nil || i.Metadata.ID != remote.ID || i.Metadata.Version != version {
		return StatusRepairRequired, version, fmt.Errorf("instance metadata mismatch")
	}
	if manifest.Runtime == nil && remote.Platform != "" {
		return StatusRepairRequired, version, fmt.Errorf("pack requires reinstallation with prepared game")
	}

	if version != remote.Version {
		return StatusUpdateAvailable, version, nil
	}

	return StatusInstalled, version, nil
}

func installedAt(dir string) int64 {
	for _, file := range []string{"installed-at", "pack.json"} {
		if info, err := os.Stat(filepath.Join(dir, file)); err == nil {
			return info.ModTime().UnixNano()
		}
	}
	return time.Time{}.UnixNano()
}
func sortCatalog(items []CatalogItem) {
	sort.SliceStable(items, func(i, j int) bool {
		a, b := items[i], items[j]
		ai, bi := a.Status != StatusNotInstalled, b.Status != StatusNotInstalled
		if ai != bi {
			return ai
		}
		if ai && a.InstalledAt != b.InstalledAt {
			return a.InstalledAt > b.InstalledAt
		}
		return strings.ToLower(a.Remote.Metadata.Name) < strings.ToLower(b.Remote.Metadata.Name)
	})
}
