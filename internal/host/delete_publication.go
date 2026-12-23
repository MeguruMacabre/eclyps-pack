package host

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"

	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
	"github.com/MeguruMacabre/eclyps-pack/internal/repoapi"
	"golang.org/x/mod/semver"
)

func RemoteVersion(ctx context.Context, i pack.Instance, c *repoapi.Client) (string, error) {
	if err := c.CheckAdmin(ctx); err != nil {
		return "", err
	}
	m, err := c.Latest(ctx, i.Metadata.ID)
	var h *repoapi.HTTPError
	if errors.As(err, &h) && h.StatusCode == http.StatusNotFound {
		return "", nil
	}
	return m.Metadata.Version, err
}

func DeletePublication(ctx context.Context, i pack.Instance, c *repoapi.Client, expected string) error {
	actual, err := RemoteVersion(ctx, i, c)
	if err != nil {
		return err
	}
	if actual != expected {
		return fmt.Errorf("публикация изменилась; повторите подтверждение")
	}
	last := i.Metadata.Version
	if semver.Compare("v"+expected, "v"+last) > 0 {
		last = expected
	}
	cached, err := pack.LoadManifest(snapshotPath(i))
	if err == nil {
		if semver.Compare("v"+cached.Metadata.Version, "v"+last) > 0 {
			last = cached.Metadata.Version
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if actual == "" && errors.Is(err, os.ErrNotExist) {
		return nil
	}
	next, err := NextVersion(last)
	if err != nil {
		return err
	}
	// Reserve the next version before deletion so republishing cannot silently reuse
	// the version of an already-installed copy.
	i.Metadata.Version = next
	if err := i.SaveMetadata(); err != nil {
		return err
	}
	if actual != "" {
		if err := c.DeletePack(ctx, i.Metadata.ID, expected); err != nil {
			return err
		}
	}
	if err := os.Remove(snapshotPath(i)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("публикация удалена, но не удалось очистить локальный манифест: %w", err)
	}
	return nil
}
