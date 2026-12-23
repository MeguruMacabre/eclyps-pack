package minecraft

import (
	"context"
	"fmt"
	"io"
	"os/exec"
)

func Run(
	ctx context.Context,
	command LaunchCommand,
	stdout io.Writer,
	stderr io.Writer,
) error {
	cmd := exec.CommandContext(
		ctx,
		command.Executable,
		command.Args...,
	)

	cmd.Dir = command.Dir
	cmd.Stdout = stdout
	cmd.Stderr = stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("run minecraft: %w", err)
	}

	return nil
}
