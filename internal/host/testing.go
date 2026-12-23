package host

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
)

func SyncTest(ctx context.Context, source pack.Instance, root string, report func(string, int64, int64)) (pack.Instance, error) {
	current, err := pack.ScanRelease(ctx, source)
	if err != nil {
		return pack.Instance{}, err
	}
	dest := filepath.Join(root, current.Metadata.ID)
	test, err := pack.Open(dest)
	if errors.Is(err, os.ErrNotExist) {
		test, err = pack.Create(root, current.Metadata)
	}
	if err != nil {
		return pack.Instance{}, err
	}
	previous, err := pack.LoadManifest(filepath.Join(dest, "manifest.json"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return pack.Instance{}, err
	}
	if err == nil {
		if err := previous.Validate(); err != nil {
			return pack.Instance{}, err
		}
	}
	var oldGame []pack.FileEntry
	if previous.Runtime != nil {
		oldGame = previous.Runtime.Files
	}
	if err := syncTree(ctx, source.GameDir(), test.GameDir(), oldGame, current.Runtime.Files, report); err != nil {
		return pack.Instance{}, err
	}
	if err := syncTree(ctx, source.PackDir(), test.PackDir(), previous.Files, current.Files, report); err != nil {
		return pack.Instance{}, err
	}
	test.Metadata = current.Metadata
	if err := test.SaveMetadata(); err != nil {
		return pack.Instance{}, err
	}
	if err := pack.SaveManifest(filepath.Join(dest, "manifest.json"), current); err != nil {
		return pack.Instance{}, err
	}
	return test, nil
}

func syncTree(ctx context.Context, source, dest string, old, next []pack.FileEntry, report func(string, int64, int64)) error {
	before := map[string]pack.FileEntry{}
	after := map[string]bool{}
	for _, f := range old {
		before[f.Path] = f
	}
	root, err := os.OpenRoot(dest)
	if err != nil {
		return err
	}
	defer root.Close()
	for n, f := range next {
		if err := ctx.Err(); err != nil {
			return err
		}
		after[f.Path] = true
		p, err := filepath.Localize(f.Path)
		if err != nil {
			return err
		}
		info, err := root.Lstat(p)
		if err == nil && !info.Mode().IsRegular() {
			return fmt.Errorf("invalid testing file: %s", p)
		}
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if err != nil || before[f.Path] != f {
			if err := root.MkdirAll(filepath.Dir(p), 0755); err != nil {
				return err
			}
			input, err := os.Open(filepath.Join(source, p))
			if err != nil {
				return err
			}
			tmp, err := os.CreateTemp(dest, ".sync-*")
			if err != nil {
				input.Close()
				return err
			}
			_, copyErr := io.Copy(tmp, input)
			input.Close()
			closeErr := tmp.Close()
			tmpName := filepath.Base(tmp.Name())
			if copyErr != nil {
				root.Remove(tmpName)
				return copyErr
			}
			if closeErr != nil {
				root.Remove(tmpName)
				return closeErr
			}
			mode := os.FileMode(0644)
			if f.Executable {
				mode = 0755
			}
			if err := root.Chmod(tmpName, mode); err != nil {
				root.Remove(tmpName)
				return err
			}
			if err := root.Rename(tmpName, p); err != nil {
				root.Remove(tmpName)
				return err
			}
		}
		if report != nil {
			report(f.Path, int64(n+1), int64(len(next)))
		}
	}
	for _, f := range old {
		if after[f.Path] {
			continue
		}
		p, err := filepath.Localize(f.Path)
		if err != nil {
			return err
		}
		if err := root.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}
