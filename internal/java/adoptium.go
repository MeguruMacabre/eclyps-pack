package java

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"net/http"
	"net/url"
)

type Release struct {
	Version  string
	Name     string
	URL      string
	Checksum string
	Size     int64
}

type adoptiumAsset struct {
	Binary struct {
		Package struct {
			Name     string `json:"name"`
			Link     string `json:"link"`
			Checksum string `json:"checksum"`
			Size     int64  `json:"size"`
		} `json:"package"`
	} `json:"binary"`

	Version struct {
		OpenJDKVersion string `json:"openjdk_version"`
	} `json:"version"`
}

func LatestRelease(ctx context.Context, major int) (Release, error) {
	os, arch, err := platform()
	if err != nil {
		return Release{}, err
	}

	endpoint := fmt.Sprintf(
		"https://api.adoptium.net/v3/assets/latest/%d/hotspot",
		major,
	)

	query := url.Values{}
	query.Set("os", os)
	query.Set("architecture", arch)
	query.Set("image_type", "jre")
	query.Set("vendor", "eclipse")

	endpoint += "?" + query.Encode()

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		endpoint,
		nil,
	)
	if err != nil {
		return Release{}, err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return Release{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Release{}, fmt.Errorf(
			"unexpected status code: %d",
			resp.StatusCode,
		)
	}

	var assets []adoptiumAsset

	if err := json.UnmarshalRead(resp.Body, &assets); err != nil {
		return Release{}, err
	}

	for _, asset := range assets {
		pkg := asset.Binary.Package

		if pkg.Name == "" || pkg.Link == "" ||
			pkg.Checksum == "" || pkg.Size <= 0 ||
			asset.Version.OpenJDKVersion == "" {
			continue
		}

		return Release{
			Version:  asset.Version.OpenJDKVersion,
			Name:     pkg.Name,
			URL:      pkg.Link,
			Checksum: pkg.Checksum,
			Size:     pkg.Size,
		}, nil
	}

	return Release{}, fmt.Errorf("no valid adoptium release found")
}
