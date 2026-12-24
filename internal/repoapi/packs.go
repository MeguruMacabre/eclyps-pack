package repoapi

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"fmt"
	"net/http"
	"net/url"

	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
)

func (c *Client) Catalog(ctx context.Context) ([]pack.CatalogEntry, error) {
	var catalog []pack.CatalogEntry

	err := c.getJSON(
		ctx,
		"/api/v1/packs",
		false,
		&catalog,
	)

	return catalog, err
}

func (c *Client) Latest(
	ctx context.Context,
	id string,
) (pack.Manifest, error) {
	if !pack.ValidID(id) {
		return pack.Manifest{}, fmt.Errorf("invalid pack id")
	}

	var manifest pack.Manifest

	err := c.getJSON(
		ctx,
		"/api/v1/packs/"+id+"/manifest",
		false,
		&manifest,
	)
	if err != nil {
		return pack.Manifest{}, err
	}

	if err := manifest.Validate(); err != nil {
		return pack.Manifest{}, err
	}

	if manifest.Metadata.ID != id {
		return pack.Manifest{}, fmt.Errorf("pack id mismatch")
	}

	return manifest, nil
}

func (c *Client) Release(
	ctx context.Context,
	id string,
	version string,
) (pack.Manifest, error) {
	if !pack.ValidID(id) || !pack.ValidVersion(version) {
		return pack.Manifest{}, fmt.Errorf("invalid release")
	}

	var manifest pack.Manifest

	endpoint := "/api/v1/packs/" + id +
		"/releases/" + url.PathEscape(version) +
		"/manifest"

	if err := c.getJSON(ctx, endpoint, false, &manifest); err != nil {
		return pack.Manifest{}, err
	}

	if err := manifest.Validate(); err != nil {
		return pack.Manifest{}, err
	}

	if manifest.Metadata.ID != id ||
		manifest.Metadata.Version != version {
		return pack.Manifest{}, fmt.Errorf("release mismatch")
	}

	return manifest, nil
}

func (c *Client) Publish(
	ctx context.Context,
	manifest pack.Manifest,
) error {
	if err := manifest.Validate(); err != nil {
		return fmt.Errorf("invalid manifest: %w", err)
	}

	body, err := json.Marshal(manifest)
	if err != nil {
		return fmt.Errorf("encode manifest: %w", err)
	}

	req, err := c.newRequest(
		ctx,
		http.MethodPut,
		"/api/v1/admin/packs/"+manifest.Metadata.ID+"/manifest",
		bytes.NewReader(body),
		true,
	)
	if err != nil {
		return err
	}

	req.Header.Set(
		"Content-Type",
		"application/json",
	)

	resp, err := c.do(req)
	if err != nil {
		return fmt.Errorf("publish manifest: %w", err)
	}
	defer resp.Body.Close()

	return nil
}

func (c *Client) DeletePack(ctx context.Context, id, version string) error {
	if !pack.ValidID(id) || !pack.ValidVersion(version) {
		return fmt.Errorf("invalid release")
	}
	req, err := c.newRequest(ctx, http.MethodDelete, "/api/v1/admin/packs/"+id+"?version="+url.QueryEscape(version), nil, true)
	if err != nil {
		return err
	}
	resp, err := c.do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("unexpected delete response: %d", resp.StatusCode)
	}
	return nil
}

func (c *Client) VersionFloor(ctx context.Context, id string) (string, error) {
	if !pack.ValidID(id) {
		return "", fmt.Errorf("invalid pack ID")
	}
	var data struct {
		Version string `json:"version"`
	}
	err := c.getJSON(ctx, "/api/v1/admin/packs/"+id+"/version-floor", true, &data)
	return data.Version, err
}
