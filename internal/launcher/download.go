package launcher

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/MeguruMacabre/eclyps-pack/internal/download"
	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
	"github.com/MeguruMacabre/eclyps-pack/internal/repoapi"
	"golang.org/x/sync/errgroup"
)

func downloadPackFiles(
	ctx context.Context,
	client *repoapi.Client,
	packDir string,
	files []pack.FileEntry,
	report func(InstallProgress),
) (InstallProgress, error) {
	progress := InstallProgress{
		Stage: "downloading",
		Total: len(files),
	}

	const maxInt64 = 1<<63 - 1

	for _, entry := range files {
		if entry.Size < 0 ||
			entry.Size > maxInt64-progress.TotalBytes {
			return progress, fmt.Errorf("invalid total download size")
		}

		progress.TotalBytes += entry.Size
	}

	if report != nil {
		report(progress)
	}

	var mu sync.Mutex

	group, groupCtx := errgroup.WithContext(ctx)
	group.SetLimit(4)

	for _, entry := range files {
		if groupCtx.Err() != nil {
			break
		}

		group.Go(func() error {
			if err := groupCtx.Err(); err != nil {
				return err
			}

			path, err := filepath.Localize(entry.Path)
			if err != nil {
				return err
			}

			destination := filepath.Join(packDir, path)

			if err := os.MkdirAll(
				filepath.Dir(destination),
				0755,
			); err != nil {
				return err
			}

			var previous int64

			update := func(current int64, completed bool) {
				mu.Lock()
				defer mu.Unlock()

				current = max(0, min(current, entry.Size))

				progress.DownloadedBytes += current - previous
				previous = current

				progress.File = entry.Path
				progress.FileDownloaded = current
				progress.FileTotal = entry.Size

				if completed {
					progress.Processed++
				}

				if report != nil {
					report(progress)
				}
			}

			update(0, false)

			err = client.DownloadFile(
				groupCtx,
				entry,
				destination,
				func(p download.Progress) {
					update(p.Downloaded, false)
				},
			)
			if err != nil {
				return err
			}

			if entry.Executable {
				if err := os.Chmod(destination, 0755); err != nil {
					return err
				}
			}
			update(entry.Size, true)

			return nil
		})
	}

	if err := group.Wait(); err != nil {
		return progress, err
	}

	if err := ctx.Err(); err != nil {
		return progress, err
	}

	return progress, nil
}
