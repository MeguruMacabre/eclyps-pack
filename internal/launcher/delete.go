package launcher

import (
	"errors"
	"fmt"
	"os"

	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
)

func Delete(instancesDir string, id string) error {
	if !pack.ValidID(id) {
		return fmt.Errorf("invalid pack ID: %s", id)
	}

	root, err := os.OpenRoot(instancesDir)
	if err != nil {
		return err
	}
	defer root.Close()

	info, err := root.Lstat(id)

	if errors.Is(err, os.ErrNotExist) {
		return nil
	}

	if err != nil {
		return err
	}

	if !info.IsDir() {
		return fmt.Errorf(
			"instance is not a directory: %s",
			id,
		)
	}

	if err := root.RemoveAll(id); err != nil {
		return fmt.Errorf(
			"delete instance %s: %w",
			id,
			err,
		)
	}

	return nil
}
