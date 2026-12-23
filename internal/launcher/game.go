package launcher

import (
	"context"
	"fmt"

	"github.com/MeguruMacabre/eclyps-pack/internal/minecraft"
	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
)

func PrepareGame(
	ctx context.Context,
	instance pack.Instance,
	installer minecraft.Installer,
	javaExecutable string,
	report func(minecraft.Progress),
) error {
	metadata := instance.Metadata

	result, err := installer.Install(
		ctx,
		minecraft.InstallRequest{
			MinecraftVersion: metadata.MinecraftVersion,
			Loader:           metadata.Loader,
			LoaderVersion:    metadata.LoaderVersion,
			RuntimeDir:       instance.GameDir(),
			JavaExecutable:   javaExecutable,
		},
		report,
	)
	if err != nil {
		return fmt.Errorf("prepare game: %w", err)
	}

	if result.ProfileID != metadata.ProfileID {
		return fmt.Errorf(
			"unexpected profile: got %s, expected %s",
			result.ProfileID,
			metadata.ProfileID,
		)
	}

	return nil
}
