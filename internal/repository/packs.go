package repository

import (
	"errors"
	"fmt"
	"golang.org/x/mod/semver"
	"os"
	"path/filepath"
	"reflect"
	"sync"

	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
)

var (
	ErrInvalidManifest = errors.New("invalid manifest")
	ErrFileUnavailable = errors.New("file unavailable")
	ErrVersionConflict = errors.New("version already exists")
	ErrInvalidPackID   = errors.New("invalid pack id")
)

type PackStore struct {
	dir   string
	files *FileStore
	mu    sync.Mutex
}

func NewPackStore(root string, files *FileStore) (*PackStore, error) {
	dir, err := filepath.Abs(filepath.Join(root, "packs"))
	if err != nil {
		return nil, err
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}

	return &PackStore{
		dir:   dir,
		files: files,
	}, nil
}

func (s *PackStore) Publish(manifest pack.Manifest) error {
	if err := manifest.Validate(); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidManifest, err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	version := manifest.Metadata.Version
	if !semver.IsValid("v" + version) {
		return fmt.Errorf("%w: version must be semantic", ErrInvalidManifest)
	}
	latest, err := s.Latest(manifest.Metadata.ID)
	if err == nil {
		cmp := semver.Compare("v"+version, "v"+latest.Metadata.Version)
		if cmp < 0 {
			return ErrVersionConflict
		}
		if cmp == 0 && !reflect.DeepEqual(latest, manifest) {
			return ErrVersionConflict
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	floor, floorErr := s.VersionFloor(manifest.Metadata.ID)
	if floorErr != nil {
		return floorErr
	}
	if floor != "" && semver.Compare("v"+version, "v"+floor) <= 0 {
		// A failed deletion may have left the same live release in place.
		if err != nil || !reflect.DeepEqual(latest, manifest) {
			return ErrVersionConflict
		}
	}

	for _, file := range manifest.AllFiles() {
		filename, err := s.files.filePath(file.SHA256)
		if err != nil {
			return err
		}

		info, err := os.Stat(filename)
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("%w: %s", ErrFileUnavailable, file.Path)
		}

		if err != nil {
			return err
		}

		if !info.Mode().IsRegular() || info.Size() != file.Size {
			return fmt.Errorf("%w: %s", ErrFileUnavailable, file.Path)
		}
	}

	dir := filepath.Join(s.dir, manifest.Metadata.ID)
	releasesDir := filepath.Join(dir, "releases")

	if err := os.MkdirAll(releasesDir, 0o755); err != nil {
		return err
	}

	releasePath := filepath.Join(
		releasesDir,
		manifest.Metadata.Version+".json",
	)

	previous, err := pack.LoadManifest(releasePath)

	switch {
	case err == nil:
		if !reflect.DeepEqual(previous, manifest) {
			return ErrVersionConflict
		}

	case errors.Is(err, os.ErrNotExist):
		if err := pack.SaveManifest(releasePath, manifest); err != nil {
			return err
		}

	default:
		return err
	}

	return pack.SaveManifest(
		filepath.Join(dir, "latest.json"),
		manifest,
	)
}

func (s *PackStore) Latest(id string) (pack.Manifest, error) {
	if !pack.ValidID(id) {
		return pack.Manifest{}, ErrInvalidPackID
	}

	return pack.LoadManifest(
		filepath.Join(s.dir, id, "latest.json"),
	)
}

func (s *PackStore) List() ([]pack.CatalogEntry, error) {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil, err
	}

	catalog := make([]pack.CatalogEntry, 0)

	for _, entry := range entries {
		if !entry.IsDir() || !pack.ValidID(entry.Name()) {
			continue
		}

		manifest, err := s.Latest(entry.Name())

		if errors.Is(err, os.ErrNotExist) {
			continue
		}

		if err != nil {
			return nil, err
		}

		var size int64

		for _, file := range manifest.AllFiles() {
			size += file.Size
		}

		catalog = append(catalog, pack.CatalogEntry{
			Metadata:  manifest.Metadata,
			FileCount: len(manifest.AllFiles()),
			Prepared:  manifest.Runtime != nil,
			Java: func() *pack.JavaArtifact {
				if manifest.Runtime != nil {
					return &manifest.Runtime.Java
				}
				return nil
			}(),
			PackSize: size,
		})
	}

	return catalog, nil
}

var ErrInvalidVersion = errors.New("invalid pack version")

func (s *PackStore) Release(id, version string) (pack.Manifest, error) {
	if !pack.ValidID(id) {
		return pack.Manifest{}, ErrInvalidPackID
	}

	if !pack.ValidVersion(version) {
		return pack.Manifest{}, ErrInvalidVersion
	}

	return pack.LoadManifest(
		filepath.Join(
			s.dir,
			id,
			"releases",
			version+".json",
		),
	)
}
