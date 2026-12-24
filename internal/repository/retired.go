package repository

import (
	"errors"
	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
	"golang.org/x/mod/semver"
	"os"
	"path/filepath"
)

func (s *PackStore) VersionFloor(id string) (string, error) {
	if !pack.ValidID(id) {
		return "", ErrInvalidPackID
	}
	m, err := pack.LoadManifest(filepath.Join(s.dir, ".retired", id+".json"))
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	return m.Metadata.Version, err
}

func (s *PackStore) retire(m pack.Metadata) error {
	old, err := s.VersionFloor(m.ID)
	if err != nil {
		return err
	}
	if old != "" && semver.Compare("v"+old, "v"+m.Version) >= 0 {
		return nil
	}
	dir := filepath.Join(s.dir, ".retired")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	return pack.SaveManifest(filepath.Join(dir, m.ID+".json"), pack.Manifest{Metadata: pack.Metadata{ID: m.ID, Version: m.Version}})
}
