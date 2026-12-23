package launcher

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
	"github.com/MeguruMacabre/eclyps-pack/internal/repoapi"
)

type RepairResult struct {
	Restored int
	Skipped  []pack.FileEntry
}

func Repair(
	ctx context.Context,
	instance pack.Instance,
	client *repoapi.Client,
	report func(InstallProgress),
) (RepairResult, error) {
	var result RepairResult

	verification, err := Verify(ctx, instance, nil)
	if err != nil {
		return result, err
	}

	candidates := make(
		[]pack.FileEntry,
		0,
		len(verification.Missing)+len(verification.Modified),
	)

	candidates = append(candidates, verification.Missing...)
	candidates = append(candidates, verification.Modified...)

	files := make([]pack.FileEntry, 0, len(candidates))

	for _, entry := range candidates {
		if isRepairable(entry.Path, instance.Metadata.UpdateDirs) {
			files = append(files, entry)
		} else {
			result.Skipped = append(result.Skipped, entry)
		}
	}

	if len(files) == 0 {
		return result, nil
	}

	stagingDir, err := os.MkdirTemp(
		instance.Dir,
		".repair-*",
	)
	if err != nil {
		return result, err
	}
	defer os.RemoveAll(stagingDir)

	progress, err := downloadPackFiles(
		ctx,
		client,
		stagingDir,
		files,
		report,
	)
	if err != nil {
		return result, err
	}

	root, err := os.OpenRoot(instance.Dir)
	if err != nil {
		return result, err
	}
	defer root.Close()

	packRoot, err := os.OpenRoot(instance.PackDir())
	if err != nil {
		return result, err
	}
	defer packRoot.Close()

	progress.Stage = "repairing"
	progress.File = ""

	if report != nil {
		report(progress)
	}

	for _, entry := range files {
		if err := ctx.Err(); err != nil {
			return result, err
		}

		local, exists, err := readLocalFile(
			ctx,
			packRoot,
			entry.Path,
		)
		if err != nil {
			return result, err
		}

		if exists && sameContent(local, entry) {
			continue
		}

		path, err := filepath.Localize(entry.Path)
		if err != nil {
			return result, err
		}

		source := filepath.Join(
			filepath.Base(stagingDir),
			path,
		)

		target := filepath.Join("pack", path)

		if err := root.MkdirAll(
			filepath.Dir(target),
			0755,
		); err != nil {
			return result, err
		}

		if err := root.Rename(source, target); err != nil {
			return result, fmt.Errorf(
				"restore %s: %w",
				entry.Path,
				err,
			)
		}

		result.Restored++

		progress.File = entry.Path

		if report != nil {
			report(progress)
		}
	}

	progress.Stage = "completed"
	progress.File = ""

	if report != nil {
		report(progress)
	}

	return result, nil
}

func isRepairable(path string, dirs []string) bool {
	for _, dir := range dirs {
		if strings.HasPrefix(path, dir+"/") {
			return true
		}
	}

	return false
}
