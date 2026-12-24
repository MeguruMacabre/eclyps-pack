package repository

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
)

type StorageStats struct {
	Publications       int
	Releases           int
	Objects            int
	Bytes              int64
	ReferencedObjects  int
	MissingObjects     int
	ReclaimableObjects int
	ReclaimableBytes   int64
	RemovedObjects     int
	RemovedBytes       int64
}

// Inspect every retained release, not only latest.json. Run under the same
// exclusive on-disk lock as the server; recent uploads are never reclaimed.
func (s *PackStore) Maintain(now time.Time, apply bool) (StorageStats, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var stats StorageStats
	refs := map[string]int64{}
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return stats, err
	}
	visit := func(path, id string) error {
		m, err := pack.LoadManifest(path)
		if err != nil {
			return err
		}
		if err := m.Validate(); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		if m.Metadata.ID != id {
			return fmt.Errorf("manifest ID mismatch: %s", path)
		}
		for _, f := range m.AllFiles() {
			if size, ok := refs[f.SHA256]; ok && size != f.Size {
				return fmt.Errorf("inconsistent size of %s", f.SHA256)
			}
			refs[f.SHA256] = f.Size
		}
		return nil
	}
	for _, e := range entries {
		if !pack.ValidID(e.Name()) || !e.IsDir() {
			continue
		}
		root := filepath.Join(s.dir, e.Name())
		// A publication may have a release written but no latest pointer after interruption.
		latest := filepath.Join(root, "latest.json")
		if _, err := os.Lstat(latest); err == nil {
			if err := visit(latest, e.Name()); err != nil {
				return stats, err
			}
			stats.Publications++
		} else if !os.IsNotExist(err) {
			return stats, err
		}
		releases, err := os.ReadDir(filepath.Join(root, "releases"))
		if err != nil {
			return stats, err
		}
		for _, r := range releases {
			if r.IsDir() || !strings.HasSuffix(r.Name(), ".json") || strings.HasPrefix(r.Name(), ".") {
				continue
			}
			if err := visit(filepath.Join(root, "releases", r.Name()), e.Name()); err != nil {
				return stats, err
			}
			stats.Releases++
		}
	}
	stats.ReferencedObjects = len(refs)
	objects, err := os.ReadDir(s.files.dir)
	if err != nil {
		return stats, err
	}
	for hash, size := range refs {
		path, err := s.files.filePath(hash)
		if err != nil {
			return stats, err
		}
		info, err := os.Lstat(path)
		if os.IsNotExist(err) {
			stats.MissingObjects++
			continue
		}
		if err != nil {
			return stats, err
		}
		if !info.Mode().IsRegular() || info.Size() != size {
			stats.MissingObjects++
		}
	}
	// Any inconsistent retained publication blocks deletion completely.
	if apply && stats.MissingObjects != 0 {
		return stats, fmt.Errorf("missing or invalid referenced objects; garbage collection refused")
	}
	type candidate struct {
		path string
		size int64
	}
	var candidates []candidate
	cutoff := now.Add(-7 * 24 * time.Hour)
	for _, o := range objects {
		path, err := s.files.filePath(o.Name())
		if err != nil {
			continue
		}
		info, err := o.Info()
		if err != nil {
			return stats, err
		}
		if !info.Mode().IsRegular() {
			continue
		}
		stats.Objects++
		stats.Bytes += info.Size()
		if _, used := refs[o.Name()]; used || !info.ModTime().Before(cutoff) {
			continue
		}
		stats.ReclaimableObjects++
		stats.ReclaimableBytes += info.Size()
		candidates = append(candidates, candidate{path, info.Size()})
	}
	if apply {
		for _, obj := range candidates {
			if err := os.Remove(obj.path); err != nil {
				return stats, err
			}
			stats.RemovedObjects++
			stats.RemovedBytes += obj.size
		}
	}
	return stats, nil
}
