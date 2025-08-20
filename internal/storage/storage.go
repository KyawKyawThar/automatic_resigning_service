package storage

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type StorageService interface {
	Upload(bucket, key string, body io.Reader) (string, error)
	Download(bucket, key string) (io.ReadCloser, error)
}

// LocalStorageService implements StorageService for local filesystem
type LocalStorageService struct {
	basePath string
}

// NewLocalStorageService creates a new local storage service
func NewLocalStorageService(basePath string) *LocalStorageService {
	if basePath == "" {
		basePath = "/tmp/storage"
	}
	os.MkdirAll(basePath, 0755)
	return &LocalStorageService{
		basePath: basePath,
	}
}

// Upload saves data to local filesystem
func (s *LocalStorageService) Upload(bucket, key string, body io.Reader) (string, error) {
	bucketPath := filepath.Join(s.basePath, bucket)
	if err := os.MkdirAll(bucketPath, 0755); err != nil {
		return "", fmt.Errorf("failed to create bucket directory: %v", err)
	}

	filePath := filepath.Join(bucketPath, key)
	file, err := os.Create(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %v", err)
	}
	defer file.Close()

	_, err = io.Copy(file, body)
	if err != nil {
		return "", fmt.Errorf("failed to write file: %v", err)
	}

	return fmt.Sprintf("file://%s", filePath), nil
}

// Download reads data from local filesystem
func (s *LocalStorageService) Download(bucket, key string) (io.ReadCloser, error) {
	filePath := filepath.Join(s.basePath, bucket, key)
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %v", err)
	}
	return file, nil
}
