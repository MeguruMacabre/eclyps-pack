package download

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type Request struct {
	URL    string
	Path   string
	SHA256 string
	Size   int64
}

func Download(
	ctx context.Context,
	req Request,
	report func(Progress),
) error {
	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		req.URL,
		nil,
	)
	if err != nil {
		return err
	}

	resp, err := http.DefaultClient.Do(request)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf(
			"unexpected status code: %d",
			resp.StatusCode,
		)
	}

	dir := filepath.Dir(req.Path)

	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	file, err := os.CreateTemp(dir, ".download-*")
	if err != nil {
		return err
	}

	defer os.Remove(file.Name())
	defer file.Close()

	hash := sha256.New()

	progress := &progressWriter{
		total:  req.Size,
		report: report,
	}

	writer := io.MultiWriter(file, hash, progress)

	written, err := io.Copy(writer, resp.Body)
	if err != nil {
		return err
	}

	if req.Size > 0 && written != req.Size {
		return fmt.Errorf("download size mismatch")
	}

	actual := hex.EncodeToString(hash.Sum(nil))

	if !strings.EqualFold(actual, req.SHA256) {
		return fmt.Errorf("SHA256 mismatch")
	}

	if err := file.Close(); err != nil {
		return err
	}

	return os.Rename(file.Name(), req.Path)
}
