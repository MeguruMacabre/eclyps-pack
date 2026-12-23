package launcher

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
)

type VerifyProgress struct {
	File      string
	Processed int
	Total     int
}

type VerifyResult struct {
	Total    int
	Valid    int
	Missing  []pack.FileEntry
	Modified []pack.FileEntry
}

func Verify(
	ctx context.Context,
	instance pack.Instance,
	report func(VerifyProgress),
) (VerifyResult, error) {
	manifest, err := pack.LoadManifest(
		filepath.Join(instance.Dir, "manifest.json"),
	)
	if err != nil {
		return VerifyResult{}, err
	}

	if err := manifest.Validate(); err != nil {
		return VerifyResult{}, err
	}

	if manifest.Metadata.ID != instance.Metadata.ID ||
		manifest.Metadata.Version != instance.Metadata.Version {
		return VerifyResult{}, fmt.Errorf("instance metadata mismatch")
	}

	if err := checkInstallDestination(
		filepath.Join(instance.Dir, updateMarker),
	); err != nil {
		return VerifyResult{}, fmt.Errorf("unfinished update: %w", err)
	}

	root, err := os.OpenRoot(instance.PackDir())
	if err != nil {
		return VerifyResult{}, err
	}
	defer root.Close()

	result := VerifyResult{
		Total: len(manifest.Files),
	}

	for index, entry := range manifest.Files {
		if err := ctx.Err(); err != nil {
			return VerifyResult{}, err
		}

		local, exists, err := readLocalFile(
			ctx,
			root,
			entry.Path,
		)
		if err != nil {
			return VerifyResult{}, fmt.Errorf(
				"verify %s: %w",
				entry.Path,
				err,
			)
		}

		switch {
		case !exists:
			result.Missing = append(result.Missing, entry)

		case !sameContent(local, entry):
			result.Modified = append(result.Modified, entry)

		default:
			result.Valid++
		}

		if report != nil {
			report(VerifyProgress{
				File:      entry.Path,
				Processed: index + 1,
				Total:     result.Total,
			})
		}
	}

	return result, nil
}
