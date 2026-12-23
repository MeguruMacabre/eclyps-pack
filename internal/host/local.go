package host

import (
	"context"
	"errors"
	"fmt"
	"github.com/MeguruMacabre/eclyps-pack/internal/fsops"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
	"github.com/MeguruMacabre/eclyps-pack/internal/repoapi"
	"golang.org/x/sync/errgroup"
)

func snapshotPath(i pack.Instance) string { return filepath.Join(i.Dir, "published.json") }
func PreviewLocal(ctx context.Context, i pack.Instance) (PublicationPreview, error) {
	m, err := pack.Scan(ctx, i)
	if err != nil {
		return PublicationPreview{}, err
	}
	r, err := pack.LoadRuntime(i)
	if err != nil {
		return PublicationPreview{}, err
	}
	m.Runtime = &r
	old, err := pack.LoadManifest(snapshotPath(i))
	if errors.Is(err, os.ErrNotExist) {
		return comparePublication(nil, m), nil
	}
	if err != nil {
		return PublicationPreview{}, err
	}
	return comparePublication(&old, m), nil
}

func comparePublication(old *pack.Manifest, m pack.Manifest) PublicationPreview {
	p := PublicationPreview{Current: m, Previous: old}
	if old == nil {
		p.Publication = pack.Compare(pack.Manifest{}, m)
		p.ClientUpdate = p.Publication
		p.MetadataChanged = true
		return p
	}
	p.Publication = pack.Compare(*old, m)
	p.ClientUpdate = pack.PlanUpdate(*old, m)
	a, b := old.Metadata, m.Metadata
	a.Version = b.Version
	p.MetadataChanged = !reflect.DeepEqual(a, b) || !reflect.DeepEqual(old.Runtime, m.Runtime)
	return p
}
func (p PublicationPreview) Changed() bool {
	return p.Previous == nil || p.MetadataChanged || len(p.Publication.Added)+len(p.Publication.Modified)+len(p.Publication.Removed) > 0
}
func NextVersion(v string) (string, error) {
	parts := strings.Split(v, ".")
	if len(parts) != 3 {
		return "", fmt.Errorf("version must be X.Y.Z")
	}
	for _, p := range parts {
		n, err := strconv.ParseUint(p, 10, 31)
		if err != nil || strconv.FormatUint(n, 10) != p {
			return "", fmt.Errorf("version must be X.Y.Z")
		}
	}
	n, _ := strconv.ParseUint(parts[2], 10, 31)
	if n == 2147483647 {
		return "", fmt.Errorf("version overflow")
	}
	return parts[0] + "." + parts[1] + "." + strconv.FormatUint(n+1, 10), nil
}
func PublishVersioned(ctx context.Context, i pack.Instance, c *repoapi.Client, report func(PublishProgress)) (PublishResult, error) {
	if err := c.CheckAdmin(ctx); err != nil {
		return PublishResult{}, err
	}
	m, err := pack.ScanRelease(ctx, i)
	if err != nil {
		return PublishResult{}, err
	}
	old, err := c.Latest(ctx, i.Metadata.ID)
	if err == nil {
		if comparePublication(&old, m).Changed() {
			// A concurrent publication is rejected by the immutable release version.
			cached, e := pack.LoadManifest(snapshotPath(i))
			if e == nil && cached.Metadata.Version != old.Metadata.Version {
				return PublishResult{}, fmt.Errorf("repository has a newer publication; synchronize before publishing")
			}
			m.Metadata.Version, err = NextVersion(old.Metadata.Version)
			if err != nil {
				return PublishResult{}, err
			}
		} else {
			m = old
			if err := savePublished(i, m); err != nil {
				return PublishResult{}, err
			}
			return PublishResult{Manifest: m}, nil
		}
	} else {
		var h *repoapi.HTTPError
		if !errors.As(err, &h) || h.StatusCode != http.StatusNotFound {
			return PublishResult{}, err
		}
		if _, err := NextVersion(m.Metadata.Version); err != nil {
			return PublishResult{}, err
		}
	}
	known := map[string]bool{}
	for _, f := range old.AllFiles() {
		known[f.SHA256] = true
	}
	result, err := publishManifest(ctx, i, c, m, known, report)
	// Recover if server storage is missing a previously published object.
	var httpErr *repoapi.HTTPError
	if errors.As(err, &httpErr) && httpErr.StatusCode == http.StatusConflict && strings.Contains(httpErr.Message, "unavailable") {
		result, err = publishManifest(ctx, i, c, m, nil, report)
	}
	if err != nil {
		return result, err
	}
	return result, savePublished(i, result.Manifest)
}
func savePublished(i pack.Instance, m pack.Manifest) error {
	i.Metadata = m.Metadata
	if err := pack.SaveManifest(snapshotPath(i), m); err != nil {
		return err
	}
	return i.SaveMetadata()
}
func Pull(ctx context.Context, i pack.Instance, c *repoapi.Client, report func(string, int64, int64)) (string, error) {
	m, err := c.Latest(ctx, i.Metadata.ID)
	if err != nil {
		return "", err
	}
	if m.Runtime == nil || m.Metadata.Platform != pack.Platform() {
		return "", fmt.Errorf("published runtime is not compatible")
	}
	parent := filepath.Dir(i.Dir)
	stage, err := os.MkdirTemp(parent, ".pull-")
	if err != nil {
		return "", err
	}
	cleanupStage := true
	defer func() {
		if cleanupStage {
			os.RemoveAll(stage)
		}
	}()
	dest, err := pack.Create(stage, m.Metadata)
	if err != nil {
		return "", err
	}
	type job struct {
		dir  string
		file pack.FileEntry
	}
	var jobs []job
	for _, f := range m.Files {
		jobs = append(jobs, job{dest.PackDir(), f})
	}
	for _, f := range m.Runtime.Files {
		jobs = append(jobs, job{dest.GameDir(), f})
	}
	jobs = append(jobs, job{dest.RuntimeDir(), m.Runtime.Java.File})
	for _, f := range m.Metadata.Artwork() {
		jobs = append(jobs, job{filepath.Join(dest.Dir, "artwork"), f})
	}
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(8)
	var mu chan struct{} = make(chan struct{}, 1)
	done := int64(0)
	for _, j := range jobs {
		g.Go(func() error {
			name, err := filepath.Localize(j.file.Path)
			if err != nil {
				return err
			}
			path := filepath.Join(j.dir, name)
			if err := c.DownloadFile(gctx, j.file, path, nil); err != nil {
				return err
			}
			if j.file.Executable {
				if err := os.Chmod(path, 0755); err != nil {
					return err
				}
			}
			mu <- struct{}{}
			done++
			if report != nil {
				report(j.file.Path, done, int64(len(jobs)))
			}
			<-mu
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return "", err
	}
	if err := pack.SaveRuntime(dest, *m.Runtime); err != nil {
		return "", err
	}
	if err := savePublished(dest, m); err != nil {
		return "", err
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	backups := filepath.Join(parent, ".backups")
	if err := os.MkdirAll(backups, 0700); err != nil {
		return "", err
	}
	backup := filepath.Join(backups, i.Metadata.ID+"-"+strconv.FormatInt(time.Now().UnixNano(), 10))
	preserve, err := fsops.Replace(ctx, i.Dir, dest.Dir, backup)
	if preserve {
		cleanupStage = false
	}
	if err != nil {
		return "", err
	}
	return backup, nil
}
func Copy(ctx context.Context, i pack.Instance) (pack.Instance, error) {
	meta := i.Metadata
	meta.Name += " (копия)"
	meta.Version = "1.0.0"
	parent := filepath.Dir(i.Dir)
	for n := 1; ; n++ {
		meta.ID = i.Metadata.ID + "-copy-" + strconv.Itoa(n)
		if _, err := os.Lstat(filepath.Join(parent, meta.ID)); errors.Is(err, os.ErrNotExist) {
			break
		} else if err != nil {
			return pack.Instance{}, err
		}
	}
	stage, err := os.MkdirTemp(parent, ".copy-")
	if err != nil {
		return pack.Instance{}, err
	}
	defer os.RemoveAll(stage)
	dest, err := pack.Create(stage, meta)
	if err != nil {
		return dest, err
	}
	for _, name := range []string{"game", "pack", ".runtime", "artwork"} {
		if err := ctx.Err(); err != nil {
			return pack.Instance{}, err
		}
		source := filepath.Join(i.Dir, name)
		if _, err := os.Stat(source); errors.Is(err, os.ErrNotExist) {
			continue
		} else if err != nil {
			return pack.Instance{}, err
		}
		target := filepath.Join(dest.Dir, name)
		if err := os.CopyFS(target, os.DirFS(source)); err != nil {
			return pack.Instance{}, err
		}
	}
	final := filepath.Join(parent, meta.ID)
	if err := os.Rename(dest.Dir, final); err != nil {
		return pack.Instance{}, err
	}
	dest.Dir = final
	return dest, nil
}
