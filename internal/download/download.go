package download

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/cavaliergopher/grab/v3"
)

type Request struct {
	URL        string
	Path       string
	SHA256     string
	Size       int64
	HTTPClient *http.Client
}

func Download(
	ctx context.Context,
	req Request,
	report func(Progress),
) error {
	if req.Path == "" {
		return fmt.Errorf("download path is empty")
	}

	if req.Size < 0 {
		return fmt.Errorf("invalid download size")
	}

	checksum, err := hex.DecodeString(req.SHA256)
	if err != nil || len(checksum) != sha256.Size {
		return fmt.Errorf("invalid SHA256 checksum")
	}

	dir := filepath.Dir(req.Path)

	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	matches, err := matchesFile(req.Path, checksum, req.Size)
	if err != nil {
		return err
	}

	if matches {
		info, err := os.Stat(req.Path)
		if err != nil {
			return err
		}

		if report != nil {
			report(Progress{
				Downloaded: info.Size(),
				Total:      info.Size(),
			})
		}

		return nil
	}

	nameHash := sha256.Sum256(
		[]byte(filepath.Base(req.Path)),
	)

	partialPath := filepath.Join(
		dir,
		fmt.Sprintf(
			".download-%x-%x.part",
			nameHash,
			checksum,
		),
	)

	info, err := os.Lstat(partialPath)
	if err == nil && !info.Mode().IsRegular() {
		return fmt.Errorf("invalid partial download")
	}

	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}

	request, err := grab.NewRequest(
		partialPath,
		req.URL,
	)
	if err != nil {
		return err
	}

	request = request.WithContext(ctx)
	request.Size = req.Size

	request.SetChecksum(
		sha256.New(),
		checksum,
		true,
	)

	client := grab.DefaultClient
	if req.HTTPClient != nil {
		client = grab.NewClient()
		client.HTTPClient = req.HTTPClient
	}
	response := client.Do(request)

	emit := func() {
		if report == nil {
			return
		}

		total := req.Size
		if total == 0 {
			total = response.Size()
		}

		report(Progress{
			Downloaded: response.BytesComplete(),
			Total:      total,
		})
	}

	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()

	emit()

	for {
		select {
		case <-ticker.C:
			emit()

		case <-response.Done:
			if err := response.Err(); err != nil {
				if errors.Is(err, grab.ErrBadLength) {
					os.Remove(partialPath)
				}

				return fmt.Errorf("download: %w", err)
			}

			if err := ctx.Err(); err != nil {
				return err
			}

			if err := os.Rename(partialPath, req.Path); err != nil {
				return err
			}

			emit()

			return nil
		}
	}
}

func matchesFile(
	path string,
	checksum []byte,
	size int64,
) (bool, error) {
	info, err := os.Lstat(path)

	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	if !info.Mode().IsRegular() {
		return false, fmt.Errorf("not a regular file: %s", path)
	}

	if size > 0 && info.Size() != size {
		return false, nil
	}

	file, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer file.Close()

	hash := sha256.New()

	if _, err := io.Copy(hash, file); err != nil {
		return false, err
	}

	return bytes.Equal(hash.Sum(nil), checksum), nil
}
