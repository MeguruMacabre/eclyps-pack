package pack

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
)

func hashFile(path string) (string, int64, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer file.Close()

	hash := sha256.New()

	size, err := io.Copy(hash, file)
	if err != nil {
		return "", 0, err
	}

	checksum := hex.EncodeToString(hash.Sum(nil))

	return checksum, size, nil
}
