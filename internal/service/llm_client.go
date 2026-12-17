package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"gitee.com/eastsirius/alchemist-arsenal/internal/apperr"
)

const maxLLMResponseBytes = 2 * 1024 * 1024

type llmChatImage struct {
	Mime string
	Data []byte
}

type llmChatRequestOptions struct {
	BaseURL        string
	APIKey         string
	Model          string
	TimeoutSeconds int
	SystemPrompt   string
	UserText       string
	Images         []llmChatImage
	Temperature    float64
	MaxTokens      int
}

type llmContentPart struct {
	Type     string       `json:"type"`
	Text     string       `json:"text,omitempty"`
	ImageURL *llmImageURL `json:"image_url,omitempty"`
}

type llmImageURL struct {
	URL string `json:"url"`
}

type llmChatMessage struct {
	Role    string `json:"role"`
	Content any    `json:"content"`
}

type llmChatRequest struct {
	Model       string           `json:"model"`
	Messages    []llmChatMessage `json:"messages"`
	Temperature float64          `json:"temperature"`
	MaxTokens   int              `json:"max_tokens,omitempty"`
	Stream      bool             `json:"stream"`
}

type llmChatResponse struct {
	Choices []struct {
		Message struct {
			Content json.RawMessage `json:"content"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
}

type llmChatResult struct {
	Content      string
	FinishReason string
}

func llmChatCompletionsURL(baseURL string) string {
	trimmed := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if strings.HasSuffix(trimmed, "/chat/completions") {
		return trimmed
	}
	return trimmed + "/chat/completions"
}

func isLLMTimeoutError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}
	return false
}

func extractLLMContent(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		return strings.TrimSpace(text)
	}
	var parts []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if err := json.Unmarshal(raw, &parts); err == nil {
		var builder strings.Builder
		for _, part := range parts {
			if part.Text != "" {
				builder.WriteString(part.Text)
			}
		}
		return strings.TrimSpace(builder.String())
	}
	return ""
}

func (s *Service) chatCompletion(ctx context.Context, options llmChatRequestOptions) (string, error) {
	result, err := s.chatCompletionResult(ctx, options)
	if err != nil {
		return "", err
	}
	return result.Content, nil
}

func (s *Service) chatCompletionResult(ctx context.Context, options llmChatRequestOptions) (*llmChatResult, error) {
	timeoutSeconds := options.TimeoutSeconds
	if timeoutSeconds <= 0 {
		timeoutSeconds = defaultLLMTimeoutSeconds
	}
	timeout := time.Duration(timeoutSeconds) * time.Second
	requestCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var userContent any = options.UserText
	if len(options.Images) > 0 {
		parts := make([]llmContentPart, 0, len(options.Images)+1)
		parts = append(parts, llmContentPart{Type: "text", Text: options.UserText})
		for _, image := range options.Images {
			encoded := base64.StdEncoding.EncodeToString(image.Data)
			parts = append(parts, llmContentPart{
				Type:     "image_url",
				ImageURL: &llmImageURL{URL: fmt.Sprintf("data:%s;base64,%s", image.Mime, encoded)},
			})
		}
		userContent = parts
	}

	payload := llmChatRequest{
		Model: options.Model,
		Messages: []llmChatMessage{
			{Role: "system", Content: options.SystemPrompt},
			{Role: "user", Content: userContent},
		},
		Temperature: options.Temperature,
		MaxTokens:   options.MaxTokens,
		Stream:      false,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, apperr.LLMRequestFailed
	}

	req, err := http.NewRequestWithContext(
		requestCtx,
		http.MethodPost,
		llmChatCompletionsURL(options.BaseURL),
		bytes.NewReader(body),
	)
	if err != nil {
		return nil, apperr.LLMSettingsInvalid
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+options.APIKey)
	req.Header.Set("User-Agent", "AlchemistArsenal-LLM")

	client := &http.Client{Timeout: timeout}
	resp, err := client.Do(req)
	if err != nil {
		if isLLMTimeoutError(err) {
			return nil, apperr.LLMTimeout
		}
		return nil, apperr.LLMRequestFailed
	}
	defer resp.Body.Close()

	limited := io.LimitReader(resp.Body, maxLLMResponseBytes)
	raw, err := io.ReadAll(limited)
	if err != nil {
		if isLLMTimeoutError(err) {
			return nil, apperr.LLMTimeout
		}
		return nil, apperr.LLMRequestFailed
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, apperr.LLMRequestFailed
	}

	var parsed llmChatResponse
	if err := json.Unmarshal(raw, &parsed); err != nil || len(parsed.Choices) == 0 {
		return nil, apperr.LLMResponseInvalid
	}
	content := extractLLMContent(parsed.Choices[0].Message.Content)
	if content == "" {
		return nil, apperr.LLMResponseInvalid
	}
	return &llmChatResult{
		Content:      content,
		FinishReason: parsed.Choices[0].FinishReason,
	}, nil
}
