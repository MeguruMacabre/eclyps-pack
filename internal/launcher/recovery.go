package launcher

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type updateJournal struct {
	Version string         `json:"version"`
	Moves   []journalEntry `json:"moves"`
}

type journalEntry struct {
	Target    string `json:"target"`
	HadTarget bool   `json:"had_target"`
	HasSource bool   `json:"has_source"`
}

func writeUpdateJournal(
	root *os.Root,
	instanceDir string,
	version string,
	moves []updateMove,
) error {
	journal := updateJournal{
		Version: version,
		Moves:   make([]journalEntry, 0, len(moves)),
	}

	for _, move := range moves {
		exists, err := journalFileExists(root, move.target)
		if err != nil {
			return err
		}

		if exists && !move.replace {
			return fmt.Errorf(
				"destination already exists: %s",
				move.target,
			)
		}

		backup, err := journalFileExists(root, move.backup)
		if err != nil {
			return err
		}

		if backup {
			return fmt.Errorf(
				"backup already exists: %s",
				move.backup,
			)
		}

		if move.source != "" {
			source, err := journalFileExists(root, move.source)
			if err != nil {
				return err
			}

			if !source {
				return fmt.Errorf(
					"missing source: %s",
					move.source,
				)
			}
		}

		journal.Moves = append(journal.Moves, journalEntry{
			Target:    filepath.ToSlash(move.target),
			HadTarget: exists,
			HasSource: move.source != "",
		})
	}

	data, err := json.Marshal(journal)
	if err != nil {
		return err
	}

	file, err := os.CreateTemp(
		instanceDir,
		".update-journal-*",
	)
	if err != nil {
		return err
	}

	defer os.Remove(file.Name())
	defer file.Close()

	if _, err := file.Write(data); err != nil {
		return err
	}

	if err := file.Sync(); err != nil {
		return err
	}

	if err := file.Close(); err != nil {
		return err
	}

	exists, err := journalFileExists(root, updateMarker)
	if err != nil {
		return err
	}

	if exists {
		return fmt.Errorf("unfinished update already exists")
	}

	return root.Rename(
		filepath.Base(file.Name()),
		updateMarker,
	)
}

func RecoverUpdate(instanceDir string) (bool, error) {
	root, err := os.OpenRoot(instanceDir)
	if err != nil {
		return false, err
	}
	defer root.Close()

	exists, err := journalFileExists(root, updateMarker)
	if err != nil {
		return false, err
	}

	if !exists {
		return false, nil
	}

	data, err := root.ReadFile(updateMarker)
	if err != nil {
		return false, err
	}

	var journal updateJournal

	if err := json.Unmarshal(data, &journal); err != nil {
		return false, fmt.Errorf(
			"invalid update journal: %w",
			err,
		)
	}

	moves, err := journalMoves(journal)
	if err != nil {
		return false, err
	}

	for i := len(moves) - 1; i >= 0; i-- {
		if err := recoverMove(
			root,
			moves[i],
			journal.Moves[i],
		); err != nil {
			return false, err
		}
	}

	if err := root.Remove(updateMarker); err != nil {
		return false, err
	}

	return true, nil
}

func journalMoves(journal updateJournal) ([]updateMove, error) {
	version, err := filepath.Localize(journal.Version)
	if err != nil ||
		version == "." ||
		strings.ContainsAny(journal.Version, "/\\:") {
		return nil, fmt.Errorf("invalid journal version")
	}

	count := len(journal.Moves)

	if count < 2 ||
		journal.Moves[count-2].Target != "pack.json" ||
		journal.Moves[count-1].Target != "manifest.json" {
		return nil, fmt.Errorf("invalid journal metadata")
	}

	stage := filepath.Join(".updates", version)

	moves := make([]updateMove, 0, count)
	seen := make(map[string]bool, count)

	for _, entry := range journal.Moves {
		target, err := filepath.Localize(entry.Target)
		if err != nil || strings.ContainsAny(entry.Target, "\\:") {
			return nil, fmt.Errorf(
				"invalid journal path: %s",
				entry.Target,
			)
		}

		key := strings.ToLower(entry.Target)

		if seen[key] {
			return nil, fmt.Errorf(
				"duplicate journal path: %s",
				entry.Target,
			)
		}

		seen[key] = true

		move := updateMove{
			target: target,
			backup: filepath.Join(stage, "backup", target),
		}

		switch {
		case entry.Target == "pack.json",
			entry.Target == "manifest.json":
			if !entry.HasSource || !entry.HadTarget {
				return nil, fmt.Errorf("invalid metadata operation")
			}

			move.source = filepath.Join(stage, target)

		case strings.HasPrefix(entry.Target, "pack/"), strings.HasPrefix(entry.Target, "game/"):
			if entry.HasSource {
				tree, rel, _ := strings.Cut(entry.Target, "/")
				path, err := filepath.Localize(rel)
				if err != nil || path == "." {
					return nil, fmt.Errorf("invalid pack path")
				}

				dir := "files"
				if tree == "game" {
					dir = "game"
				}
				move.source = filepath.Join(stage, dir, path)
			}

		default:
			return nil, fmt.Errorf(
				"invalid journal target: %s",
				entry.Target,
			)
		}

		moves = append(moves, move)
	}

	return moves, nil
}

func recoverMove(
	root *os.Root,
	move updateMove,
	entry journalEntry,
) error {
	target, err := journalFileExists(root, move.target)
	if err != nil {
		return err
	}

	backup, err := journalFileExists(root, move.backup)
	if err != nil {
		return err
	}

	var source bool

	if entry.HasSource {
		source, err = journalFileExists(root, move.source)
		if err != nil {
			return err
		}
	}

	inconsistent := func() error {
		return fmt.Errorf(
			"inconsistent recovery state: %s",
			move.target,
		)
	}

	switch {
	case backup:
		if !entry.HadTarget {
			return inconsistent()
		}

		if entry.HasSource {
			if source == target {
				return inconsistent()
			}
		} else if target {
			return inconsistent()
		}

		move.oldMoved = true
		move.newMoved = entry.HasSource && target

	case entry.HadTarget:
		if !target || (entry.HasSource && !source) {
			return inconsistent()
		}

	case entry.HasSource:
		if source == target {
			return inconsistent()
		}

		move.newMoved = target

	default:
		if target {
			return inconsistent()
		}
	}

	return rollbackMoves(root, []updateMove{move})
}

func journalFileExists(
	root *os.Root,
	path string,
) (bool, error) {
	info, err := root.Lstat(path)

	switch {
	case errors.Is(err, os.ErrNotExist):
		return false, nil

	case err != nil:
		return false, err

	case !info.Mode().IsRegular():
		return false, fmt.Errorf(
			"not a regular file: %s",
			path,
		)
	}

	return true, nil
}
