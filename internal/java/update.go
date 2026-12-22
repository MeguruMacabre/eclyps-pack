package java

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/MeguruMacabre/eclyps-pack/internal/download"
)

func CheckUpdate(
	ctx context.Context,
	info Info,
) (Release, bool, error) {
	major, err := info.MajorVersion()
	if err != nil {
		return Release{}, false, err
	}

	release, err := LatestRelease(ctx, major)
	if err != nil {
		return Release{}, false, err
	}

	comparison, err := CompareVersions(
		info.RuntimeVersion,
		release.Version,
	)
	if err != nil {
		return Release{}, false, err
	}

	return release, comparison < 0, nil
}

func Update(
	ctx context.Context,
	major int,
	runtimeDir string,
	report func(download.Progress),
) (Installation, error) {
	destination := filepath.Join(
		runtimeDir,
		fmt.Sprintf("java-%d", major),
	)

	current, err := inspectRuntime(ctx, destination, major)
	if err != nil {
		return Installation{}, err
	}

	release, available, err := CheckUpdate(ctx, current.Info)
	if err != nil {
		return Installation{}, err
	}

	if !available {
		return current, nil
	}

	tempDir, err := os.MkdirTemp(runtimeDir, ".java-update-*")
	if err != nil {
		return Installation{}, err
	}

	keepTemp := false

	defer func() {
		if !keepTemp {
			os.RemoveAll(tempDir)
		}
	}()

	extracted, err := prepareRuntime(
		ctx, major, release, tempDir, report,
	)
	if err != nil {
		return Installation{}, err
	}

	backup := filepath.Join(tempDir, "previous")

	if err := os.Rename(destination, backup); err != nil {
		return Installation{}, err
	}

	keepTemp = true

	installErr := os.Rename(extracted, destination)

	if installErr == nil {
		updated, err := inspectRuntime(ctx, destination, major)
		if err == nil {
			keepTemp = false
			return updated, nil
		}

		installErr = err

		if err := os.Rename(destination, extracted); err != nil {
			return Installation{}, fmt.Errorf(
				"backup preserved at %s: %w",
				backup,
				errors.Join(installErr, err),
			)
		}
	}

	if err := os.Rename(backup, destination); err != nil {
		return Installation{}, fmt.Errorf(
			"rollback failed, backup preserved at %s: %w",
			backup,
			errors.Join(installErr, err),
		)
	}

	keepTemp = false

	return Installation{}, fmt.Errorf(
		"update failed, previous runtime restored: %w",
		installErr,
	)
}
