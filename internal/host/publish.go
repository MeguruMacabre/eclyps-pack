package host

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
	"github.com/MeguruMacabre/eclyps-pack/internal/repoapi"
	"golang.org/x/sync/errgroup"
)

type PublishProgress struct {
	Stage     string
	File      string
	Processed int
	Total     int
	Uploaded  int
	Reused    int
}

type PublishResult struct {
	Manifest pack.Manifest
	Uploaded int
	Reused   int
}

type publicationJob struct {
	entry pack.FileEntry
	count int
}

func Publish(
	ctx context.Context,
	instance pack.Instance,
	client *repoapi.Client,
	report func(PublishProgress),
) (PublishResult, error) {
	var progress PublishProgress
	var mu sync.Mutex

	updateProgress := func(
		stage string,
		file string,
		processed int,
		uploaded int,
		reused int,
	) {
		mu.Lock()
		defer mu.Unlock()

		progress.Stage = stage
		progress.File = file
		progress.Processed += processed
		progress.Uploaded += uploaded
		progress.Reused += reused

		if report != nil {
			report(progress)
		}
	}

	updateProgress("authorizing", "", 0, 0, 0)

	if err := client.CheckAdmin(ctx); err != nil {
		return PublishResult{}, fmt.Errorf("authorize: %w", err)
	}

	updateProgress("scanning", "", 0, 0, 0)

	manifest, err := pack.Scan(ctx, instance)
	if err != nil {
		return PublishResult{}, fmt.Errorf("scan pack: %w", err)
	}

	if err := manifest.Validate(); err != nil {
		return PublishResult{}, fmt.Errorf("validate manifest: %w", err)
	}

	progress.Total = len(manifest.Files)

	root, err := os.OpenRoot(instance.PackDir())
	if err != nil {
		return PublishResult{}, err
	}
	defer root.Close()

	group, groupCtx := errgroup.WithContext(ctx)
	group.SetLimit(4)

	jobs := buildPublicationJobs(manifest.Files)

	for _, job := range jobs {
		if groupCtx.Err() != nil {
			break
		}

		group.Go(func() error {
			if err := groupCtx.Err(); err != nil {
				return err
			}

			entry := job.entry

			updateProgress(
				"checking",
				entry.Path,
				0, 0, 0,
			)

			exists, err := client.HasFile(
				groupCtx,
				entry.SHA256,
			)
			if err != nil {
				return fmt.Errorf(
					"check %s: %w",
					entry.Path,
					err,
				)
			}

			if exists {
				updateProgress(
					"reused",
					entry.Path,
					job.count,
					0,
					job.count,
				)

				return nil
			}

			updateProgress(
				"uploading",
				entry.Path,
				0, 0, 0,
			)

			if err := uploadPackFile(
				groupCtx,
				root,
				client,
				entry,
			); err != nil {
				return err
			}

			updateProgress(
				"uploaded",
				entry.Path,
				job.count,
				1,
				job.count-1,
			)

			return nil
		})
	}

	if err := group.Wait(); err != nil {
		return PublishResult{}, err
	}

	if err := ctx.Err(); err != nil {
		return PublishResult{}, err
	}

	if entries := manifest.Metadata.Artwork(); len(entries) > 0 {
		artworkRoot, err := os.OpenRoot(filepath.Join(instance.Dir, "artwork"))
		if err != nil {
			return PublishResult{}, err
		}
		defer artworkRoot.Close()
		for _, entry := range entries {
			exists, err := client.HasFile(ctx, entry.SHA256)
			if err != nil {
				return PublishResult{}, err
			}
			if !exists {
				if err := uploadPackFile(ctx, artworkRoot, client, entry); err != nil {
					return PublishResult{}, err
				}
			}
		}
	}

	updateProgress("publishing", "", 0, 0, 0)

	if err := client.Publish(ctx, manifest); err != nil {
		return PublishResult{}, err
	}

	updateProgress("completed", "", 0, 0, 0)

	return PublishResult{
		Manifest: manifest,
		Uploaded: progress.Uploaded,
		Reused:   progress.Reused,
	}, nil
}

func uploadPackFile(
	ctx context.Context,
	root *os.Root,
	client *repoapi.Client,
	entry pack.FileEntry,
) error {
	path, err := filepath.Localize(entry.Path)
	if err != nil {
		return err
	}

	file, err := root.Open(path)
	if err != nil {
		return fmt.Errorf("open %s: %w", entry.Path, err)
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return err
	}

	if !info.Mode().IsRegular() {
		return fmt.Errorf("not a regular file: %s", entry.Path)
	}

	if info.Size() != entry.Size {
		return fmt.Errorf(
			"file changed during publication: %s",
			entry.Path,
		)
	}

	return client.UploadFile(ctx, entry, file)
}

func buildPublicationJobs(
	files []pack.FileEntry,
) []publicationJob {
	jobs := make([]publicationJob, 0, len(files))
	indices := make(map[string]int, len(files))

	for _, entry := range files {
		index, exists := indices[entry.SHA256]

		if exists {
			jobs[index].count++
			continue
		}

		indices[entry.SHA256] = len(jobs)

		jobs = append(jobs, publicationJob{
			entry: entry,
			count: 1,
		})
	}

	return jobs
}
