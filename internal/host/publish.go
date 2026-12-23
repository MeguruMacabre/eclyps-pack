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

func Publish(
	ctx context.Context,
	instance pack.Instance,
	client *repoapi.Client,
	report func(PublishProgress),
) (PublishResult, error) {
	manifest, err := pack.ScanRelease(ctx, instance)
	if err != nil {
		return PublishResult{}, err
	}
	return publishManifest(ctx, instance, client, manifest, nil, report)
}

func publishManifest(ctx context.Context, instance pack.Instance, client *repoapi.Client, manifest pack.Manifest, known map[string]bool, report func(PublishProgress)) (PublishResult, error) {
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

	if err := manifest.Validate(); err != nil {
		return PublishResult{}, fmt.Errorf("validate manifest: %w", err)
	}

	progress.Total = len(manifest.AllFiles())

	type src struct {
		dir   string
		entry pack.FileEntry
		count int
	}
	jobs := []src{}
	for _, entry := range manifest.Files {
		jobs = append(jobs, src{instance.PackDir(), entry, 1})
	}
	for _, entry := range manifest.Runtime.Files {
		jobs = append(jobs, src{instance.GameDir(), entry, 1})
	}
	jobs = append(jobs, src{instance.RuntimeDir(), manifest.Runtime.Java.File, 1})
	for _, entry := range manifest.Metadata.Artwork() {
		jobs = append(jobs, src{filepath.Join(instance.Dir, "artwork"), entry, 1})
	}
	unique := make([]src, 0, len(jobs))
	indices := map[string]int{}
	for _, job := range jobs {
		if idx, ok := indices[job.entry.SHA256]; ok {
			unique[idx].count++
		} else {
			indices[job.entry.SHA256] = len(unique)
			unique = append(unique, job)
		}
	}
	group, groupCtx := errgroup.WithContext(ctx)
	group.SetLimit(8)
	for _, job := range unique {
		if groupCtx.Err() != nil {
			break
		}
		group.Go(func() error {
			entry := job.entry
			updateProgress("checking", entry.Path, 0, 0, 0)
			exists := known[entry.SHA256]
			if !exists {
				var err error
				exists, err = client.HasFile(groupCtx, entry.SHA256)
				if err != nil {
					return err
				}
			}
			if exists {
				updateProgress("reused", entry.Path, job.count, 0, job.count)
				return nil
			}
			root, err := os.OpenRoot(job.dir)
			if err != nil {
				return err
			}
			defer root.Close()
			updateProgress("uploading", entry.Path, 0, 0, 0)
			if err := uploadPackFile(groupCtx, root, client, entry); err != nil {
				return err
			}
			updateProgress("uploaded", entry.Path, job.count, 1, job.count-1)
			return nil
		})
	}
	if err := group.Wait(); err != nil {
		return PublishResult{}, err
	}
	if err := ctx.Err(); err != nil {
		return PublishResult{}, err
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
