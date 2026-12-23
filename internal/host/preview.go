package host

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"reflect"

	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
	"github.com/MeguruMacabre/eclyps-pack/internal/repoapi"
)

type PublicationPreview struct {
	Current         pack.Manifest
	Previous        *pack.Manifest
	Publication     pack.Changes
	ClientUpdate    pack.Changes
	MetadataChanged bool
	VersionConflict bool
}

func Preview(
	ctx context.Context,
	instance pack.Instance,
	client *repoapi.Client,
) (PublicationPreview, error) {
	current, err := pack.ScanRelease(ctx, instance)
	if err != nil {
		return PublicationPreview{}, err
	}

	if err := current.Validate(); err != nil {
		return PublicationPreview{}, err
	}

	previous, err := client.Latest(
		ctx,
		instance.Metadata.ID,
	)

	if err != nil {
		var httpErr *repoapi.HTTPError

		if errors.As(err, &httpErr) &&
			httpErr.StatusCode == http.StatusNotFound {

			changes := pack.Compare(
				pack.Manifest{},
				current,
			)

			return PublicationPreview{
				Current:      current,
				Publication:  changes,
				ClientUpdate: changes,
			}, nil
		}

		return PublicationPreview{}, fmt.Errorf(
			"get published manifest: %w",
			err,
		)
	}

	publication := pack.Compare(previous, current)
	update := pack.PlanUpdate(previous, current)

	metadataChanged := !reflect.DeepEqual(previous.Runtime, current.Runtime) || !reflect.DeepEqual(
		previous.Metadata,
		current.Metadata,
	)

	filesChanged :=
		len(publication.Added) > 0 ||
			len(publication.Modified) > 0 ||
			len(publication.Removed) > 0

	versionConflict :=
		previous.Metadata.Version == current.Metadata.Version &&
			(filesChanged || metadataChanged)

	return PublicationPreview{
		Current:         current,
		Previous:        &previous,
		Publication:     publication,
		ClientUpdate:    update,
		MetadataChanged: metadataChanged,
		VersionConflict: versionConflict,
	}, nil
}
