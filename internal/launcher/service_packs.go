package launcher

import "context"

type CatalogResult struct {
	Items []CatalogItem
	URL   string
	Local bool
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
		return CatalogResult{}, err
	}

	items, err := Catalog(
		ctx,
		connection.Client,
		s.options.InstancesDir,
	)
	if err != nil {
		return CatalogResult{}, err
	}

	return CatalogResult{
		Items: items,
		URL:   connection.URL,
		Local: connection.Local,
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
