package host

import (
	"context"
	"fmt"

	"github.com/MeguruMacabre/eclyps-pack/internal/minecraft"
	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
)

func Prepare(
	ctx context.Context,
	instance *pack.Instance,
	installer minecraft.Installer,
	javaExecutable string,
	report func(minecraft.Progress),
) error {
	metadata := instance.Metadata

	req := minecraft.InstallRequest{
		MinecraftVersion: metadata.MinecraftVersion,
		Loader:           metadata.Loader,
		LoaderVersion:    metadata.LoaderVersion,
		RuntimeDir:       instance.GameDir(),
		JavaExecutable:   javaExecutable,
	}

	result, err := installer.Install(ctx, req, report)
	if err != nil {
		return fmt.Errorf("prepare game: %w", err)
	}

	updated := *instance
	updated.Metadata.ProfileID = result.ProfileID

	if err := updated.SaveMetadata(); err != nil {
		return err
	}

	*instance = updated

	return nil
}
