package launcher

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"

	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
	"github.com/MeguruMacabre/eclyps-pack/internal/repoapi"
)

const updateMarker = ".update-in-progress"

func Update(
	ctx context.Context,
	instance pack.Instance,
	client *repoapi.Client,
	report func(InstallProgress),
) (pack.Instance, error) {
	markerPath := filepath.Join(instance.Dir, updateMarker)

	if err := checkInstallDestination(markerPath); err != nil {
		return pack.Instance{}, fmt.Errorf(
			"interrupted update requires recovery: %w",
			err,
		)
	}

	plan, err := PlanUpdate(ctx, instance, client)
	if err != nil {
		return pack.Instance{}, err
	}

	if err := ensureNoConflicts(
		ctx,
		instance,
		plan,
	); err != nil {
		return pack.Instance{}, err
	}

	stageRel := filepath.Join(
		".updates",
		plan.Published.Metadata.Version,
	)

	stageDir := filepath.Join(instance.Dir, stageRel)

	if err := prepareUpdateStage(
		stageDir,
		plan.Published,
	); err != nil {
		return pack.Instance{}, err
	}

	files := make(
		[]pack.FileEntry,
		0,
		len(plan.Changes.Added)+len(plan.Changes.Modified),
	)

	files = append(files, plan.Changes.Added...)

	for _, change := range plan.Changes.Modified {
		files = append(files, change.Current)
	}

	progress, err := downloadPackFiles(
		ctx,
		client,
		filepath.Join(stageDir, "files"),
		files,
		report,
	)
	if err != nil {
		return pack.Instance{}, err
	}

	if plan.RuntimeChanged {
		gameFiles := append([]pack.FileEntry{}, plan.RuntimeChanges.Added...)
		for _, c := range plan.RuntimeChanges.Modified {
			gameFiles = append(gameFiles, c.Current)
		}
		if len(gameFiles) > 0 {
			_, err := downloadPackFiles(ctx, client, filepath.Join(stageDir, "game"), gameFiles, func(p InstallProgress) {
				p.Stage = "game"
				p.Detail = p.File
				p.StepCurrent = p.DownloadedBytes
				p.StepTotal = p.TotalBytes
				if report != nil {
					report(p)
				}
			})
			if err != nil {
				return pack.Instance{}, err
			}
		}
	}
	if err := ensureNoConflicts(ctx, instance, plan); err != nil {
		return pack.Instance{}, err
	}

	if err := pack.SaveManifest(
		filepath.Join(stageDir, "manifest.json"),
		plan.NextManifest,
	); err != nil {
		return pack.Instance{}, err
	}

	metadata, err := json.Marshal(plan.NextManifest.Metadata)
	if err != nil {
		return pack.Instance{}, err
	}

	if err := os.WriteFile(
		filepath.Join(stageDir, "pack.json"),
		metadata,
		0644,
	); err != nil {
		return pack.Instance{}, err
	}

	moves, err := buildUpdateMoves(plan, stageRel)
	if err != nil {
		return pack.Instance{}, err
	}

	progress.Stage = "applying"
	progress.File = ""

	if report != nil {
		report(progress)
	}

	if err := ctx.Err(); err != nil {
		return pack.Instance{}, err
	}

	root, err := os.OpenRoot(instance.Dir)
	if err != nil {
		return pack.Instance{}, err
	}
	defer root.Close()

	if err := writeUpdateJournal(
		root,
		instance.Dir,
		plan.Published.Metadata.Version,
		moves,
	); err != nil {
		return pack.Instance{}, err
	}

	for i := range moves {
		if err := moves[i].apply(root); err != nil {
			rollbackErr := rollbackMoves(root, moves[:i+1])

			if rollbackErr != nil {
				return pack.Instance{}, errors.Join(
					err,
					rollbackErr,
				)
			}

			return pack.Instance{}, errors.Join(
				err,
				root.Remove(updateMarker),
			)
		}
	}

	instance.Metadata = plan.NextManifest.Metadata

	if err := root.Remove(updateMarker); err != nil {
		return instance, fmt.Errorf(
			"update applied but marker cleanup failed: %w",
			err,
		)
	}

	os.RemoveAll(stageDir)

	progress.Stage = "completed"

	if report != nil {
		report(progress)
	}

	return instance, nil
}

func ensureNoConflicts(
	ctx context.Context,
	instance pack.Instance,
	plan UpdatePlan,
) error {
	conflicts, err := CheckUpdateConflicts(
		ctx,
		instance,
		plan,
	)
	if err != nil {
		return err
	}

	if len(conflicts) > 0 {
		return fmt.Errorf(
			"update conflict: %s: %s",
			conflicts[0].Path,
			conflicts[0].Reason,
		)
	}

	return nil
}

func prepareUpdateStage(
	dir string,
	manifest pack.Manifest,
) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	path := filepath.Join(dir, "pending.json")

	pending, err := pack.LoadManifest(path)

	switch {
	case errors.Is(err, os.ErrNotExist):
		return pack.SaveManifest(path, manifest)

	case err != nil:
		return err

	case !reflect.DeepEqual(pending, manifest):
		return fmt.Errorf("update staging manifest mismatch")
	}

	return nil
}

func buildUpdateMoves(
	plan UpdatePlan,
	stageRel string,
) ([]updateMove, error) {
	var moves []updateMove

	addMove := func(
		tree string,
		entry pack.FileEntry,
		downloaded bool,
		replace bool,
	) error {
		path, err := filepath.Localize(entry.Path)
		if err != nil {
			return err
		}

		target := filepath.Join(tree, path)

		move := updateMove{
			target: target,
			backup: filepath.Join(
				stageRel,
				"backup",
				target,
			),
			replace: replace,
		}

		if downloaded {
			dir := "files"
			if tree == "game" {
				dir = "game"
			}
			move.source = filepath.Join(stageRel, dir, path)
		}

		moves = append(moves, move)

		return nil
	}

	for _, entry := range plan.Changes.Removed {
		if err := addMove("pack", entry, false, true); err != nil {
			return nil, err
		}
	}

	for _, entry := range plan.Changes.Added {
		if err := addMove("pack", entry, true, false); err != nil {
			return nil, err
		}
	}

	for _, change := range plan.Changes.Modified {
		if err := addMove("pack", change.Current, true, true); err != nil {
			return nil, err
		}
	}

	for _, f := range plan.RuntimeChanges.Removed {
		if err := addMove("game", f, false, true); err != nil {
			return nil, err
		}
	}
	for _, f := range plan.RuntimeChanges.Added {
		if err := addMove("game", f, true, false); err != nil {
			return nil, err
		}
	}
	for _, f := range plan.RuntimeChanges.Modified {
		if err := addMove("game", f.Current, true, true); err != nil {
			return nil, err
		}
	}
	for _, name := range []string{
		"pack.json",
		"manifest.json",
	} {
		moves = append(moves, updateMove{
			source:  filepath.Join(stageRel, name),
			target:  name,
			backup:  filepath.Join(stageRel, "backup", name),
			replace: true,
		})
	}

	return moves, nil
}
