package mcladapter

import (
	"fmt"
	"path/filepath"

	"github.com/MeguruMacabre/eclyps-pack/internal/minecraft"
	"github.com/syaniclauncher/minecraft-lib-golang/mcl"
)

type CommandBuilder struct{}

func (CommandBuilder) Build(
	req minecraft.LaunchRequest,
) (minecraft.LaunchCommand, error) {
	if req.ProfileID == "" ||
		req.RuntimeDir == "" ||
		req.GameDir == "" ||
		req.JavaExecutable == "" {
		return minecraft.LaunchCommand{},
			fmt.Errorf("incomplete launch request")
	}

	runtimeDir, err := filepath.Abs(req.RuntimeDir)
	if err != nil {
		return minecraft.LaunchCommand{}, err
	}

	gameDir, err := filepath.Abs(req.GameDir)
	if err != nil {
		return minecraft.LaunchCommand{}, err
	}

	javaExecutable, err := filepath.Abs(req.JavaExecutable)
	if err != nil {
		return minecraft.LaunchCommand{}, err
	}

	command, err := mcl.Command(
		req.ProfileID,
		runtimeDir,
		mcl.Options{
			Username:            req.Username,
			UUID:                req.UUID,
			Token:               req.AccessToken,
			Demo:                req.Demo,
			ExecutablePath:      javaExecutable,
			GameDirectory:       gameDir,
			JVMArguments:        req.JVMArgs,
			LauncherName:        "ECLYPS PACK",
			EnableLoggingConfig: true,
		},
	)
	if err != nil {
		return minecraft.LaunchCommand{},
			fmt.Errorf("build launch command: %w", err)
	}

	if len(command) == 0 {
		return minecraft.LaunchCommand{},
			fmt.Errorf("empty launch command")
	}

	return minecraft.LaunchCommand{
		Executable: command[0],
		Args:       command[1:],
		Dir:        gameDir,
	}, nil
}
