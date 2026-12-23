package launcher

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type updateMove struct {
	source   string
	target   string
	backup   string
	replace  bool
	oldMoved bool
	newMoved bool
}

func (m *updateMove) apply(root *os.Root) error {
	info, err := root.Lstat(m.target)

	switch {
	case err == nil:
		if !m.replace {
			return fmt.Errorf(
				"destination already exists: %s",
				m.target,
			)
		}

		if !info.Mode().IsRegular() {
			return fmt.Errorf(
				"not a regular file: %s",
				m.target,
			)
		}

		if _, err := root.Lstat(m.backup); err == nil {
			return fmt.Errorf(
				"backup already exists: %s",
				m.backup,
			)
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}

		if err := root.MkdirAll(
			filepath.Dir(m.backup),
			0755,
		); err != nil {
			return err
		}

		if err := root.Rename(m.target, m.backup); err != nil {
			return err
		}

		m.oldMoved = true

	case !errors.Is(err, os.ErrNotExist):
		return err
	}

	if m.source == "" {
		return nil
	}

	if err := root.MkdirAll(
		filepath.Dir(m.target),
		0755,
	); err != nil {
		return err
	}

	if err := root.Rename(m.source, m.target); err != nil {
		return err
	}

	m.newMoved = true

	return nil
}

func rollbackMoves(
	root *os.Root,
	moves []updateMove,
) error {
	var result error

	for i := len(moves) - 1; i >= 0; i-- {
		move := moves[i]

		if move.newMoved {
			if err := root.Rename(
				move.target,
				move.source,
			); err != nil {
				result = errors.Join(result, err)
				continue
			}
		}

		if move.oldMoved {
			if err := root.Rename(
				move.backup,
				move.target,
			); err != nil {
				result = errors.Join(result, err)
			}
		}
	}

	return result
}
