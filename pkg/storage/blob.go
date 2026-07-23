package storage

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
)

// SaveBlob saves the given byte slice to a file and returns its SHA256 hash.
func (s *Storage) SaveBlob(data []byte) (string, error) {
	hash := sha256.Sum256(data)
	hashStr := hex.EncodeToString(hash[:])

	blobPath := filepath.Join(s.blobDir, hashStr)

	// If the file already exists, we don't need to overwrite it.
	if _, err := os.Stat(blobPath); err == nil {
		return hashStr, nil
	}

	err := os.WriteFile(blobPath, data, 0644)
	if err != nil {
		return "", err
	}

	return hashStr, nil
}

func (s *Storage) GetBlobReader(hash string) (io.ReadCloser, error) {
	blobPath := filepath.Join(s.blobDir, hash)
	return os.Open(blobPath)
}

func (s *Storage) ReadBlob(hash string) ([]byte, error) {
	blobPath := filepath.Join(s.blobDir, hash)
	return os.ReadFile(blobPath)
}
