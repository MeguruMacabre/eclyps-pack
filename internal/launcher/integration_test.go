//go:build !windows

package launcher_test

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/MeguruMacabre/eclyps-pack/internal/host"
	"github.com/MeguruMacabre/eclyps-pack/internal/launcher"
	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
	"github.com/MeguruMacabre/eclyps-pack/internal/repoapi"
	"github.com/MeguruMacabre/eclyps-pack/internal/repository"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func write(t *testing.T, root, name string, b []byte) pack.FileEntry {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(name))
	must(t, os.MkdirAll(filepath.Dir(p), 0755))
	must(t, os.WriteFile(p, b, 0644))
	return pack.FileEntry{Path: name, Size: int64(len(b)), SHA256: fmt.Sprintf("%x", sha256.Sum256(b))}
}
func check(t *testing.T, dir, path, want string) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(path)))
	must(t, err)
	if string(b) != want {
		t.Fatalf("%s: %q != %q", path, b, want)
	}
}
func absent(t *testing.T, p string) {
	t.Helper()
	if _, err := os.Stat(p); !os.IsNotExist(err) {
		t.Fatalf("expected missing: %s: %v", p, err)
	}
}
func fakeJava(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	h := &zip.FileHeader{Name: "jdk/bin/java", Method: zip.Deflate}
	h.SetMode(0755)
	w, err := z.CreateHeader(h)
	must(t, err)
	_, err = w.Write([]byte("#!/bin/sh\nprintf 'java.version = 21.0.1\\njava.vendor = Test\\nos.arch = amd64\\njava.home = test\\njava.runtime.version = 21.0.1+1\\n'\n"))
	must(t, err)
	must(t, z.Close())
	return b.Bytes()
}

