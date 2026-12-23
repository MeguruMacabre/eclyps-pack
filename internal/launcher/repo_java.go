package launcher

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/MeguruMacabre/eclyps-pack/internal/download"
	"github.com/MeguruMacabre/eclyps-pack/internal/java"
	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
	"github.com/MeguruMacabre/eclyps-pack/internal/repoapi"
)

func requireRuntime(m pack.Manifest) error {
	if m.Runtime == nil {
		return fmt.Errorf("Host must publish a prepared game runtime")
	}
	if m.Metadata.Platform != pack.Platform() {
		return fmt.Errorf("incompatible platform: %s (required %s)", m.Metadata.Platform, pack.Platform())
	}
	return nil
}

func ensureRepoJava(ctx context.Context, client *repoapi.Client, major int, dir string, artifact pack.JavaArtifact, replace bool, report func(download.Progress)) (java.Installation, error) {
	if current, err := java.Existing(ctx, major, dir); err == nil {
		if !replace {
			return current, nil
		}
		if cmp, err := java.CompareVersions(current.Info.RuntimeVersion, artifact.Version); err == nil && cmp >= 0 {
			return current, nil
		}
	}
	path := filepath.Join(dir, ".archives", artifact.File.SHA256, artifact.File.Path)
	if err := client.DownloadFile(ctx, artifact.File, path, report); err != nil {
		return java.Installation{}, fmt.Errorf("download Java %d: %w", major, err)
	}
	installed, err := java.InstallArchive(ctx, major, dir, path, replace)
	if err != nil {
		return java.Installation{}, fmt.Errorf("install Java %d: %w", major, err)
	}
	return installed, nil
}

func (s *Service) repositoryJava(ctx context.Context, major int) (*repoapi.Client, pack.JavaArtifact, error) {
	connection, err := s.connect(ctx)
	if err != nil {
		return nil, pack.JavaArtifact{}, err
	}
	entries, err := connection.Client.Catalog(ctx)
	if err != nil {
		return nil, pack.JavaArtifact{}, err
	}
	var best *pack.JavaArtifact
	for _, entry := range entries {
		if !entry.Prepared || entry.Java == nil || entry.Metadata.Platform != pack.Platform() || entry.Metadata.JavaMajor != major {
			continue
		}
		if best == nil {
			best = entry.Java
			continue
		}
		if cmp, err := java.CompareVersions(entry.Java.Version, best.Version); err == nil && cmp > 0 {
			best = entry.Java
		}
	}
	if best == nil {
		return nil, pack.JavaArtifact{}, fmt.Errorf("Java %d is not available in Repository for %s", major, pack.Platform())
	}
	return connection.Client, *best, nil
}
