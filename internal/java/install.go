package java

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/MeguruMacabre/eclyps-pack/internal/archive"
	"github.com/MeguruMacabre/eclyps-pack/internal/download"
)

func Install(
	ctx context.Context,
	major int,
	runtimeDir string,
	report func(download.Progress),
) (Installation, error) {
	if err := os.MkdirAll(runtimeDir, 0755); err != nil {
		return Installation{}, err
	}

	destination := filepath.Join(
		runtimeDir,
		fmt.Sprintf("java-%d", major),
	)

	if _, err := os.Stat(destination); err == nil {
		return inspectRuntime(ctx, destination, major)
	} else if !errors.Is(err, os.ErrNotExist) {
		return Installation{}, err
	}

	release, err := LatestRelease(ctx, major)
	if err != nil {
		return Installation{}, err
	}

	tempDir, err := os.MkdirTemp(runtimeDir, ".java-*")
	if err != nil {
		return Installation{}, err
	}
	defer os.RemoveAll(tempDir)

	extracted, err := prepareRuntime(
		ctx, major, release, tempDir, report,
	)
	if err != nil {
		return Installation{}, err
	}

	if err := os.Rename(extracted, destination); err != nil {
		return Installation{}, err
	}

	return inspectRuntime(ctx, destination, major)
}

func prepareRuntime(
	ctx context.Context,
	major int,
	release Release,
	tempDir string,
	report func(download.Progress),
) (string, error) {
	request := download.Request{
		URL:    release.URL,
		Path:   filepath.Join(tempDir, filepath.Base(release.Name)),
		SHA256: release.Checksum,
		Size:   release.Size,
	}

	if err := download.Download(ctx, request, report); err != nil {
		return "", err
	}

	extracted := filepath.Join(tempDir, "extracted")

	if err := os.MkdirAll(extracted, 0755); err != nil {
		return "", err
	}

	if err := archive.Extract(ctx, request.Path, extracted); err != nil {
		return "", err
	}

	if _, err := inspectRuntime(ctx, extracted, major); err != nil {
		return "", err
	}

	return extracted, nil
}
