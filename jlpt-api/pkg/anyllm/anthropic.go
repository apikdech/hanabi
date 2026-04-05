package anyllm

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// AnthropicProvider implements the Provider interface for Anthropic's Claude API
type AnthropicProvider struct {
	apiKey     string
	httpClient *http.Client
}

// NewAnthropicProvider creates a new Anthropic LLM provider
func NewAnthropicProvider(apiKey string) *AnthropicProvider {
	return &AnthropicProvider{
		apiKey: apiKey,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

// anthropicRequest represents the request body for Anthropic API
type anthropicRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	MaxTokens   int       `json:"max_tokens"`
	Temperature float64   `json:"temperature"`
	Stream      bool      `json:"stream"`
}

// anthropicStreamResponse represents a streaming response chunk from Anthropic
type anthropicStreamResponse struct {
	Type  string `json:"type"`
	Delta *struct {
		Text string `json:"text"`
	} `json:"delta,omitempty"`
	ContentBlock *struct {
		Text string `json:"text"`
	} `json:"content_block,omitempty"`
}

// CompletionStream implements the Provider interface
func (p *AnthropicProvider) CompletionStream(ctx context.Context, params CompletionParams) (<-chan string, <-chan error, <-chan struct{}) {
	chunks := make(chan string)
	errs := make(chan error, 1)
	done := make(chan struct{})

	go func() {
		defer close(chunks)
		defer close(errs)
		defer close(done)

		// Build request body
		reqBody := anthropicRequest{
			Model:       params.Model,
			Messages:    params.Messages,
			MaxTokens:   params.MaxTokens,
			Temperature: params.Temperature,
			Stream:      true,
		}

		jsonBody, err := json.Marshal(reqBody)
		if err != nil {
			errs <- fmt.Errorf("failed to marshal request: %w", err)
			return
		}

		// Create HTTP request
		req, err := http.NewRequestWithContext(ctx, "POST", "https://api.anthropic.com/v1/messages", strings.NewReader(string(jsonBody)))
		if err != nil {
			errs <- fmt.Errorf("failed to create request: %w", err)
			return
		}

		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-API-Key", p.apiKey)
		req.Header.Set("anthropic-version", "2023-06-01")

		// Make the request
		resp, err := p.httpClient.Do(req)
		if err != nil {
			errs <- fmt.Errorf("failed to make request: %w", err)
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			errs <- fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
			return
		}

		// Process streaming response
		reader := bufio.NewReader(resp.Body)
		for {
			select {
			case <-ctx.Done():
				errs <- ctx.Err()
				return
			default:
			}

			line, err := reader.ReadString('\n')
			if err != nil {
				if err != io.EOF {
					errs <- fmt.Errorf("failed to read stream: %w", err)
				}
				return
			}

			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}

			// Parse SSE format: data: {...}
			if !strings.HasPrefix(line, "data: ") {
				continue
			}
			data := strings.TrimPrefix(line, "data: ")

			// Check for stream end
			if data == "[DONE]" {
				return
			}

			var streamResp anthropicStreamResponse
			if err := json.Unmarshal([]byte(data), &streamResp); err != nil {
				errs <- fmt.Errorf("failed to decode stream response: %w", err)
				continue
			}

			// Extract text from the response
			if streamResp.Delta != nil && streamResp.Delta.Text != "" {
				chunks <- streamResp.Delta.Text
			} else if streamResp.ContentBlock != nil && streamResp.ContentBlock.Text != "" {
				chunks <- streamResp.ContentBlock.Text
			}
		}
	}()

	return chunks, errs, done
}

// Completion implements non-streaming completion
func (p *AnthropicProvider) Completion(ctx context.Context, params CompletionParams) (*CompletionResponse, error) {
	// Build request body
	reqBody := anthropicRequest{
		Model:       params.Model,
		Messages:    params.Messages,
		MaxTokens:   params.MaxTokens,
		Temperature: params.Temperature,
		Stream:      false,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request
	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.anthropic.com/v1/messages", strings.NewReader(string(jsonBody)))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", p.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	// Make the request
	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	// Read full response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Parse the response - Anthropic returns content in a different format
	var anthropicResp struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(body, &anthropicResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	// Convert to CompletionResponse format
	var content string
	for _, c := range anthropicResp.Content {
		if c.Type == "text" {
			content = c.Text
			break
		}
	}

	return &CompletionResponse{
		Choices: []struct {
			Message Message `json:"message"`
		}{
			{
				Message: Message{
					Role:    RoleAssistant,
					Content: content,
				},
			},
		},
	}, nil
}
