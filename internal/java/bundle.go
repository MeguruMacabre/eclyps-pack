package java

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/MeguruMacabre/eclyps-pack/internal/archive"
	"github.com/MeguruMacabre/eclyps-pack/internal/fsops"
)

func Existing(ctx context.Context, major int, runtimeDir string) (Installation, error) {
	return inspectRuntime(ctx, filepath.Join(runtimeDir, fmt.Sprintf("java-%d", major)), major)
}

// InstallArchive installs a verified, locally downloaded Java distribution without network access.
func InstallArchive(ctx context.Context, major int, runtimeDir, source string, replace bool) (Installation, error) {
	if !replace {
		if current, err := Existing(ctx, major, runtimeDir); err == nil {
			return current, nil
		}
	}
	if err := os.MkdirAll(runtimeDir, 0755); err != nil {
		return Installation{}, err
	}
	stage, err := os.MkdirTemp(runtimeDir, ".java-import-*")
	if err != nil {
		return Installation{}, err
	}
	cleanup := true
	defer func() {
		if cleanup {
			os.RemoveAll(stage)
		}
	}()
	extracted := filepath.Join(stage, "extracted")
	if err := os.Mkdir(extracted, 0755); err != nil {
		return Installation{}, err
	}
	if err := archive.Extract(ctx, source, extracted); err != nil {
		return Installation{}, err
	}
	if _, err := inspectRuntime(ctx, extracted, major); err != nil {
		return Installation{}, err
	}
	dest := filepath.Join(runtimeDir, fmt.Sprintf("java-%d", major))
	backup := filepath.Join(stage, "previous")
	had := false
	if _, err := os.Lstat(dest); err == nil {
		if err := fsops.Rename(dest, backup); err != nil {
			return Installation{}, err
		}
		had = true
	} else if !os.IsNotExist(err) {
		return Installation{}, err
	}
	if err := fsops.Rename(extracted, dest); err != nil {
		if had {
			if rollback := fsops.Rename(backup, dest); rollback != nil {
				cleanup = false
				return Installation{}, fmt.Errorf("Java install failed: %v; backup: %s: %w", err, backup, rollback)
			}
		}
		return Installation{}, err
	}
	return Existing(ctx, major, runtimeDir)
}
