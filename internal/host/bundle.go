package host

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/MeguruMacabre/eclyps-pack/internal/download"
	"github.com/MeguruMacabre/eclyps-pack/internal/java"
	"github.com/MeguruMacabre/eclyps-pack/internal/minecraft"
	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
)

func PrepareBundle(ctx context.Context, i *pack.Instance, installer minecraft.Installer, runtimes string, report func(string, int64, int64)) error {
	if i.Metadata.Platform != "" && i.Metadata.Platform != pack.Platform() {
		return fmt.Errorf("cannot prepare game for another platform")
	}
	i.Metadata.Platform = pack.Platform()
	if err := os.MkdirAll(i.RuntimeDir(), 0755); err != nil {
		return err
	}
	release, err := java.LatestRelease(ctx, i.Metadata.JavaMajor)
	if err != nil {
		return err
	}
	filename := filepath.Base(release.Name)
	archivePath := filepath.Join(i.RuntimeDir(), filename)
	err = download.Download(ctx, download.Request{URL: release.URL, Path: archivePath, SHA256: release.Checksum, Size: release.Size}, func(p download.Progress) {
		if report != nil {
			report("Java", p.Downloaded, p.Total)
		}
	})
	if err != nil {
		return err
	}
	installed, err := java.InstallArchive(ctx, i.Metadata.JavaMajor, runtimes, archivePath, false)
	if err != nil {
		return err
	}
	if err := Prepare(ctx, i, installer, installed.Executable, func(p minecraft.Progress) {
		if report != nil {
			report(p.Stage, int64(p.Current), int64(p.Total))
		}
	}); err != nil {
		return err
	}
	files, err := pack.ScanGame(ctx, *i)
	if err != nil {
		return err
	}
	return pack.SaveRuntime(*i, pack.RuntimeManifest{Files: files, Java: pack.JavaArtifact{Version: release.Version, File: pack.FileEntry{Path: filename, Size: release.Size, SHA256: release.Checksum}}})
}
