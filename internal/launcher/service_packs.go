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
	items, err := localCatalogItems(s.options.InstancesDir)
	if err != nil {
		return CatalogResult{}, err
	}
	return CatalogResult{Items: items, Problem: cause.Error()}, nil
}

func localCatalogItems(instancesDir string) ([]CatalogItem, error) {
	entries, err := os.ReadDir(instancesDir)
	if err != nil {
		return nil, err
	}
	items := []CatalogItem{}
	for _, entry := range entries {
		if !entry.IsDir() || !pack.ValidID(entry.Name()) {
			continue
		}
		dir := filepath.Join(instancesDir, entry.Name())
		manifest, err := pack.LoadManifest(filepath.Join(dir, "manifest.json"))
		if err != nil || manifest.Validate() != nil || manifest.Metadata.ID != entry.Name() {
			// Keep a damaged installation visible if its instance metadata is still readable.
			i, e := pack.Open(dir)
			if e != nil || i.Metadata.ID != entry.Name() || (pack.Manifest{Metadata: i.Metadata}).Validate() != nil {
				continue
			}
			items = append(items, CatalogItem{Remote: pack.CatalogEntry{Metadata: i.Metadata}, InstalledVersion: i.Metadata.Version, Status: StatusRepairRequired, Problem: "Локальный манифест повреждён", Compatible: i.Metadata.Platform == pack.Platform(), InstalledAt: installedAt(dir)})
			continue
		}
		status, version, problem := inspectLocal(dir, manifest.Metadata)
		item := CatalogItem{Remote: pack.CatalogEntry{Metadata: manifest.Metadata, FileCount: len(manifest.AllFiles()), Prepared: manifest.Runtime != nil}, InstalledVersion: version, Status: status, Compatible: manifest.Runtime != nil && manifest.Metadata.Platform == pack.Platform(), InstalledAt: installedAt(dir)}
		for _, f := range manifest.AllFiles() {
			item.Remote.PackSize += f.Size
		}
		if problem != nil {
			item.Problem = problem.Error()
		}
		items = append(items, item)
	}
	sortCatalog(items)
	return items, nil
}
