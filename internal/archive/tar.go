package archive

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
)

type symbolicLink struct {
	name   string
	target string
}

func extractTarGz(
	ctx context.Context,
	source string,
	root *os.Root,
) error {
	file, err := os.Open(source)
	if err != nil {
		return err
	}
	defer file.Close()

	gz, err := gzip.NewReader(file)
	if err != nil {
		return err
	}
	defer gz.Close()

	reader := tar.NewReader(gz)

	var links []symbolicLink

	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		header, err := reader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}

		name, err := filepath.Localize(path.Clean(header.Name))
		if err != nil {
			return err
		}

		switch header.Typeflag {
		case tar.TypeDir:
			if err := root.MkdirAll(name, 0755); err != nil {
				return err
			}

		case tar.TypeReg:
			if err := writeFile(
				root,
				name,
				header.FileInfo().Mode(),
				reader,
			); err != nil {
				return err
			}

		case tar.TypeSymlink:
			if header.Linkname == "" ||
				path.IsAbs(header.Linkname) ||
				strings.Contains(header.Linkname, "\\") {
				return fmt.Errorf("invalid symbolic link: %s", name)
			}

			target := path.Clean(path.Join(
				path.Dir(header.Name),
				header.Linkname,
			))

			if _, err := filepath.Localize(target); err != nil {
				return fmt.Errorf("invalid link target: %w", err)
			}

			links = append(links, symbolicLink{
				name:   name,
				target: filepath.FromSlash(header.Linkname),
			})

		default:
			return fmt.Errorf(
				"unsupported archive entry: %s",
				header.Name,
			)
		}
	}

	for _, link := range links {
		if err := root.MkdirAll(filepath.Dir(link.name), 0755); err != nil {
			return err
		}

		if err := root.Symlink(link.target, link.name); err != nil {
			return err
		}
	}

	for _, link := range links {
		if _, err := root.Stat(link.name); err != nil {
			return fmt.Errorf("invalid symbolic link: %w", err)
		}
	}

	return nil
}
