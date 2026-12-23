package launcher

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"image"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"

	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
)

func pngData(data []byte) (string, error) {
	if len(data) > pack.MaxArtworkBytes {
		return "", fmt.Errorf("image is too large")
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || format != "png" || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 4096 || cfg.Height > 4096 {
		return "", fmt.Errorf("invalid PNG")
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(data), nil
}

func (s *Service) Artwork(ctx context.Context, entry pack.FileEntry) (string, error) {
	if entry.Size <= 0 || entry.Size > pack.MaxArtworkBytes || (entry.Path != "icon.png" && entry.Path != "cover.png") {
		return "", fmt.Errorf("invalid artwork entry")
	}
	if len(entry.SHA256) != 64 || strings.ToLower(entry.SHA256) != entry.SHA256 {
		return "", fmt.Errorf("invalid checksum")
	}
	if _, err := hex.DecodeString(entry.SHA256); err != nil {
		return "", err
	}
	cache := filepath.Join(filepath.Dir(s.options.SettingsPath), "artwork-cache")
	if err := os.MkdirAll(cache, 0700); err != nil {
		return "", err
	}
	name := filepath.Join(cache, entry.SHA256+".png")
	if info, err := os.Lstat(name); err == nil && info.Mode().IsRegular() && info.Size() == entry.Size {
		if data, err := os.ReadFile(name); err == nil && fmt.Sprintf("%x", sha256.Sum256(data)) == entry.SHA256 {
			return pngData(data)
		}
	}
	connection, err := s.connect(ctx)
	if err != nil {
		return "", err
	}
	if err := connection.Client.DownloadFile(ctx, entry, name, nil); err != nil {
		return "", err
	}
	data, err := os.ReadFile(name)
	if err != nil {
		return "", err
	}
	return pngData(data)
}
