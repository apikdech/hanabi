// Package anyllm provides an abstraction for LLM providers with streaming support
package anyllm

import "context"

// Role represents the role of a message sender
type Role string

const (
	RoleSystem    Role = "system"
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

// Message represents a single message in a conversation
type Message struct {
	Role    Role   `json:"role"`
	Content string `json:"content"`
}

// CompletionParams holds parameters for a completion request
type CompletionParams struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	MaxTokens   int       `json:"max_tokens"`
	Temperature float64   `json:"temperature"`
}

// CompletionResponse represents a non-streaming completion response
type CompletionResponse struct {
	Choices []struct {
		Message Message `json:"message"`
	} `json:"choices"`
}

// Provider defines the interface for LLM providers
type Provider interface {
	// CompletionStream returns three channels:
	// - chunks: text chunks from the LLM
	// - errs: any errors that occur during streaming
	// - done: closed when streaming is complete
	CompletionStream(ctx context.Context, params CompletionParams) (chunks <-chan string, errs <-chan error, done <-chan struct{})

	// Completion returns a non-streaming response
	Completion(ctx context.Context, params CompletionParams) (*CompletionResponse, error)
}
