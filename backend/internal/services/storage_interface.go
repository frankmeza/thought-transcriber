package services

type AudioStorage interface {
	UploadAudio(audioData []byte, contentType string) (string, error)
}

// GetStorageService returns R2 storage if configured, otherwise local storage
func GetStorageService() (AudioStorage, error) {
	// Try R2 first
	r2, err := NewStorageService()
	if err == nil {
		return r2, nil
	}

	// Fall back to local storage
	return NewLocalStorageService()
}
