package launcher

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/MeguruMacabre/eclyps-pack/internal/download"
	"github.com/MeguruMacabre/eclyps-pack/internal/java"
	"github.com/MeguruMacabre/eclyps-pack/internal/minecraft"
	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
)

func RepairGame(
	ctx context.Context,
	instance pack.Instance,
	installer minecraft.Installer,
	runtimesDir string,
	report func(InstallProgress),
) error {
	if err := checkInstallDestination(
		filepath.Join(instance.Dir, updateMarker),
	); err != nil {
		return fmt.Errorf("unfinished update: %w", err)
	}

	var progress InstallProgress

	emit := func() {
		if report != nil {
			report(progress)
		}
	}

	progress.Stage = "java"
	progress.Detail = "Temurin"
	emit()

	installation, err := java.Install(
		ctx,
		instance.Metadata.JavaMajor,
		runtimesDir,
		func(p download.Progress) {
			progress.StepCurrent = p.Downloaded
			progress.StepTotal = p.Total
			emit()
		},
	)
	if err != nil {
		return fmt.Errorf("prepare java: %w", err)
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
		return err
	}

	progress.Stage = "completed"
	progress.Detail = ""
	progress.StepCurrent = 0
	progress.StepTotal = 0
	emit()

	return nil
}
