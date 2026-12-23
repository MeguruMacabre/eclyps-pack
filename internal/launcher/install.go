package launcher

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/MeguruMacabre/eclyps-pack/internal/download"
	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
	"github.com/MeguruMacabre/eclyps-pack/internal/repoapi"
)

type InstallProgress struct {
	Stage          string
	File           string
	Processed      int
	Total          int
	FileDownloaded int64
	FileTotal      int64
}

func Install(
	ctx context.Context,
	client *repoapi.Client,
	instancesDir string,
	id string,
	report func(InstallProgress),
) (pack.Instance, error) {
	var progress InstallProgress

	emit := func() {
		if report != nil {
			report(progress)
		}
	}

	progress.Stage = "manifest"
	emit()

	manifest, err := client.Latest(ctx, id)
	if err != nil {
		return pack.Instance{}, err
	}

	finalDir := filepath.Join(
		instancesDir,
		manifest.Metadata.ID,
	)

	if err := os.MkdirAll(instancesDir, 0755); err != nil {
		return pack.Instance{}, err
	}

	if err := checkInstallDestination(finalDir); err != nil {
		return pack.Instance{}, err
	}

	stagingDir, err := os.MkdirTemp(
		instancesDir,
		".install-"+id+"-*",
	)
	if err != nil {
		return pack.Instance{}, err
	}
	defer os.RemoveAll(stagingDir)

	instance, err := pack.Create(
		stagingDir,
		manifest.Metadata,
	)
	if err != nil {
		return pack.Instance{}, err
	}

	progress.Total = len(manifest.Files)

	for _, entry := range manifest.Files {
		if err := ctx.Err(); err != nil {
			return pack.Instance{}, err
		}

		path, err := filepath.Localize(entry.Path)
		if err != nil {
			return pack.Instance{}, err
		}

		destination := filepath.Join(
			instance.PackDir(),
			path,
		)

		if err := os.MkdirAll(
			filepath.Dir(destination),
			0755,
		); err != nil {
			return pack.Instance{}, err
		}

		progress.Stage = "downloading"
		progress.File = entry.Path
		progress.FileDownloaded = 0
		progress.FileTotal = entry.Size
		emit()

		err = client.DownloadFile(
			ctx,
			entry,
			destination,
			func(p download.Progress) {
				progress.FileDownloaded = p.Downloaded
				emit()
			},
		)
		if err != nil {
			return pack.Instance{}, err
		}

		progress.Processed++
		progress.FileDownloaded = entry.Size
		emit()
	}

	if err := ctx.Err(); err != nil {
		return pack.Instance{}, err
	}

	progress.Stage = "saving"
	progress.File = ""
	emit()

	manifestPath := filepath.Join(
		instance.Dir,
		"manifest.json",
	)

	if err := pack.SaveManifest(
		manifestPath,
		manifest,
	); err != nil {
		return pack.Instance{}, err
	}

	if err := checkInstallDestination(finalDir); err != nil {
		return pack.Instance{}, err
	}

	if err := os.Rename(instance.Dir, finalDir); err != nil {
		return pack.Instance{}, err
	}

	instance.Dir = finalDir

	progress.Stage = "completed"
	emit()

	return instance, nil
}

func checkInstallDestination(dir string) error {
	_, err := os.Lstat(dir)

	if errors.Is(err, os.ErrNotExist) {
		return nil
	}

	if err != nil {
		return err
	}

	return fmt.Errorf(
		"instance already exists: %s",
		dir,
	)
}
