package services

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

type LocalStorageService struct {
	uploadDir string
}

func NewLocalStorageService() (*LocalStorageService, error) {
	uploadDir := "./uploads"
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create upload directory: %w", err)
	}

	return &LocalStorageService{
		uploadDir: uploadDir,
	}, nil
}

func (s *LocalStorageService) UploadAudio(audioData []byte, contentType string) (string, error) {
	// Generate unique filename
	filename := fmt.Sprintf("%s.webm", uuid.New().String())
	filepath := filepath.Join(s.uploadDir, filename)

	// Write file to disk
	if err := os.WriteFile(filepath, audioData, 0644); err != nil {
		return "", fmt.Errorf("failed to write file: %w", err)
	}

	// Return local file URL
	return fmt.Sprintf("file://%s", filepath), nil
}
