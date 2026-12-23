package launcher

import (
	"context"
	"fmt"
	"io"
	"path/filepath"

	"github.com/MeguruMacabre/eclyps-pack/internal/download"
	"github.com/MeguruMacabre/eclyps-pack/internal/java"
	"github.com/MeguruMacabre/eclyps-pack/internal/minecraft"
	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
	"github.com/MeguruMacabre/eclyps-pack/internal/settings"
)

type LaunchRequest struct {
	Settings    settings.Settings
	RuntimesDir string
	Demo        bool
	UUID        string
	AccessToken string
}

func StartGame(
	ctx context.Context,
	instance pack.Instance,
	builder minecraft.CommandBuilder,
	manager *minecraft.ProcessManager,
	request LaunchRequest,
	stdout io.Writer,
	stderr io.Writer,
	report func(download.Progress),
) (minecraft.ProcessStatus, error) {
	if manager.Status().Running {
		return minecraft.ProcessStatus{}, fmt.Errorf(
			"game is already running",
		)
	}

	if err := request.Settings.Validate(); err != nil {
		return minecraft.ProcessStatus{}, err
	}

	if request.Settings.Username == "" {
		return minecraft.ProcessStatus{}, fmt.Errorf(
			"username is not configured",
		)
	}

	if err := checkInstallDestination(
		filepath.Join(instance.Dir, updateMarker),
	); err != nil {
		return minecraft.ProcessStatus{}, fmt.Errorf(
			"unfinished update: %w",
			err,
		)
	}

	manifest, err := pack.LoadManifest(
		filepath.Join(instance.Dir, "manifest.json"),
	)
	if err != nil {
		return minecraft.ProcessStatus{}, err
	}

	if err := manifest.Validate(); err != nil {
		return minecraft.ProcessStatus{}, err
	}

	if manifest.Metadata.ID != instance.Metadata.ID ||
		manifest.Metadata.Version != instance.Metadata.Version {
		return minecraft.ProcessStatus{}, fmt.Errorf(
			"instance metadata mismatch",
		)
	}

	total, err := settings.TotalMemory()
	if err != nil {
		return minecraft.ProcessStatus{}, err
	}

	maxRAM := int(total/settings.GiB) - 2

	if request.Settings.RAMGiB > maxRAM {
		return minecraft.ProcessStatus{}, fmt.Errorf(
			"RAM allocation exceeds available limit: %d GiB",
			maxRAM,
		)
	}

	installation, err := java.Install(
		ctx,
		instance.Metadata.JavaMajor,
		request.RuntimesDir,
		report,
	)
	if err != nil {
		return minecraft.ProcessStatus{}, fmt.Errorf(
			"prepare java: %w",
			err,
		)
	}

	args := make(
		[]string,
		0,
		len(request.Settings.JVMArgs)+2,
	)

	args = append(
		args,
		"-Xms1G",
		fmt.Sprintf("-Xmx%dG", request.Settings.RAMGiB),
	)

	gcArgs, err := request.Settings.GC.JVMArgs()
	if err != nil {
		return minecraft.ProcessStatus{}, err
	}
	args = append(args, gcArgs...)
	args = append(args, request.Settings.JVMArgs...)

	command, err := builder.Build(minecraft.LaunchRequest{
		ProfileID:      instance.Metadata.ProfileID,
		RuntimeDir:     instance.GameDir(),
		GameDir:        instance.PackDir(),
		JavaExecutable: installation.Executable,
		Username:       request.Settings.Username,
		UUID:           request.UUID,
		AccessToken:    request.AccessToken,
		Demo:           request.Demo,
		JVMArgs:        args,
	})
	if err != nil {
		return minecraft.ProcessStatus{}, fmt.Errorf(
			"build launch command: %w",
			err,
		)
	}

	if err := ctx.Err(); err != nil {
		return minecraft.ProcessStatus{}, err
	}

	return manager.Start(
		instance.Metadata.ID,
		command,
		stdout,
		stderr,
	)
}
