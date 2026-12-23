package launcher

import (
	"context"
	"fmt"

	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
)

func (s *Service) Install(
	ctx context.Context,
	id string,
	report func(InstallProgress),
) (pack.Instance, error) {
	ctx, finish, err := s.begin(ctx, "installing", id, true)
	if err != nil {
		return pack.Instance{}, err
	}
	defer finish()

	connection, err := s.connect(ctx)
	if err != nil {
		return pack.Instance{}, err
	}

	return Install(
		ctx,
		connection.Client,
		s.installer,
		s.installRequest(id),
		report,
	)
}

func (s *Service) Update(
	ctx context.Context,
	id string,
	report func(InstallProgress),
) (pack.Instance, error) {
	ctx, finish, err := s.begin(ctx, "updating", id, true)
	if err != nil {
		return pack.Instance{}, err
	}
	defer finish()

	instance, err := s.openInstance(id)
	if err != nil {
		return pack.Instance{}, err
	}

	connection, err := s.connect(ctx)
	if err != nil {
		return pack.Instance{}, err
	}

	plan, err := PlanUpdate(ctx, instance, connection.Client)
	if err != nil {
		return pack.Instance{}, err
	}
	if plan.RuntimeChanged {
		return pack.Instance{}, fmt.Errorf("Игровые файлы изменились. Выберите «Переустановить» в меню сборки; миры сохранятся, старая сборка будет в резервной копии.")
	}
	return Update(
		ctx,
		instance,
		connection.Client,
		report,
	)
}

func (s *Service) Repair(
	ctx context.Context,
	id string,
	report func(InstallProgress),
) (RepairResult, error) {
	ctx, finish, err := s.begin(ctx, "repairing", id, true)
	if err != nil {
		return RepairResult{}, err
	}
	defer finish()

	instance, err := s.openInstance(id)
	if err != nil {
		return RepairResult{}, err
	}

	connection, err := s.connect(ctx)
	if err != nil {
		return RepairResult{}, err
	}

	return Repair(
		ctx,
		instance,
		connection.Client,
		report,
	)
}

func (s *Service) RepairGame(
	ctx context.Context,
	id string,
	report func(InstallProgress),
) error {
	ctx, finish, err := s.begin(ctx, "repairing_game", id, true)
	if err != nil {
		return err
	}
	defer finish()

	instance, err := s.openInstance(id)
	if err != nil {
		return err
	}

	connection, err := s.connect(ctx)
	if err != nil {
		return err
	}
	return RepairGame(
		ctx,
		instance,
		connection.Client,
		s.options.RuntimesDir,
		report,
	)
}

func (s *Service) Reinstall(
	ctx context.Context,
	id string,
	report func(InstallProgress),
) (ReinstallResult, error) {
	ctx, finish, err := s.begin(ctx, "reinstalling", id, true)
	if err != nil {
		return ReinstallResult{}, err
	}
	defer finish()

	connection, err := s.connect(ctx)
	if err != nil {
		return ReinstallResult{}, err
	}

	return Reinstall(
		ctx,
		connection.Client,
		s.installer,
		s.installRequest(id),
		report,
	)
}

func (s *Service) installRequest(id string) InstallRequest {
	return InstallRequest{
		PackID:       id,
		InstancesDir: s.options.InstancesDir,
		RuntimesDir:  s.options.RuntimesDir,
	}
}
