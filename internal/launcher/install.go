package launcher

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/MeguruMacabre/eclyps-pack/internal/download"
	"github.com/MeguruMacabre/eclyps-pack/internal/java"
	"github.com/MeguruMacabre/eclyps-pack/internal/minecraft"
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

	DownloadedBytes int64
	TotalBytes      int64

	Detail      string
	StepCurrent int64
	StepTotal   int64
}

type InstallRequest struct {
	PackID       string
	InstancesDir string
	RuntimesDir  string
}

func Install(
	ctx context.Context,
	client *repoapi.Client,
	installer minecraft.Installer,
	request InstallRequest,
	report func(InstallProgress),
) (pack.Instance, error) {
	id := request.PackID
	instancesDir := request.InstancesDir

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

	progress, err = downloadPackFiles(
		ctx,
		client,
		instance.PackDir(),
		manifest.Files,
		report,
	)
	if err != nil {
		return pack.Instance{}, err
	}

	if err := ctx.Err(); err != nil {
		return pack.Instance{}, err
	}

	progress.Stage = "java"
	progress.File = ""
	progress.FileDownloaded = 0
	progress.FileTotal = 0
	progress.Detail = "Temurin"
	progress.StepCurrent = 0
	progress.StepTotal = 0
	emit()

	installation, err := java.Install(
		ctx,
		instance.Metadata.JavaMajor,
		request.RuntimesDir,
		func(p download.Progress) {
			progress.StepCurrent = p.Downloaded
			progress.StepTotal = p.Total
			emit()
		},
	)
	if err != nil {
		return pack.Instance{}, fmt.Errorf("install java: %w", err)
	}

	progress.Stage = "game"
	progress.Detail = ""
	progress.StepCurrent = 0
	progress.StepTotal = 0
	emit()

	err = PrepareGame(
		ctx,
		instance,
		installer,
		installation.Executable,
		func(p minecraft.Progress) {
			progress.Detail = p.Stage
			progress.StepCurrent = int64(p.Current)
			progress.StepTotal = int64(p.Total)
			emit()
		},
	)
	if err != nil {
		return pack.Instance{}, err
	}

	if err := ctx.Err(); err != nil {
		return pack.Instance{}, err
	}

	progress.Stage = "saving"
	progress.Detail = ""
	progress.StepCurrent = 0
	progress.StepTotal = 0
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
