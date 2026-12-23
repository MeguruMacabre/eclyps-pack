package repository

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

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
