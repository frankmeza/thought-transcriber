package models

import (
	"time"

	"github.com/google/uuid"
)

type Recording struct {
	ID              uuid.UUID `json:"id" db:"id"`
	UserID          *string   `json:"user_id,omitempty" db:"user_id"`
	AudioURL        string    `json:"audio_url" db:"audio_url"`
	FileSizeBytes   *int64    `json:"file_size_bytes,omitempty" db:"file_size_bytes"`
	DurationSeconds *float64  `json:"duration_seconds,omitempty" db:"duration_seconds"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`
}

type Transcription struct {
	ID                   uuid.UUID `json:"id" db:"id"`
	RecordingID          uuid.UUID `json:"recording_id" db:"recording_id"`
	TranscriptText       string    `json:"transcript_text" db:"transcript_text"`
	Language             *string   `json:"language,omitempty" db:"language"`
	Confidence           *float64  `json:"confidence,omitempty" db:"confidence"`
	TranscriptionService string    `json:"transcription_service" db:"transcription_service"`
	CreatedAt            time.Time `json:"created_at" db:"created_at"`
}

type Format struct {
	ID              uuid.UUID `json:"id" db:"id"`
	TranscriptionID uuid.UUID `json:"transcription_id" db:"transcription_id"`
	FormatType      string    `json:"format_type" db:"format_type"`
	Content         string    `json:"content" db:"content"`
	LLMService      string    `json:"llm_service" db:"llm_service"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
}

// FormatType constants
const (
	FormatBulletPoints  = "bullet_points"
	FormatTweet         = "tweet"
	FormatHaiku         = "haiku"
	FormatLimerick      = "limerick"
	FormatOnionHeadline = "onion_headline"
	FormatEssay         = "essay"
)

// Response DTOs
type RecordingWithTranscript struct {
	Recording
	Transcription *Transcription `json:"transcription,omitempty"`
	Formats       []Format       `json:"formats,omitempty"`
}

type UploadResponse struct {
	Recording     Recording     `json:"recording"`
	Transcription Transcription `json:"transcription"`
}
