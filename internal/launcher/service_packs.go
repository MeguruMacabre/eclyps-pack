package launcher

import (
	"context"
	"os"
	"path/filepath"

	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
)

type CatalogResult struct {
	Items   []CatalogItem
	URL     string
	Local   bool
	Online  bool
	Problem string
}

func (s *Service) Catalog(
	ctx context.Context,
) (CatalogResult, error) {
	ctx, finish, err := s.begin(
		ctx,
		"catalog",
		"",
		false,
	)
	if err != nil {
		return CatalogResult{}, err
	}
	defer finish()

	connection, err := s.connect(ctx)
	if err != nil {
		return s.localCatalog(err)
	}

	items, err := Catalog(
		ctx,
		connection.Client,
		s.options.InstancesDir,
	)
	if err != nil {
		return s.localCatalog(err)
	}

	return CatalogResult{
		Items:  items,
		URL:    connection.URL,
		Local:  connection.Local,
		Online: true,
	}, nil
}

func (s *Service) Verify(
	ctx context.Context,
	id string,
	report func(VerifyProgress),
) (VerifyResult, error) {
	ctx, finish, err := s.begin(
		ctx,
		"verifying",
		id,
		true,
	)
	if err != nil {
		return VerifyResult{}, err
	}
	defer finish()

	instance, err := s.openInstance(id)
	if err != nil {
		return VerifyResult{}, err
	}

	return Verify(ctx, instance, report)
}

func (s *Service) Delete(
	ctx context.Context,
	id string,
) error {
	ctx, finish, err := s.begin(
		ctx,
		"deleting",
		id,
		true,
	)
	if err != nil {
		return err
	}
	defer finish()

	if err := ctx.Err(); err != nil {
		return err
	}

	return Delete(s.options.InstancesDir, id)
}

func (s *Service) localCatalog(cause error) (CatalogResult, error) {
	entries, err := os.ReadDir(s.options.InstancesDir)
	if err != nil {
		return CatalogResult{}, err
	}
	result := CatalogResult{Items: []CatalogItem{}, Problem: cause.Error()}
	for _, entry := range entries {
		if !entry.IsDir() || !pack.ValidID(entry.Name()) {
			continue
		}
		dir := filepath.Join(s.options.InstancesDir, entry.Name())
		manifest, err := pack.LoadManifest(filepath.Join(dir, "manifest.json"))
		if err != nil || manifest.Validate() != nil || manifest.Runtime == nil {
			continue
		}
		status, version, problem := inspectLocal(dir, manifest.Metadata)
		item := CatalogItem{Remote: pack.CatalogEntry{Metadata: manifest.Metadata, FileCount: len(manifest.Files), Prepared: manifest.Runtime != nil}, InstalledVersion: version, Status: status, Compatible: manifest.Runtime != nil && manifest.Metadata.Platform == pack.Platform(), InstalledAt: installedAt(dir)}
		for _, f := range manifest.Files {
			item.Remote.PackSize += f.Size
		}
		if problem != nil {
			item.Problem = problem.Error()
		}
		result.Items = append(result.Items, item)
	}
	sortCatalog(result.Items)
	return result, nil
}
