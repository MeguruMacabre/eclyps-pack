package host

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
	"github.com/MeguruMacabre/eclyps-pack/internal/repoapi"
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
	var progress PublishProgress

	emit := func() {
		if report != nil {
			report(progress)
		}
	}

	progress.Stage = "authorizing"
	emit()

	if err := client.CheckAdmin(ctx); err != nil {
		return PublishResult{}, fmt.Errorf("authorize: %w", err)
	}

	progress.Stage = "scanning"
	emit()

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

	for _, entry := range manifest.Files {
		if err := ctx.Err(); err != nil {
			return PublishResult{}, err
		}

		progress.Stage = "checking"
		progress.File = entry.Path
		emit()

		exists, err := client.HasFile(ctx, entry.SHA256)
		if err != nil {
			return PublishResult{}, err
		}

		if exists {
			progress.Reused++
		} else {
			progress.Stage = "uploading"
			emit()

			if err := uploadPackFile(
				ctx,
				root,
				client,
				entry,
			); err != nil {
				return PublishResult{}, err
			}

			progress.Uploaded++
		}

		progress.Processed++
		emit()
	}

	progress.Stage = "publishing"
	progress.File = ""
	emit()

	if err := client.Publish(ctx, manifest); err != nil {
		return PublishResult{}, err
	}

	progress.Stage = "completed"
	emit()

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
