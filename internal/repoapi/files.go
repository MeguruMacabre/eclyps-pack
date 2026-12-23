package repoapi

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/MeguruMacabre/eclyps-pack/internal/download"
	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
)

func validChecksum(checksum string) bool {
	if len(checksum) != sha256.Size*2 {
		return false
	}

	if checksum != strings.ToLower(checksum) {
		return false
	}

	_, err := hex.DecodeString(checksum)

	return err == nil
}

func (c *Client) HasFile(
	ctx context.Context,
	checksum string,
) (bool, error) {
	if !validChecksum(checksum) {
		return false, fmt.Errorf("invalid SHA-256 checksum")
	}

	req, err := c.newRequest(
		ctx,
		http.MethodHead,
		"/api/v1/files/"+checksum,
		nil,
		false,
	)
	if err != nil {
		return false, err
	}

	resp, err := c.do(req)
	if err != nil {
		var httpErr *HTTPError

		if errors.As(err, &httpErr) &&
			httpErr.StatusCode == http.StatusNotFound {
			return false, nil
		}

		return false, err
	}
	defer resp.Body.Close()

	return true, nil
}

func (c *Client) UploadFile(
	ctx context.Context,
	entry pack.FileEntry,
	reader io.Reader,
) error {
	if !validChecksum(entry.SHA256) {
		return fmt.Errorf("invalid SHA-256 checksum")
	}

	if entry.Size < 0 {
		return fmt.Errorf("invalid file size")
	}

	if reader == nil {
		return fmt.Errorf("file reader is nil")
	}

	req, err := c.newRequest(
		ctx,
		http.MethodPut,
		"/api/v1/admin/files/"+entry.SHA256,
		reader,
		true,
	)
	if err != nil {
		return err
	}

	req.Header.Set(
		"Content-Type",
		"application/octet-stream",
	)

	req.ContentLength = entry.Size

	resp, err := c.do(req)
	if err != nil {
		return fmt.Errorf("upload %s: %w", entry.Path, err)
	}
	defer resp.Body.Close()

	return nil
}

func (c *Client) DownloadFile(
	ctx context.Context,
	entry pack.FileEntry,
	destination string,
	report func(download.Progress),
) error {
	if !validChecksum(entry.SHA256) {
		return fmt.Errorf("invalid SHA-256 checksum")
	}

	if entry.Size < 0 {
		return fmt.Errorf("invalid file size")
	}

	request := download.Request{
		URL:        c.baseURL + "/api/v1/files/" + entry.SHA256,
		Path:       destination,
		SHA256:     entry.SHA256,
		Size:       entry.Size,
		HTTPClient: c.http,
	}

	if err := download.Download(ctx, request, report); err != nil {
		return fmt.Errorf("download %s: %w", entry.Path, err)
	}

	return nil
}
