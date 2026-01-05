package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/frankmeza/thought-transcriber/internal/database"
	"github.com/frankmeza/thought-transcriber/internal/models"
	"github.com/frankmeza/thought-transcriber/internal/services"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type Handler struct {
	db             *database.DB
	whisper        services.Transcriber
	claude         *services.ClaudeService
	storage        services.AudioStorage
}

func NewHandler(db *database.DB) (*Handler, error) {
	storage, err := services.GetStorageService()
	if err != nil {
		return nil, fmt.Errorf("failed to initialize storage service: %w", err)
	}

	return &Handler{
		db:      db,
		whisper: services.GetTranscriber(),
		claude:  services.NewClaudeService(),
		storage: storage,
	}, nil
}

// UploadAndTranscribe handles audio upload, storage, and transcription
func (h *Handler) UploadAndTranscribe(w http.ResponseWriter, r *http.Request) {
	// Parse multipart form (max 50MB)
	if err := r.ParseMultipartForm(50 << 20); err != nil {
		http.Error(w, "Failed to parse form", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("audio")
	if err != nil {
		http.Error(w, "Failed to get audio file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Read audio data
	audioData, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Failed to read audio file", http.StatusInternalServerError)
		return
	}

	// Upload to R2
	audioURL, err := h.storage.UploadAudio(audioData, header.Header.Get("Content-Type"))
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to upload audio: %v", err), http.StatusInternalServerError)
		return
	}

	// Create recording record
	var recordingID uuid.UUID
	fileSize := int64(len(audioData))
	err = h.db.QueryRow(`
		INSERT INTO recordings (audio_url, file_size_bytes)
		VALUES ($1, $2)
		RETURNING id
	`, audioURL, fileSize).Scan(&recordingID)
	if err != nil {
		http.Error(w, "Failed to create recording", http.StatusInternalServerError)
		return
	}

	// Transcribe with Whisper
	transcription, err := h.whisper.Transcribe(audioData, header.Filename)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to transcribe: %v", err), http.StatusInternalServerError)
		return
	}

	// Store transcription
	var transcriptionID uuid.UUID
	err = h.db.QueryRow(`
		INSERT INTO transcriptions (recording_id, transcript_text, language, transcription_service)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`, recordingID, transcription.Text, transcription.Language, "whisper").Scan(&transcriptionID)
	if err != nil {
		http.Error(w, "Failed to store transcription", http.StatusInternalServerError)
		return
	}

	// Return response
	response := models.UploadResponse{
		Recording: models.Recording{
			ID:            recordingID,
			AudioURL:      audioURL,
			FileSizeBytes: &fileSize,
		},
		Transcription: models.Transcription{
			ID:                   transcriptionID,
			RecordingID:          recordingID,
			TranscriptText:       transcription.Text,
			TranscriptionService: "whisper",
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GenerateFormats generates all formats for a transcription
func (h *Handler) GenerateFormats(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	transcriptionID := vars["id"]

	// Get transcription
	var transcriptText string
	err := h.db.QueryRow(`
		SELECT transcript_text FROM transcriptions WHERE id = $1
	`, transcriptionID).Scan(&transcriptText)
	if err == sql.ErrNoRows {
		http.Error(w, "Transcription not found", http.StatusNotFound)
		return
	} else if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// Generate all formats
	formatTypes := []string{
		models.FormatBulletPoints,
		models.FormatTweet,
		models.FormatHaiku,
		models.FormatLimerick,
		models.FormatOnionHeadline,
		models.FormatEssay,
	}

	var generatedFormats []models.Format

	for _, formatType := range formatTypes {
		content, err := h.claude.GenerateFormat(transcriptText, formatType)
		if err != nil {
			http.Error(w, fmt.Sprintf("Failed to generate %s: %v", formatType, err), http.StatusInternalServerError)
			return
		}

		// Store format
		var format models.Format
		err = h.db.QueryRow(`
			INSERT INTO formats (transcription_id, format_type, content, llm_service)
			VALUES ($1, $2, $3, $4)
			RETURNING id, transcription_id, format_type, content, llm_service, created_at
		`, transcriptionID, formatType, content, "claude").Scan(
			&format.ID,
			&format.TranscriptionID,
			&format.FormatType,
			&format.Content,
			&format.LLMService,
			&format.CreatedAt,
		)
		if err != nil {
			http.Error(w, "Failed to store format", http.StatusInternalServerError)
			return
		}

		generatedFormats = append(generatedFormats, format)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(generatedFormats)
}

// GetRecording retrieves a recording with its transcription and formats
func (h *Handler) GetRecording(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	recordingID := vars["id"]

	// Get recording
	var recording models.Recording
	err := h.db.QueryRow(`
		SELECT id, user_id, audio_url, file_size_bytes, duration_seconds, created_at, updated_at
		FROM recordings WHERE id = $1
	`, recordingID).Scan(
		&recording.ID,
		&recording.UserID,
		&recording.AudioURL,
		&recording.FileSizeBytes,
		&recording.DurationSeconds,
		&recording.CreatedAt,
		&recording.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		http.Error(w, "Recording not found", http.StatusNotFound)
		return
	} else if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	response := models.RecordingWithTranscript{Recording: recording}

	// Get transcription
	var transcription models.Transcription
	err = h.db.QueryRow(`
		SELECT id, recording_id, transcript_text, language, confidence, transcription_service, created_at
		FROM transcriptions WHERE recording_id = $1
	`, recordingID).Scan(
		&transcription.ID,
		&transcription.RecordingID,
		&transcription.TranscriptText,
		&transcription.Language,
		&transcription.Confidence,
		&transcription.TranscriptionService,
		&transcription.CreatedAt,
	)
	if err == nil {
		response.Transcription = &transcription

		// Get formats
		rows, err := h.db.Query(`
			SELECT id, transcription_id, format_type, content, llm_service, created_at
			FROM formats WHERE transcription_id = $1
			ORDER BY created_at ASC
		`, transcription.ID)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var format models.Format
				if err := rows.Scan(
					&format.ID,
					&format.TranscriptionID,
					&format.FormatType,
					&format.Content,
					&format.LLMService,
					&format.CreatedAt,
				); err == nil {
					response.Formats = append(response.Formats, format)
				}
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// ListRecordings lists all recordings
func (h *Handler) ListRecordings(w http.ResponseWriter, r *http.Request) {
	rows, err := h.db.Query(`
		SELECT r.id, r.user_id, r.audio_url, r.file_size_bytes, r.duration_seconds, r.created_at, r.updated_at,
		       t.id, t.transcript_text, t.language
		FROM recordings r
		LEFT JOIN transcriptions t ON r.id = t.recording_id
		ORDER BY r.created_at DESC
		LIMIT 50
	`)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var recordings []models.RecordingWithTranscript

	for rows.Next() {
		var rec models.RecordingWithTranscript
		var tID sql.NullString
		var tText sql.NullString
		var tLang sql.NullString

		err := rows.Scan(
			&rec.ID,
			&rec.UserID,
			&rec.AudioURL,
			&rec.FileSizeBytes,
			&rec.DurationSeconds,
			&rec.CreatedAt,
			&rec.UpdatedAt,
			&tID,
			&tText,
			&tLang,
		)
		if err != nil {
			continue
		}

		if tID.Valid {
			tid, _ := uuid.Parse(tID.String)
			rec.Transcription = &models.Transcription{
				ID:             tid,
				RecordingID:    rec.ID,
				TranscriptText: tText.String,
			}
			if tLang.Valid {
				rec.Transcription.Language = &tLang.String
			}
		}

		recordings = append(recordings, rec)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(recordings)
}
