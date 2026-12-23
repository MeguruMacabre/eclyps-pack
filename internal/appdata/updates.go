package appdata

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"

	"golang.org/x/mod/semver"
)

func CleanupUpdates(role Role, dataDir, version string) error {
	if _, _, _, err := role.names(); err != nil {
		return err
	}
	dir := filepath.Join(dataDir, "updates")
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	pattern := regexp.MustCompile("^eclyps-" + string(role) + "-([0-9]+\\.[0-9]+\\.[0-9]+)-(windows|darwin|linux)-(amd64|arm64)(-setup\\.exe|\\.pkg|\\.deb)$")
	var errs []error
	for _, entry := range entries {
		match := pattern.FindStringSubmatch(entry.Name())
		if !entry.Type().IsRegular() || match == nil || semver.Compare("v"+match[1], "v"+version) > 0 {
			continue
		}
		if err := root.Remove(entry.Name()); err != nil && !errors.Is(err, os.ErrNotExist) {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
