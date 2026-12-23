package mcladapter

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/MeguruMacabre/eclyps-pack/internal/minecraft"
	"github.com/syaniclauncher/minecraft-lib-golang/mcl"
)

type Installer struct{}

func (Installer) Install(
	ctx context.Context,
	req minecraft.InstallRequest,
	report func(minecraft.Progress),
) (minecraft.InstallResult, error) {
	runtimeDir, err := filepath.Abs(req.RuntimeDir)
	if err != nil {
		return minecraft.InstallResult{}, err
	}

	progress := newProgress(report)
	if req.JavaExecutable != "" {
		ctx = mcl.WithExternalJava(ctx)
	}

	var profileID string

	switch req.Loader {
	case "vanilla":
		err = mcl.Install(
			ctx,
			req.MinecraftVersion,
			runtimeDir,
			progress,
		)

		profileID = req.MinecraftVersion

	case "neoforge":
		if req.LoaderVersion == "" {
			return minecraft.InstallResult{},
				fmt.Errorf("neoforge version is required")
		}

		if req.JavaExecutable == "" {
			return minecraft.InstallResult{},
				fmt.Errorf("java executable is required")
		}

		javaExecutable, err := filepath.Abs(req.JavaExecutable)
		if err != nil {
			return minecraft.InstallResult{}, err
		}

		profileID, err = mcl.NeoForge.Install(
			ctx,
			req.MinecraftVersion,
			runtimeDir,
			mcl.InstallOptions{
				LoaderVersion: req.LoaderVersion,
				Java:          javaExecutable,
				Progress:      progress,
			},
		)
		if err != nil {
			return minecraft.InstallResult{},
				fmt.Errorf("install neoforge: %w", err)
		}

	default:
		return minecraft.InstallResult{},
			fmt.Errorf("unsupported loader: %s", req.Loader)
	}

	if err != nil {
		return minecraft.InstallResult{},
			fmt.Errorf("install minecraft: %w", err)
	}

	return minecraft.InstallResult{
		ProfileID: profileID,
	}, nil
}
