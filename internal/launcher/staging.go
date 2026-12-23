package launcher

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"

	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
)

func openStagingInstance(
	instancesDir string,
	manifest pack.Manifest,
) (pack.Instance, string, error) {
	stagingDir := filepath.Join(
		instancesDir,
		".staging",
		manifest.Metadata.ID,
		manifest.Metadata.Version,
	)

	if err := os.MkdirAll(stagingDir, 0755); err != nil {
		return pack.Instance{}, "", err
	}

	pendingPath := filepath.Join(
		stagingDir,
		"pending.json",
	)

	instanceDir := filepath.Join(
		stagingDir,
		manifest.Metadata.ID,
	)

	pending, err := pack.LoadManifest(pendingPath)

	switch {
	case errors.Is(err, os.ErrNotExist):
		if err := checkInstallDestination(instanceDir); err != nil {
			return pack.Instance{}, "", err
		}

		if err := pack.SaveManifest(pendingPath, manifest); err != nil {
			return pack.Instance{}, "", err
		}

	case err != nil:
		return pack.Instance{}, "", err

	case !reflect.DeepEqual(pending, manifest):
		return pack.Instance{}, "", fmt.Errorf(
			"staging manifest mismatch",
		)
	}

	instance, err := pack.Open(instanceDir)

	if errors.Is(err, os.ErrNotExist) {
		instance, err = pack.Create(
			stagingDir,
			manifest.Metadata,
		)
	}

	if err != nil {
		return pack.Instance{}, "", err
	}

	if !reflect.DeepEqual(
		instance.Metadata,
		manifest.Metadata,
	) {
		return pack.Instance{}, "", fmt.Errorf(
			"staging metadata mismatch",
		)
	}

	return instance, stagingDir, nil
}
