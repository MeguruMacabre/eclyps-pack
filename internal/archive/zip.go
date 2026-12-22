package archive

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
)

func extractZip(
	ctx context.Context,
	source string,
	root *os.Root,
) error {
	reader, err := zip.OpenReader(source)
	if err != nil {
		if reader != nil {
			reader.Close()
		}
		return err
	}
	defer reader.Close()

	for _, entry := range reader.File {
		if err := ctx.Err(); err != nil {
			return err
		}

		if strings.Contains(entry.Name, "\\") {
			return fmt.Errorf("invalid archive path: %s", entry.Name)
		}

		name, err := filepath.Localize(path.Clean(entry.Name))
		if err != nil {
			return err
		}

		if entry.FileInfo().IsDir() {
			if err := root.MkdirAll(name, 0755); err != nil {
				return err
			}

			continue
		}

		if !entry.Mode().IsRegular() {
			return fmt.Errorf(
				"unsupported archive entry: %s",
				entry.Name,
			)
		}

		file, err := entry.Open()
		if err != nil {
			return err
		}

		copyErr := writeFile(root, name, entry.Mode(), file)
		closeErr := file.Close()

		if err := errors.Join(copyErr, closeErr); err != nil {
			return err
		}
	}

	return nil
}
