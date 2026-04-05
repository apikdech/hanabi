// Package anyllm provides a unified interface for LLM providers using mozilla-ai/any-llm-go
package anyllm

import (
	"context"
	"fmt"
	"strings"

	anyllm "github.com/mozilla-ai/any-llm-go"
	"github.com/mozilla-ai/any-llm-go/providers"
	"github.com/mozilla-ai/any-llm-go/providers/anthropic"
	"github.com/mozilla-ai/any-llm-go/providers/deepseek"
	"github.com/mozilla-ai/any-llm-go/providers/gemini"
	"github.com/mozilla-ai/any-llm-go/providers/groq"
	"github.com/mozilla-ai/any-llm-go/providers/mistral"
	"github.com/mozilla-ai/any-llm-go/providers/ollama"
	"github.com/mozilla-ai/any-llm-go/providers/openai"
)

// Re-export types from the providers package for convenience

const (
	RoleSystem    = providers.RoleSystem
	RoleUser      = providers.RoleUser
	RoleAssistant = providers.RoleAssistant
)

// Message represents a single message in a conversation
type Message = providers.Message

// CompletionParams holds parameters for a completion request
type CompletionParams = providers.CompletionParams

// ChatCompletion represents a non-streaming completion response
type ChatCompletion = providers.ChatCompletion

// ChatCompletionChunk represents a streaming chunk
type ChatCompletionChunk = providers.ChatCompletionChunk

// Provider defines the interface for LLM providers
type Provider interface {
	// CompletionStream returns two channels:
	// - chunks: response chunks from the LLM
	// - errs: any errors that occur during streaming
	CompletionStream(ctx context.Context, params CompletionParams) (chunks <-chan providers.ChatCompletionChunk, errs <-chan error)

	// Completion returns a non-streaming response
	Completion(ctx context.Context, params CompletionParams) (*providers.ChatCompletion, error)
}

// ProviderConfig holds configuration for creating a provider
type ProviderConfig struct {
	Provider string
	Model    string
	APIKey   string
	BaseURL  string
}

// NewProvider creates a new LLM provider based on the configuration
func NewProvider(cfg ProviderConfig) (Provider, error) {
	// Use legacy ANTHROPIC_API_KEY if LLM_API_KEY is not set
	apiKey := cfg.APIKey

	switch strings.ToLower(cfg.Provider) {
	case "anthropic":
		opts := []anyllm.Option{}
		if apiKey != "" {
			opts = append(opts, anyllm.WithAPIKey(apiKey))
		}
		if cfg.BaseURL != "" {
			opts = append(opts, anyllm.WithBaseURL(cfg.BaseURL))
		}
		return anthropic.New(opts...)

	case "openai":
		opts := []anyllm.Option{}
		if apiKey != "" {
			opts = append(opts, anyllm.WithAPIKey(apiKey))
		}
		if cfg.BaseURL != "" {
			opts = append(opts, anyllm.WithBaseURL(cfg.BaseURL))
		}
		return openai.New(opts...)

	case "deepseek":
		opts := []anyllm.Option{}
		if apiKey != "" {
			opts = append(opts, anyllm.WithAPIKey(apiKey))
		}
		if cfg.BaseURL != "" {
			opts = append(opts, anyllm.WithBaseURL(cfg.BaseURL))
		}
		return deepseek.New(opts...)

	case "mistral":
		opts := []anyllm.Option{}
		if apiKey != "" {
			opts = append(opts, anyllm.WithAPIKey(apiKey))
		}
		if cfg.BaseURL != "" {
			opts = append(opts, anyllm.WithBaseURL(cfg.BaseURL))
		}
		return mistral.New(opts...)

	case "groq":
		opts := []anyllm.Option{}
		if apiKey != "" {
			opts = append(opts, anyllm.WithAPIKey(apiKey))
		}
		if cfg.BaseURL != "" {
			opts = append(opts, anyllm.WithBaseURL(cfg.BaseURL))
		}
		return groq.New(opts...)

	case "gemini":
		opts := []anyllm.Option{}
		if apiKey != "" {
			opts = append(opts, anyllm.WithAPIKey(apiKey))
		}
		if cfg.BaseURL != "" {
			opts = append(opts, anyllm.WithBaseURL(cfg.BaseURL))
		}
		return gemini.New(opts...)

	case "ollama":
		opts := []anyllm.Option{}
		if cfg.BaseURL != "" {
			opts = append(opts, anyllm.WithBaseURL(cfg.BaseURL))
		}
		return ollama.New(opts...)

	default:
		return nil, fmt.Errorf("unsupported LLM provider: %s", cfg.Provider)
	}
}

// WithModel returns a copy of CompletionParams with the model set
func WithModel(params CompletionParams, model string) CompletionParams {
	if model != "" {
		params.Model = model
	}
	return params
}
