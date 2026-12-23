package launcher

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
)

type UpdateConflict struct {
	Path   string
	Reason string
}

func CheckUpdateConflicts(
	ctx context.Context,
	instance pack.Instance,
	plan UpdatePlan,
) ([]UpdateConflict, error) {
	root, err := os.OpenRoot(instance.PackDir())
	if err != nil {
		return nil, err
	}
	defer root.Close()

	conflicts := make([]UpdateConflict, 0)

	for _, entry := range plan.Changes.Added {
		_, exists, err := readLocalFile(ctx, root, entry.Path)
		if err != nil {
			return nil, err
		}

		if exists {
			conflicts = append(conflicts, UpdateConflict{
				Path:   entry.Path,
				Reason: "unmanaged file already exists",
			})
		}
	}

	for _, change := range plan.Changes.Modified {
		actual, exists, err := readLocalFile(
			ctx,
			root,
			change.Previous.Path,
		)
		if err != nil {
			return nil, err
		}

		if !exists {
			continue
		}

		if sameContent(actual, change.Previous) ||
			sameContent(actual, change.Current) {
			continue
		}

		conflicts = append(conflicts, UpdateConflict{
			Path:   change.Previous.Path,
			Reason: "managed file was modified locally",
		})
	}

	for _, entry := range plan.Changes.Removed {
		actual, exists, err := readLocalFile(
			ctx,
			root,
			entry.Path,
		)
		if err != nil {
			return nil, err
		}

		if !exists {
			continue
		}

		if !sameContent(actual, entry) {
			conflicts = append(conflicts, UpdateConflict{
				Path:   entry.Path,
				Reason: "removed file was modified locally",
			})
		}
	}

	return conflicts, nil
}

func readLocalFile(
	ctx context.Context,
	root *os.Root,
	path string,
) (pack.FileEntry, bool, error) {
	if err := ctx.Err(); err != nil {
		return pack.FileEntry{}, false, err
	}

	localPath, err := filepath.Localize(path)
	if err != nil {
		return pack.FileEntry{}, false, err
	}

	parts := strings.Split(
		localPath,
		string(filepath.Separator),
	)

	for i := range parts {
		current := filepath.Join(parts[:i+1]...)

		info, err := root.Lstat(current)

		if errors.Is(err, os.ErrNotExist) {
			return pack.FileEntry{}, false, nil
		}

		if err != nil {
			return pack.FileEntry{}, false, err
		}

		if info.Mode()&os.ModeSymlink != 0 {
			return pack.FileEntry{}, false, fmt.Errorf(
				"symlink in path: %s",
				current,
			)
		}

		if i < len(parts)-1 && !info.IsDir() {
			return pack.FileEntry{}, false, fmt.Errorf(
				"not a directory: %s",
				current,
			)
		}

		if i == len(parts)-1 && !info.Mode().IsRegular() {
			return pack.FileEntry{}, false, fmt.Errorf(
				"not a regular file: %s",
				current,
			)
		}
	}

	file, err := root.Open(localPath)
	if err != nil {
		return pack.FileEntry{}, false, err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return pack.FileEntry{}, false, err
	}

	if !info.Mode().IsRegular() {
		return pack.FileEntry{}, false, fmt.Errorf(
			"not a regular file: %s",
			path,
		)
	}

	hash := sha256.New()

	size, err := io.Copy(hash, file)
	if err != nil {
		return pack.FileEntry{}, false, err
	}

	if err := ctx.Err(); err != nil {
		return pack.FileEntry{}, false, err
	}

	return pack.FileEntry{
		Path:   path,
		Size:   size,
		SHA256: fmt.Sprintf("%x", hash.Sum(nil)),
	}, true, nil
}

func sameContent(a, b pack.FileEntry) bool {
	return a.Size == b.Size &&
		a.SHA256 == b.SHA256
}
