package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"github.com/MeguruMacabre/eclyps-pack/internal/pack"
	"image/png"
	"os"
	"path/filepath"
	"strings"
)

func (s *DesktopService) GetDefaultCover() (string, error) {
	path := filepath.Join(s.dataDir, "default-cover.png")
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if len(data) > pack.MaxArtworkBytes {
		return "", fmt.Errorf("cover too large")
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(data), nil
}
func (s *DesktopService) SetDefaultCover(value string) error {
	path := filepath.Join(s.dataDir, "default-cover.png")
	if value == "" {
		err := os.Remove(path)
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	_, value, ok := strings.Cut(value, ",")
	if !ok || len(value) > pack.MaxArtworkBytes*2 {
		return fmt.Errorf("invalid cover")
	}
	data, err := base64.StdEncoding.DecodeString(value)
	if err != nil || len(data) > pack.MaxArtworkBytes {
		return fmt.Errorf("invalid cover")
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 4096 || cfg.Height > 4096 {
		return fmt.Errorf("choose PNG up to 4096x4096")
	}
	f, err := os.CreateTemp(s.dataDir, ".cover-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
