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
	return java.Managed(ctx, major, s.options.RuntimesDir, check)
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
	if status.Installed {
		_, err = java.Update(ctx, major, s.options.RuntimesDir, report)
	} else {
		_, err = java.Install(ctx, major, s.options.RuntimesDir, report)
	}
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
