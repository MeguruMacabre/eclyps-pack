package launcher

import (
	"context"
	"fmt"
	"io"
	"time"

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

	checkCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	connection, err := s.connect(checkCtx)
	if err != nil {
		return minecraft.ProcessStatus{}, fmt.Errorf("check for mandatory pack updates: %w", err)
	}
	latest, err := connection.Client.Latest(checkCtx, id)
	if err != nil {
		return minecraft.ProcessStatus{}, err
	}
	if latest.Metadata.Version != instance.Metadata.Version {
		return minecraft.ProcessStatus{}, fmt.Errorf("pack update required: %s", latest.Metadata.Version)
	}

	if err := requireRuntime(latest); err != nil {
		return minecraft.ProcessStatus{}, err
	}
	if _, err := ensureRepoJava(ctx, connection.Client, instance.Metadata.JavaMajor, s.options.RuntimesDir, latest.Runtime.Java, false, report); err != nil {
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
