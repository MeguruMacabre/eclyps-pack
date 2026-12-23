package launcher

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/MeguruMacabre/eclyps-pack/internal/fsops"
	"github.com/MeguruMacabre/eclyps-pack/internal/minecraft"
	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
	"github.com/MeguruMacabre/eclyps-pack/internal/repoapi"
)

type ReinstallResult struct {
	Instance  pack.Instance
	BackupDir string
}

func Reinstall(
	ctx context.Context,
	client *repoapi.Client,
	installer minecraft.Installer,
	request InstallRequest,
	report func(InstallProgress),
) (ReinstallResult, error) {
	if !pack.ValidID(request.PackID) {
		return ReinstallResult{}, fmt.Errorf("invalid pack ID")
	}

	finalDir := filepath.Join(
		request.InstancesDir,
		request.PackID,
	)

	if err := fsops.CheckPending(finalDir); err != nil {
		return ReinstallResult{}, err
	}
	info, err := os.Lstat(finalDir)
	if err != nil {
		return ReinstallResult{}, err
	}

	if !info.IsDir() {
		return ReinstallResult{}, fmt.Errorf("invalid instance directory")
	}

	if err := checkInstallDestination(
		filepath.Join(finalDir, updateMarker),
	); err != nil {
		return ReinstallResult{}, err
	}

	stagingDir, err := os.MkdirTemp(
		request.InstancesDir,
		".reinstall-*",
	)
	if err != nil {
		return ReinstallResult{}, err
	}
	cleanupStage := true
	defer func() {
		if cleanupStage {
			os.RemoveAll(stagingDir)
		}
	}()

	stagedRequest := request
	stagedRequest.InstancesDir = stagingDir

	instance, err := Install(
		ctx,
		client,
		installer,
		stagedRequest,
		func(p InstallProgress) {
			if p.Stage == "completed" {
				p.Stage = "prepared"
			}

			if report != nil {
				report(p)
			}
		},
	)
	if err != nil {
		return ReinstallResult{}, err
	}

	if report != nil {
		report(InstallProgress{
			Stage: "preserving",
		})
	}

	for _, dir := range []string{
		"saves",
		"screenshots",
		"immersivepanoramas",
		"config/immersivepanoramas/panorama",
	} {
		source := filepath.Join(finalDir, "pack", dir)
		target := filepath.Join(instance.PackDir(), dir)

		if err := preservePlayerDir(source, target); err != nil {
			return ReinstallResult{}, err
		}
	}

	backupRoot := filepath.Join(
		request.InstancesDir,
		".backups",
	)

	if err := os.MkdirAll(backupRoot, 0755); err != nil {
		return ReinstallResult{}, err
	}

	backupDir, err := os.MkdirTemp(
		backupRoot,
		request.PackID+"-*",
	)
	if err != nil {
		return ReinstallResult{}, err
	}
	defer os.Remove(backupDir)

	backupPath := filepath.Join(
		backupDir,
		request.PackID,
	)

	if err := ctx.Err(); err != nil {
		return ReinstallResult{}, err
	}

	if report != nil {
		report(InstallProgress{
			Stage: "replacing",
		})
	}

	if info, err := os.Stat(filepath.Join(finalDir, "installed-at")); err == nil {
		_ = os.Chtimes(filepath.Join(instance.Dir, "installed-at"), info.ModTime(), info.ModTime())
	}
	preserve, err := fsops.Replace(ctx, finalDir, instance.Dir, backupPath)
	if preserve {
		cleanupStage = false
	}
	if err != nil {
		return ReinstallResult{BackupDir: backupPath}, err
	}

	instance.Dir = finalDir

	if report != nil {
		report(InstallProgress{
			Stage: "completed",
		})
	}

	return ReinstallResult{
		Instance:  instance,
		BackupDir: backupPath,
	}, nil
}

func preservePlayerDir(source, target string) error {
	info, err := os.Lstat(source)

	if errors.Is(err, os.ErrNotExist) {
		return nil
	}

	if err != nil {
		return err
	}

	if !info.IsDir() {
		return fmt.Errorf(
			"not a directory: %s",
			source,
		)
	}

	return os.CopyFS(target, os.DirFS(source))
}
