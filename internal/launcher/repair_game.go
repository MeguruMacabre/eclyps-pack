package launcher

import (
	"context"
	"fmt"
	"github.com/MeguruMacabre/eclyps-pack/internal/download"
	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
	"github.com/MeguruMacabre/eclyps-pack/internal/repoapi"
	"path/filepath"
)

func RepairGame(ctx context.Context, instance pack.Instance, client *repoapi.Client, runtimesDir string, report func(InstallProgress)) error {
	if err := checkInstallDestination(filepath.Join(instance.Dir, updateMarker)); err != nil {
		return fmt.Errorf("unfinished update: %w", err)
	}
	m, err := pack.LoadManifest(filepath.Join(instance.Dir, "manifest.json"))
	if err != nil {
		return err
	}
	if err := m.Validate(); err != nil {
		return err
	}
	if err := requireRuntime(m); err != nil {
		return err
	}
	if _, err := ensureRepoJava(ctx, client, m.Metadata.JavaMajor, runtimesDir, m.Runtime.Java, false, func(p download.Progress) {
		if report != nil {
			report(InstallProgress{Stage: "java", StepCurrent: p.Downloaded, StepTotal: p.Total})
		}
	}); err != nil {
		return err
	}
	if _, err := downloadPackFiles(ctx, client, instance.GameDir(), m.Runtime.Files, report); err != nil {
		return err
	}
	if report != nil {
		report(InstallProgress{Stage: "completed"})
	}
	return nil
}
