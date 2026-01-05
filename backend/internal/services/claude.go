package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/frankmeza/thought-transcriber/internal/models"
)

type ClaudeService struct {
	apiKey string
	client *http.Client
}

type claudeRequest struct {
	Model     string          `json:"model"`
	MaxTokens int             `json:"max_tokens"`
	Messages  []claudeMessage `json:"messages"`
}

type claudeMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type claudeResponse struct {
	Content []struct {
		Text string `json:"text"`
	} `json:"content"`
}

func NewClaudeService() *ClaudeService {
	return &ClaudeService{
		apiKey: os.Getenv("ANTHROPIC_API_KEY"),
		client: &http.Client{},
	}
}

func (c *ClaudeService) GenerateFormat(transcriptText string, formatType string) (string, error) {
	if c.apiKey == "" {
		return "", fmt.Errorf("ANTHROPIC_API_KEY environment variable is not set")
	}

	prompt := c.buildPrompt(transcriptText, formatType)

	reqBody := claudeRequest{
		Model:     "claude-3-5-haiku-20241022",
		MaxTokens: c.getMaxTokens(formatType),
		Messages: []claudeMessage{
			{
				Role:    "user",
				Content: prompt,
			},
		},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", "https://api.anthropic.com/v1/messages", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", c.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := c.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("claude API returned status %d: %s", resp.StatusCode, string(respBody))
	}

	var result claudeResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	if len(result.Content) == 0 {
		return "", fmt.Errorf("no content in Claude response")
	}

	return result.Content[0].Text, nil
}

func (c *ClaudeService) buildPrompt(text string, formatType string) string {
	prompts := map[string]string{
		models.FormatBulletPoints: `Convert the following thought/transcript into a clear bullet point summary. Focus on key ideas and insights. Keep it concise and well-organized.

Transcript: %s

Provide only the bullet points, no additional commentary.`,

		models.FormatTweet: `Convert the following thought/transcript into an engaging tweet (max 280 characters). Make it punchy and shareable.

Transcript: %s

Provide only the tweet text, no additional commentary.`,

		models.FormatHaiku: `Convert the following thought/transcript into a haiku (5-7-5 syllable pattern). Capture the essence poetically.

Transcript: %s

Provide only the haiku, no additional commentary.`,

		models.FormatLimerick: `Convert the following thought/transcript into a limerick (AABBA rhyme scheme). Make it clever and humorous.

Transcript: %s

Provide only the limerick, no additional commentary.`,

		models.FormatOnionHeadline: `Convert the following thought/transcript into a satirical headline in the style of The Onion. Make it witty and absurd.

Transcript: %s

Provide only the headline, no additional commentary.`,

		models.FormatEssay: `Convert the following thought/transcript into a five-paragraph persuasive essay. Include:
1. Introduction with thesis
2. Three body paragraphs with supporting arguments
3. Conclusion

Transcript: %s

Provide the complete essay.`,
	}

	template, exists := prompts[formatType]
	if !exists {
		template = "Process this text: %s"
	}

	return fmt.Sprintf(template, text)
}

func (c *ClaudeService) getMaxTokens(formatType string) int {
	switch formatType {
	case models.FormatEssay:
		return 2000
	case models.FormatBulletPoints:
		return 500
	case models.FormatTweet:
		return 100
	case models.FormatHaiku, models.FormatLimerick, models.FormatOnionHeadline:
		return 200
	default:
		return 500
	}
}
