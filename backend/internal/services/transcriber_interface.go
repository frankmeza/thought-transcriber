package services

import "os"

type Transcriber interface {
	Transcribe(audioData []byte, filename string) (*WhisperResponse, error)
}

// GetTranscriber returns mock transcriber if USE_MOCK_TRANSCRIPTION=true, otherwise real Whisper
func GetTranscriber() Transcriber {
	useMock := os.Getenv("USE_MOCK_TRANSCRIPTION")

	// Use mock if explicitly enabled
	if useMock == "true" {
		return NewMockWhisperService()
	}

	apiKey := os.Getenv("OPENAI_API_KEY")

	// Use mock if key is missing or looks like a placeholder
	if apiKey == "" || apiKey == "sk-..." {
		return NewMockWhisperService()
	}

	// Return real Whisper service
	return NewWhisperService()
}
