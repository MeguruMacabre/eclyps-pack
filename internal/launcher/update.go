package launcher

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"

	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
	"github.com/MeguruMacabre/eclyps-pack/internal/repoapi"
)

type UpdatePlan struct {
	Installed      pack.Manifest
	Published      pack.Manifest
	Changes        pack.Changes
	NextManifest   pack.Manifest
	RuntimeChanged bool
}

func PlanUpdate(
	ctx context.Context,
	instance pack.Instance,
	client *repoapi.Client,
) (UpdatePlan, error) {
	installed, err := pack.LoadManifest(
		filepath.Join(instance.Dir, "manifest.json"),
	)
	if err != nil {
		return UpdatePlan{}, err
	}

	if err := installed.Validate(); err != nil {
		return UpdatePlan{}, err
	}

	if installed.Metadata.ID != instance.Metadata.ID {
		return UpdatePlan{}, fmt.Errorf("pack ID mismatch")
	}

	if installed.Metadata.Version != instance.Metadata.Version {
		return UpdatePlan{}, fmt.Errorf(
			"instance metadata version mismatch",
		)
	}

	published, err := client.Latest(
		ctx,
		instance.Metadata.ID,
	)
	if err != nil {
		return UpdatePlan{}, err
	}

	if err := requireRuntime(published); err != nil {
		return UpdatePlan{}, err
	}
	changes := pack.PlanUpdate(installed, published)
	if err := reconcileManaged(ctx, instance, installed, published, &changes); err != nil {
		return UpdatePlan{}, err
	}

	next := buildUpdatedManifest(
		installed,
		published,
		changes,
	)

	if err := next.Validate(); err != nil {
		return UpdatePlan{}, err
	}

	return UpdatePlan{
		Installed:    installed,
		Published:    published,
		Changes:      changes,
		NextManifest: next,
		RuntimeChanged: installed.Runtime == nil || !reflect.DeepEqual(installed.Runtime.Files, published.Runtime.Files) || runtimeChanged(
			installed.Metadata,
			published.Metadata,
		),
	}, nil
}

func buildUpdatedManifest(
	installed pack.Manifest,
	published pack.Manifest,
	changes pack.Changes,
) pack.Manifest {
	files := make(
		map[string]pack.FileEntry,
		len(installed.Files),
	)

	for _, file := range installed.Files {
		files[file.Path] = file
	}

	for _, file := range changes.Removed {
		delete(files, file.Path)
	}

	for _, file := range changes.Added {
		files[file.Path] = file
	}

	for _, file := range changes.Modified {
		files[file.Current.Path] = file.Current
	}

	entries := make([]pack.FileEntry, 0, len(files))

	for _, file := range files {
		entries = append(entries, file)
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Path < entries[j].Path
	})

	return pack.Manifest{
		Metadata: published.Metadata,
		Files:    entries,
		Runtime:  published.Runtime,
	}
}

func runtimeChanged(
	installed pack.Metadata,
	published pack.Metadata,
) bool {
	return installed.Platform != published.Platform || installed.MinecraftVersion != published.MinecraftVersion ||
		installed.Loader != published.Loader ||
		installed.LoaderVersion != published.LoaderVersion ||
		installed.JavaMajor != published.JavaMajor ||
		installed.ProfileID != published.ProfileID
}

func reconcileManaged(ctx context.Context, i pack.Instance, old, new pack.Manifest, changes *pack.Changes) error {
	root, err := os.OpenRoot(i.PackDir())
	if err != nil {
		return err
	}
	defer root.Close()
	dirs := map[string]bool{}
	for _, d := range new.Metadata.UpdateDirs {
		dirs[d] = true
	}
	previous := map[string]pack.FileEntry{}
	for _, f := range old.Files {
		previous[f.Path] = f
	}
	for _, f := range new.Files {
		top, _, ok := strings.Cut(f.Path, "/")
		if !ok || !dirs[top] {
			continue
		}
		prior, owned := previous[f.Path]
		if !owned || !sameContent(prior, f) {
			continue
		}
		actual, exists, err := readLocalFile(ctx, root, f.Path)
		if err != nil {
			return err
		}
		if !exists || !sameContent(actual, f) {
			changes.Modified = append(changes.Modified, pack.ModifiedFile{Previous: prior, Current: f})
			changes.Unchanged--
		}
	}
	return nil
}
