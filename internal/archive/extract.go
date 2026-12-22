package archive

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func Extract(
	ctx context.Context,
	source string,
	destination string,
) error {
	root, err := os.OpenRoot(destination)
	if err != nil {
		return err
	}
	defer root.Close()

	switch {
	case strings.HasSuffix(source, ".tar.gz"):
		return extractTarGz(ctx, source, root)

	case strings.HasSuffix(source, ".zip"):
		return extractZip(ctx, source, root)

	default:
		return fmt.Errorf("unsupported archive format")
	}
}

func writeFile(
	root *os.Root,
	name string,
	mode os.FileMode,
	reader io.Reader,
) error {
	if err := root.MkdirAll(filepath.Dir(name), 0755); err != nil {
		return err
	}

	file, err := root.OpenFile(
		name,
		os.O_CREATE|os.O_WRONLY|os.O_EXCL,
		mode.Perm(),
	)
	if err != nil {
		return err
	}

	_, copyErr := io.Copy(file, reader)
	closeErr := file.Close()

	return errors.Join(copyErr, closeErr)
}
