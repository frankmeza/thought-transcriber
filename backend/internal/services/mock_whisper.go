package services

import (
	"fmt"
)

type MockWhisperService struct{}

func NewMockWhisperService() *MockWhisperService {
	return &MockWhisperService{}
}

func (m *MockWhisperService) Transcribe(audioData []byte, filename string) (*WhisperResponse, error) {
	// Return a mock transcription
	return &WhisperResponse{
		Text:     "This is a mock transcription of your audio recording. In a real scenario, this would contain the actual transcribed text from your voice recording. The mock service allows you to test the application without using OpenAI API credits.",
		Language: "en",
		Duration: 5.2,
	}, nil
}

func (m *MockWhisperService) String() string {
	return fmt.Sprintf("MockWhisperService (returns fake transcriptions)")
}
