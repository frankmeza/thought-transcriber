package services

import (
	"bytes"
	"fmt"
	"os"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
	"github.com/google/uuid"
)

type StorageService struct {
	s3Client   *s3.S3
	bucketName string
	publicURL  string
}

func NewStorageService() (*StorageService, error) {
	accountID := os.Getenv("R2_ACCOUNT_ID")
	accessKeyID := os.Getenv("R2_ACCESS_KEY_ID")
	secretAccessKey := os.Getenv("R2_SECRET_ACCESS_KEY")
	bucketName := os.Getenv("R2_BUCKET_NAME")

	// Check if credentials are missing or are placeholder values
	if accountID == "" || accessKeyID == "" || secretAccessKey == "" || bucketName == "" ||
		accountID == "your-account-id" || accessKeyID == "your-access-key-id" ||
		secretAccessKey == "your-secret-access-key" {
		return nil, fmt.Errorf("R2 credentials not configured")
	}

	endpoint := fmt.Sprintf("https://%s.r2.cloudflarestorage.com", accountID)
	publicURL := os.Getenv("R2_PUBLIC_URL") // Optional: custom domain for public access

	sess, err := session.NewSession(&aws.Config{
		Region:      aws.String("auto"),
		Endpoint:    aws.String(endpoint),
		Credentials: credentials.NewStaticCredentials(accessKeyID, secretAccessKey, ""),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create AWS session: %w", err)
	}

	return &StorageService{
		s3Client:   s3.New(sess),
		bucketName: bucketName,
		publicURL:  publicURL,
	}, nil
}

func (s *StorageService) UploadAudio(audioData []byte, contentType string) (string, error) {
	// Generate unique filename
	filename := fmt.Sprintf("recordings/%s.webm", uuid.New().String())

	// Upload to R2
	_, err := s.s3Client.PutObject(&s3.PutObjectInput{
		Bucket:      aws.String(s.bucketName),
		Key:         aws.String(filename),
		Body:        bytes.NewReader(audioData),
		ContentType: aws.String(contentType),
	})
	if err != nil {
		return "", fmt.Errorf("failed to upload to R2: %w", err)
	}

	// Return public URL
	if s.publicURL != "" {
		return fmt.Sprintf("%s/%s", s.publicURL, filename), nil
	}

	// Fallback to R2 endpoint URL
	return fmt.Sprintf("https://%s/%s", s.bucketName, filename), nil
}
