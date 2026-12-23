package repository

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

var (
	ErrInvalidChecksum  = errors.New("invalid checksum")
	ErrChecksumMismatch = errors.New("checksum mismatch")
)

type FileStore struct {
	dir string
}

func NewFileStore(root string) (*FileStore, error) {
	dir, err := filepath.Abs(filepath.Join(root, "files"))
	if err != nil {
		return nil, err
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}

	return &FileStore{
		dir: dir,
	}, nil
}

func (s *FileStore) filePath(checksum string) (string, error) {
	if len(checksum) != 64 ||
		checksum != strings.ToLower(checksum) {
		return "", ErrInvalidChecksum
	}

	if _, err := hex.DecodeString(checksum); err != nil {
		return "", ErrInvalidChecksum
	}

	return filepath.Join(s.dir, checksum), nil
}

func (s *FileStore) Put(checksum string, reader io.Reader) (int64, error) {
	destination, err := s.filePath(checksum)
	if err != nil {
		return 0, err
	}

	file, err := os.CreateTemp(s.dir, ".upload-*")
	if err != nil {
		return 0, err
	}

	defer os.Remove(file.Name())
	defer file.Close()

	hash := sha256.New()

	size, err := io.Copy(
		io.MultiWriter(file, hash),
		reader,
	)
	if err != nil {
		return 0, err
	}

	actual := hex.EncodeToString(hash.Sum(nil))

	if actual != checksum {
		return 0, ErrChecksumMismatch
	}

	if err := file.Close(); err != nil {
		return 0, err
	}

	if err := os.Rename(file.Name(), destination); err != nil {
		return 0, err
	}

	return size, nil
}

func (s *FileStore) Open(checksum string) (*os.File, error) {
	filename, err := s.filePath(checksum)
	if err != nil {
		return nil, err
	}

	return os.Open(filename)
}