func TestRepositoryLifecycle(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	fs, err := repository.NewFileStore(filepath.Join(root, "repo"))
	must(t, err)
	ps, err := repository.NewPackStore(filepath.Join(root, "repo"), fs)
	must(t, err)
	srv := httptest.NewServer(repository.NewRouter("test-secret", fs, ps))
	defer srv.Close()
	client, err := repoapi.NewClient(srv.URL, "test-secret")
	must(t, err)
	public, err := repoapi.NewClient(srv.URL, "")
	must(t, err)
	metadata := pack.Metadata{ID: "ve-test", Name: "Fixture", Version: "1.0.0", Platform: pack.Platform(), MinecraftVersion: "1.21.1", JavaMajor: 21, Loader: "vanilla", ProfileID: "fixture", UpdateDirs: []string{}}
	source, err := pack.Create(filepath.Join(root, "host"), metadata)
	must(t, err)
	profile := "versions/fixture/fixture.json"
	write(t, source.GameDir(), profile, []byte("profile-v1"))
	write(t, source.GameDir(), "libraries/old.jar", []byte("old library"))
	write(t, source.PackDir(), "mods/keep.txt", []byte("keep me"))
	write(t, source.PackDir(), "config/user.txt", []byte("host config"))
	write(t, source.PackDir(), "mods/remove.txt", []byte("remove"))
	artifact := write(t, source.RuntimeDir(), "test-java.zip", fakeJava(t))
	files, err := pack.ScanGame(ctx, source)
	must(t, err)
	must(t, pack.SaveRuntime(source, pack.RuntimeManifest{Files: files, Java: pack.JavaArtifact{Version: "21.0.1+1", File: artifact}}))
	result, err := host.PublishVersioned(ctx, source, client, nil)
	must(t, err)
	if result.Manifest.Metadata.Version != "1.0.0" {
		t.Fatal(result.Manifest.Metadata.Version)
	}
	// Clean host import: cancellation leaves only staging, second import resumes.
	importedRoot := filepath.Join(root, "import")
	must(t, os.MkdirAll(importedRoot, 0755))
	cancelCtx, cancel := context.WithCancel(ctx)
	_, err = host.Import(cancelCtx, importedRoot, metadata.ID, client, func(_ string, done, total int64) {
		if done == 1 {
			cancel()
		}
	})
	cancel()
	if err == nil {
		t.Fatal("cancelled import succeeded")
	}
	absent(t, filepath.Join(importedRoot, metadata.ID))
	imported, err := host.Import(ctx, importedRoot, metadata.ID, client, nil)
	must(t, err)
	check(t, imported.GameDir(), profile, "profile-v1")
	check(t, imported.PackDir(), "mods/keep.txt", "keep me")
	if _, err := host.Import(ctx, importedRoot, metadata.ID, client, nil); err == nil {
		t.Fatal("import overwrote an existing instance")
	}
	prev, err := host.PreviewLocal(ctx, imported)
	must(t, err)
	if prev.Changed() {
		t.Fatal("import snapshot mismatched")
	}
	// Install from the repository, using a synthetic Java archive (no Minecraft distribution).
	instances := filepath.Join(root, "players")
	must(t, os.MkdirAll(instances, 0755))
	installed, err := launcher.Install(ctx, public, nil, launcher.InstallRequest{PackID: metadata.ID, InstancesDir: instances, RuntimesDir: filepath.Join(root, "jre")}, nil)
	must(t, err)
	must(t, os.Remove(filepath.Join(installed.PackDir(), "mods/keep.txt")))
	write(t, installed.PackDir(), "config/user.txt", []byte("player config"))
	write(t, installed.PackDir(), "mods/user.txt", []byte("own mod"))
	write(t, installed.PackDir(), "saves/world/level.dat", []byte("world"))
	// Re-enable the mods folder and change the game runtime in the same published version.
	imported.Metadata.UpdateDirs = []string{"mods"}
	must(t, imported.SaveMetadata())
	write(t, imported.PackDir(), "mods/new.txt", []byte("new mod"))
	write(t, imported.PackDir(), "config/user.txt", []byte("new host config"))
	must(t, os.Remove(filepath.Join(imported.PackDir(), "mods/remove.txt")))
	write(t, imported.GameDir(), profile, []byte("profile-v2"))
	write(t, imported.GameDir(), "libraries/new.jar", []byte("new library"))
	must(t, os.Remove(filepath.Join(imported.GameDir(), "libraries/old.jar")))
	result, err = host.PublishVersioned(ctx, imported, client, nil)
	must(t, err)
	if result.Manifest.Metadata.Version != "1.0.1" {
		t.Fatal(result.Manifest.Metadata.Version)
	}
	imported, err = pack.Open(imported.Dir)
	must(t, err)
	preview, err := host.PreviewLocal(ctx, imported)
	must(t, err)
	if preview.Changed() {
		t.Fatal("stale runtime snapshot")
	}
	// Cancel before applying, then resume and complete the transaction.
	updateCtx, stop := context.WithCancel(ctx)
	_, err = launcher.Update(updateCtx, installed, public, func(p launcher.InstallProgress) {
		if p.Stage == "game" {
			stop()
		}
	})
	stop()
	if err == nil {
		t.Fatal("cancelled update succeeded")
	}
	check(t, installed.GameDir(), profile, "profile-v1")
	installed, err = launcher.Update(ctx, installed, public, nil)
	must(t, err)
	check(t, installed.GameDir(), profile, "profile-v2")
	check(t, installed.GameDir(), "libraries/new.jar", "new library")
	absent(t, filepath.Join(installed.GameDir(), "libraries/old.jar"))
	check(t, installed.PackDir(), "mods/keep.txt", "keep me")
	check(t, installed.PackDir(), "mods/new.txt", "new mod")
	check(t, installed.PackDir(), "mods/user.txt", "own mod")
	check(t, installed.PackDir(), "config/user.txt", "player config")
	check(t, installed.PackDir(), "saves/world/level.dat", "world")
	absent(t, filepath.Join(installed.PackDir(), "mods/remove.txt"))
	// Repairs restore only managed files and preserve personal configuration.
	write(t, installed.PackDir(), "mods/keep.txt", []byte("corrupted"))
	must(t, os.Remove(filepath.Join(installed.PackDir(), "mods/new.txt")))
	restored, err := launcher.Repair(ctx, installed, public, nil)
	must(t, err)
	if restored.Restored != 2 {
		t.Fatalf("repair result: %+v", restored)
	}
	check(t, installed.PackDir(), "mods/keep.txt", "keep me")
	check(t, installed.PackDir(), "mods/new.txt", "new mod")
	check(t, installed.PackDir(), "config/user.txt", "player config")
	must(t, os.Remove(filepath.Join(installed.GameDir(), "libraries/new.jar")))
	must(t, launcher.RepairGame(ctx, installed, public, filepath.Join(root, "jre"), nil))
	check(t, installed.GameDir(), "libraries/new.jar", "new library")
	reinstalled, err := launcher.Reinstall(ctx, public, nil, launcher.InstallRequest{PackID: metadata.ID, InstancesDir: instances, RuntimesDir: filepath.Join(root, "jre")}, nil)
	must(t, err)
	installed = reinstalled.Instance
	check(t, installed.PackDir(), "saves/world/level.dat", "world")
	check(t, installed.PackDir(), "config/user.txt", "new host config")
	check(t, filepath.Join(reinstalled.BackupDir, "pack"), "mods/user.txt", "own mod")
	absent(t, filepath.Join(installed.PackDir(), "mods/user.txt"))
	// Host test copy is independent of the original editable pack.
	test, err := host.SyncTest(ctx, imported, filepath.Join(root, "testing"), nil)
	must(t, err)
	write(t, test.PackDir(), "saves/world/level.dat", []byte("test world"))
	test, err = host.SyncTest(ctx, imported, filepath.Join(root, "testing"), nil)
	must(t, err)
	check(t, test.PackDir(), "saves/world/level.dat", "test world")
	absent(t, filepath.Join(imported.PackDir(), "saves/world/level.dat"))
	copyPack, err := host.Copy(ctx, imported)
	must(t, err)
	check(t, copyPack.PackDir(), "mods/keep.txt", "keep me")
	if copyPack.Metadata.ID == imported.Metadata.ID {
		t.Fatal("copy reused ID")
	}
	items, err := launcher.Catalog(ctx, public, instances)
	must(t, err)
	if len(items) != 1 || items[0].Status != launcher.StatusInstalled {
		t.Fatalf("catalog: %+v", items)
	}
	// A stale delete is rejected; deleting without a local Host is supported directly by the admin API.
	if err := client.DeletePack(ctx, metadata.ID, "1.0.0"); err == nil {
		t.Fatal("stale delete succeeded")
	}
	if err := public.DeletePack(ctx, metadata.ID, "1.0.1"); err == nil {
		t.Fatal("public delete succeeded")
	}
	must(t, client.DeletePack(ctx, metadata.ID, "1.0.1"))
	items, err = launcher.Catalog(ctx, public, instances)
	must(t, err)
	if len(items) != 1 || items[0].Status != launcher.StatusUnpublished {
		t.Fatalf("deleted local missing: %+v", items)
	}
	check(t, installed.PackDir(), "saves/world/level.dat", "world")
	// Reusing the retired version is forbidden and the Host increments it automatically.
	if err := client.Publish(ctx, result.Manifest); err == nil {
		t.Fatal("retired version reused")
	}
	result, err = host.PublishVersioned(ctx, imported, client, nil)
	must(t, err)
	if result.Manifest.Metadata.Version != "1.0.2" {
		t.Fatal(result.Manifest.Metadata.Version)
	}
	// GC keeps every currently retained manifest plus recent uploads, but removes an old orphan.
	orphan := []byte("unreferenced fixture")
	hash := fmt.Sprintf("%x", sha256.Sum256(orphan))
	_, err = fs.Put(hash, bytes.NewReader(orphan))
	must(t, err)
	old := time.Now().Add(-8 * 24 * time.Hour)
	path := filepath.Join(root, "repo", "files", hash)
	must(t, os.Chtimes(path, old, old))
	stats, err := ps.Maintain(time.Now(), false)
	must(t, err)
	if stats.ReclaimableObjects != 1 {
		t.Fatalf("unexpected dry-run: %+v", stats)
	}
	stats, err = ps.Maintain(time.Now(), true)
	must(t, err)
	if stats.RemovedObjects != 1 {
		t.Fatalf("unexpected GC: %+v", stats)
	}
	absent(t, path)
	if _, err := public.Latest(ctx, metadata.ID); err != nil {
		t.Fatal(err)
	}
	// Service lock prevents maintenance concurrently with an active owner.
	unlock, err := repository.AcquireDataLock(filepath.Join(root, "repo"))
	must(t, err)
	defer unlock()
	if second, err := repository.AcquireDataLock(filepath.Join(root, "repo")); err == nil {
		second()
		t.Fatal("lock not exclusive")
	}
	// Remote API errors stay distinct from transport outages.
	_, err = public.Latest(ctx, "missing")
	var httpErr *repoapi.HTTPError
	if !errors.As(err, &httpErr) || httpErr.StatusCode != http.StatusNotFound {
		t.Fatal(err)
	}
}
