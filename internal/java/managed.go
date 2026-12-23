package java

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type ManagedStatus struct {
	Installed       bool
	Present         bool
	Version         string
	Architecture    string
	Latest          string
	UpdateAvailable bool
	Checked         bool
	Problem         string
	CheckProblem    string
}

func Managed(ctx context.Context, major int, runtimeDir string, check bool) (ManagedStatus, error) {
	if major <= 0 {
		return ManagedStatus{}, fmt.Errorf("invalid Java major")
	}
	destination := filepath.Join(runtimeDir, fmt.Sprintf("java-%d", major))
	info, err := os.Lstat(destination)
	if errors.Is(err, os.ErrNotExist) {
		return ManagedStatus{}, nil
	}
	if err != nil {
		return ManagedStatus{}, err
	}
	status := ManagedStatus{Present: true}
	if !info.IsDir() {
		status.Problem = "invalid runtime directory"
		return status, nil
	}
	installation, err := inspectRuntime(ctx, destination, major)
	if err != nil {
		status.Problem = err.Error()
		return status, nil
	}
	status.Installed = true
	status.Version = installation.Info.RuntimeVersion
	status.Architecture = installation.Info.Architecture
	if check {
		release, available, err := CheckUpdate(ctx, installation.Info)
		if err != nil {
			return status, err
		}
		status.Latest = release.Version
		status.UpdateAvailable = available
		status.Checked = true
	}
	return status, nil
}

func Remove(major int, runtimeDir string) error {
	if major <= 0 || runtimeDir == "" {
		return fmt.Errorf("invalid runtime")
	}
	return os.RemoveAll(filepath.Join(runtimeDir, fmt.Sprintf("java-%d", major)))
}
