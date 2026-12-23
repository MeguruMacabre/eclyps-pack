package pack

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"github.com/MeguruMacabre/eclyps-pack/internal/fsops"
	"os"
	"path/filepath"
)

func Open(dir string) (Instance, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return Instance{}, err
	}

	if err := fsops.CheckPending(dir); err != nil {
		return Instance{}, err
	}
	instance := Instance{
		Dir: dir,
	}

	if err := readJSON(instance.MetadataPath(), &instance.Metadata); err != nil {
		return Instance{}, err
	}

	return instance, nil
}

func (i Instance) SaveMetadata() error {
	return saveJSON(i.MetadataPath(), i.Metadata)
}

func readJSON(path string, target any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}

	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("decode %s: %w", path, err)
	}

	return nil
}

func saveJSON(path string, value any) error {
	data, err := json.Marshal(
		value,
		jsontext.WithIndent("  "),
	)
	if err != nil {
		return fmt.Errorf("marshal json: %w", err)
	}

	file, err := os.CreateTemp(filepath.Dir(path), ".json-*")
	if err != nil {
		return err
	}

	defer os.Remove(file.Name())
	defer file.Close()

	if _, err := file.Write(append(data, '\n')); err != nil {
		return err
	}

	if err := file.Close(); err != nil {
		return err
	}

	return os.Rename(file.Name(), path)
}
