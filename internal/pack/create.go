package pack

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var idPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

var reservedIDPattern = regexp.MustCompile(
	`^(con|prn|aux|nul|com[1-9]|lpt[1-9])$`,
)

func Create(
	root string,
	metadata Metadata,
) (result Instance, err error) {
	if strings.TrimSpace(metadata.Name) == "" {
		return Instance{}, fmt.Errorf("pack name is required")
	}

	if !idPattern.MatchString(metadata.ID) ||
		reservedIDPattern.MatchString(metadata.ID) {
		return Instance{}, fmt.Errorf("invalid pack id: %q", metadata.ID)
	}

	if strings.TrimSpace(root) == "" {
		return Instance{}, fmt.Errorf("root directory is required")
	}

	root, err = filepath.Abs(root)
	if err != nil {
		return Instance{}, fmt.Errorf("resolve root: %w", err)
	}

	if err := os.MkdirAll(root, 0o755); err != nil {
		return Instance{}, fmt.Errorf("create root: %w", err)
	}

	instance := Instance{
		Dir:      filepath.Join(root, metadata.ID),
		Metadata: metadata,
	}

	if err := os.Mkdir(instance.Dir, 0o755); err != nil {
		return Instance{}, fmt.Errorf("create instance: %w", err)
	}

	defer func() {
		if err != nil {
			if cleanupErr := os.RemoveAll(instance.Dir); cleanupErr != nil {
				err = errors.Join(err, cleanupErr)
			}
		}
	}()

	if err := os.Mkdir(instance.GameDir(), 0o755); err != nil {
		return Instance{}, fmt.Errorf("create game directory: %w", err)
	}

	if err := os.Mkdir(instance.PackDir(), 0o755); err != nil {
		return Instance{}, fmt.Errorf("create pack directory: %w", err)
	}

	if err := instance.SaveMetadata(); err != nil {
		return Instance{}, err
	}

	return instance, nil
}
