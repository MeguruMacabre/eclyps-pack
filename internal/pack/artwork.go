package pack

import (
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
)

const MaxArtworkBytes = 12 << 20

func ReadArtwork(instance Instance, name string) (*FileEntry, error) {
	path := filepath.Join(instance.Dir, "artwork", name)
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > MaxArtworkBytes {
		return nil, fmt.Errorf("invalid artwork: %s", name)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	cfg, format, err := image.DecodeConfig(f)
	f.Close()
	if err != nil || format != "png" || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 4096 || cfg.Height > 4096 {
		return nil, fmt.Errorf("artwork must be a PNG no larger than 4096x4096: %s", name)
	}
	checksum, size, err := hashFile(path)
	if err != nil {
		return nil, err
	}
	return &FileEntry{Path: name, Size: size, SHA256: checksum}, nil
}

func (m Metadata) Artwork() []FileEntry {
	var entries []FileEntry
	if m.Icon != nil {
		entries = append(entries, *m.Icon)
	}
	if m.Cover != nil {
		entries = append(entries, *m.Cover)
	}
	return entries
}

func validateArtwork(entry *FileEntry, name string) error {
	if entry == nil {
		return nil
	}
	if entry.Path != name || entry.Size <= 0 || entry.Size > MaxArtworkBytes || !validSHA256(entry.SHA256) {
		return fmt.Errorf("invalid %s artwork", name)
	}
	return nil
}
