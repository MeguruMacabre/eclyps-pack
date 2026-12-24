package repository

import (
	"errors"
	"fmt"
	"golang.org/x/mod/semver"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
)

var ErrPublicationChanged = errors.New("publication changed; refresh and confirm again")

func (s *PackStore) Delete(id, version string) error {
	if !pack.ValidID(id) {
		return ErrInvalidPackID
	}
	if !pack.ValidVersion(version) {
		return ErrInvalidVersion
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	current, err := s.Latest(id)
	if errors.Is(err, os.ErrNotExist) {
		return os.ErrNotExist
	}
	if err != nil {
		return err
	}
	if current.Metadata.Version != version {
		return ErrPublicationChanged
	}
	// Older server builds allowed selecting an older release as latest.
	// Reserve every historical version before discarding manifests.
	releases, err := os.ReadDir(filepath.Join(s.dir, id, "releases"))
	if err != nil {
		return err
	}
	for _, entry := range releases {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		v := strings.TrimSuffix(entry.Name(), ".json")
		if semver.IsValid("v"+v) && semver.Compare("v"+v, "v"+current.Metadata.Version) > 0 {
			current.Metadata.Version = v
		}
	}
	if err := s.retire(current.Metadata); err != nil {
		return err
	}
	trash, err := os.MkdirTemp(s.dir, ".deleted-"+id+"-")
	if err != nil {
		return err
	}
	if err := os.Rename(filepath.Join(s.dir, id), filepath.Join(trash, "publication")); err != nil {
		_ = os.Remove(trash)
		return fmt.Errorf("remove publication: %w", err)
	}
	if err := os.RemoveAll(trash); err != nil {
		slog.Warn("publication removed from catalog; cleanup pending", "path", trash, "error", err)
	}
	return nil
}
