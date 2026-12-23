package launcher

import (
	"context"
	"io"

	"github.com/MeguruMacabre/eclyps-pack/internal/download"
	"github.com/MeguruMacabre/eclyps-pack/internal/minecraft"
)

type LaunchSession struct {
	Demo        bool
	UUID        string
	AccessToken string
}

func (s *Service) Launch(
	ctx context.Context,
	id string,
	session LaunchSession,
	stdout io.Writer,
	stderr io.Writer,
	report func(download.Progress),
) (minecraft.ProcessStatus, error) {
	ctx, finish, err := s.begin(ctx, "launching", id, true)
	if err != nil {
		return minecraft.ProcessStatus{}, err
	}
	defer finish()

	instance, err := s.openInstance(id)
	if err != nil {
		return minecraft.ProcessStatus{}, err
	}

	return StartGame(
		ctx,
		instance,
		s.builder,
		&s.processes,
		LaunchRequest{
			Settings:    s.Settings(),
			RuntimesDir: s.options.RuntimesDir,
			Demo:        session.Demo,
			UUID:        session.UUID,
			AccessToken: session.AccessToken,
		},
		stdout,
		stderr,
		report,
	)
}

func (s *Service) StopGame() error {
	return s.processes.Stop()
}

func (s *Service) WaitGame(
	ctx context.Context,
) (minecraft.ProcessStatus, error) {
	return s.processes.Wait(ctx)
}
