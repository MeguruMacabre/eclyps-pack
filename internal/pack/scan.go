package pack

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func Scan(
	ctx context.Context,
	instance Instance,
) (Manifest, error) {
	manifest := Manifest{
		Metadata: instance.Metadata,
		Files:    make([]FileEntry, 0),
	}

	var err error
	manifest.Metadata.Icon, err = ReadArtwork(instance, "icon.png")
	if err != nil {
		return Manifest{}, err
	}
	manifest.Metadata.Cover, err = ReadArtwork(instance, "cover.png")
	if err != nil {
		return Manifest{}, err
	}
	root := instance.PackDir()

	err = filepath.WalkDir(
		root,
		func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}

			if err := ctx.Err(); err != nil {
				return err
			}

			if path == root {
				if !entry.IsDir() {
					return fmt.Errorf("pack root is not a directory")
				}

				return nil
			}

			relative, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}

			relative = filepath.ToSlash(relative)

			if shouldExclude(relative) {
				if entry.IsDir() {
					return fs.SkipDir
				}

				return nil
			}

			if entry.Type()&os.ModeSymlink != 0 {
				return fmt.Errorf("symbolic link is not supported: %s", relative)
			}

			if entry.IsDir() {
				return nil
			}

			info, err := entry.Info()
			if err != nil {
				return err
			}

			if !info.Mode().IsRegular() {
				return fmt.Errorf("unsupported file: %s", relative)
			}

			checksum, size, err := hashFile(path)
			if err != nil {
				return fmt.Errorf("hash %s: %w", relative, err)
			}

			manifest.Files = append(
				manifest.Files,
				FileEntry{
					Path:   relative,
					Size:   size,
					SHA256: checksum,
				},
			)

			return nil
		},
	)

	if err != nil {
		return Manifest{}, fmt.Errorf("scan pack: %w", err)
	}

	return manifest, nil
}

func shouldExclude(path string) bool {
	if strings.HasPrefix(strings.ToLower(path)+"/", "config/immersivepanoramas/panorama/") {
		return true
	}
	top, _, _ := strings.Cut(path, "/")

	switch strings.ToLower(top) {
	case "saves", "logs", "crash-reports", "screenshots", "backups", "immersivepanoramas":
		return true
	}

	switch strings.ToLower(filepath.Base(path)) {
	case ".ds_store", "thumbs.db":
		return true
	}

	return false
}
