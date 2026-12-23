package launcher

import (
	"context"
	"fmt"

	"github.com/MeguruMacabre/eclyps-pack/internal/download"
	"github.com/MeguruMacabre/eclyps-pack/internal/java"
)

func (s *Service) JavaStatus(ctx context.Context, major int, check bool) (java.ManagedStatus, error) {
	ctx, finish, err := s.begin(ctx, "checking_java", "", false)
	if err != nil {
		return java.ManagedStatus{}, err
	}
	defer finish()
	status, err := java.Managed(ctx, major, s.options.RuntimesDir, false)
	if err != nil || !check {
		return status, err
	}
	_, artifact, err := s.repositoryJava(ctx, major)
	if err != nil {
		return status, err
	}
	status.Latest = artifact.Version
	status.Checked = true
	if status.Installed {
		cmp, err := java.CompareVersions(status.Version, artifact.Version)
		if err != nil {
			return status, err
		}
		status.UpdateAvailable = cmp < 0
	}
	return status, nil
}

func (s *Service) InstallJava(ctx context.Context, major int, report func(download.Progress)) (java.ManagedStatus, error) {
	ctx, finish, err := s.begin(ctx, "installing_java", "", true)
	if err != nil {
		return java.ManagedStatus{}, err
	}
	defer finish()
	status, err := java.Managed(ctx, major, s.options.RuntimesDir, false)
	if err != nil {
		return status, err
	}
	if status.Present && !status.Installed {
		return status, fmt.Errorf("remove damaged Java before installing: %s", status.Problem)
	}
	client, artifact, err := s.repositoryJava(ctx, major)
	if err != nil {
		return status, err
	}
	_, err = ensureRepoJava(ctx, client, major, s.options.RuntimesDir, artifact, status.Installed, report)

	if err != nil {
		return status, err
	}
	return java.Managed(ctx, major, s.options.RuntimesDir, false)
}

func (s *Service) DeleteJava(ctx context.Context, major int) error {
	ctx, finish, err := s.begin(ctx, "deleting_java", "", true)
	if err != nil {
		return err
	}
	defer finish()
	if err := ctx.Err(); err != nil {
		return err
	}
	return java.Remove(major, s.options.RuntimesDir)
}

func (s *Service) PackDirectory(id string) (string, error) {
	instance, err := s.openInstance(id)
	if err != nil {
		return "", err
	}
	return instance.PackDir(), nil
}
