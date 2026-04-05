package service

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"jlpt-api/redis"
)

// WordAnalysisResult represents the detailed analysis of a Japanese word
type WordAnalysisResult struct {
	Word           string    `json:"word"`
	Reading        string    `json:"reading"`
	Meaning        string    `json:"meaning"`
	Nuance         string    `json:"nuance"`
	Synonyms       []Synonym `json:"synonyms"`
	Antonyms       []Antonym `json:"antonyms"`
	Examples       []Example `json:"examples"`
	CommonMistakes string    `json:"common_mistakes"`
	JlptNote       string    `json:"jlpt_note"`
}

// Synonym represents a synonym with its reading and difference from the main word
type Synonym struct {
	Word       string `json:"word"`
	Reading    string `json:"reading"`
	Difference string `json:"difference"`
}

// Antonym represents an antonym with its reading
type Antonym struct {
	Word    string `json:"word"`
	Reading string `json:"reading"`
}

// Example represents a usage example with Japanese, English, and level
type Example struct {
	Jp    string `json:"jp"`
	En    string `json:"en"`
	Level string `json:"level"`
}

// LLMProvider defines the interface for LLM providers
type LLMProvider interface {
	CompletionStream(ctx context.Context, params CompletionParams) (chan CompletionChunk, chan error)
}

// CompletionParams represents parameters for a completion request
type CompletionParams struct {
	Model       string
	Messages    []Message
	MaxTokens   int
	Temperature *float32
}

// Message represents a message in the conversation
type Message struct {
	Role    string
	Content string
}

// CompletionChunk represents a chunk of a streaming completion
type CompletionChunk struct {
	Choices []struct {
		Delta struct {
			Content string
		}
	}
}

// LLMService handles LLM interactions with caching
type LLMService struct {
	prompts  *PromptTemplates
	redis    *redis.Client
	provider LLMProvider
}

// NewLLMService creates a new LLM service
func NewLLMService(redisClient *redis.Client, provider LLMProvider) *LLMService {
	return &LLMService{
		prompts:  NewPromptTemplates(),
		redis:    redisClient,
		provider: provider,
	}
}

// ptr returns a pointer to the given float32 value
func ptr(f float32) *float32 {
	return &f
}

// buildCacheKey creates a cache key for the given prompt type and content
func (s *LLMService) buildCacheKey(promptType, content string) string {
	return fmt.Sprintf("llm:%s:%x", promptType, hashString(content))
}

// hashString creates a simple hash of a string (placeholder implementation)
func hashString(s string) string {
	// Simple hash for demonstration - in production, use proper hashing
	var h uint64
	for i, c := range s {
		h = h*31 + uint64(c) + uint64(i)
	}
	return fmt.Sprintf("%016x", h)
}

// streamCachedResponse streams a cached response as SSE
func (s *LLMService) streamCachedResponse(w http.ResponseWriter, cached string) error {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		return fmt.Errorf("streaming not supported")
	}

	// Stream the cached content
	fmt.Fprintf(w, "data: %s\n\n", cached)
	flusher.Flush()

	fmt.Fprintf(w, "event: done\ndata: [DONE]\n\n")
	flusher.Flush()

	return nil
}

// StreamWordAnalysis streams a word analysis as Server-Sent Events
func (s *LLMService) StreamWordAnalysis(
	ctx context.Context,
	w http.ResponseWriter,
	word string,
	level int,
) error {
	systemPrompt := "You are a Japanese language expert. Provide detailed word analysis in structured JSON format."
	userPrompt := s.prompts.WordAnalysis(word, level)

	cacheKey := s.buildCacheKey("word_dive", userPrompt)

	// Check cache
	if cached, err := s.redis.Get(ctx, cacheKey).Result(); err == nil && cached != "" {
		return s.streamCachedResponse(w, cached)
	}

	// Set SSE headers
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	var buf strings.Builder
	flusher, ok := w.(http.Flusher)
	if !ok {
		return fmt.Errorf("streaming not supported")
	}

	// Stream from LLM if provider is available
	if s.provider != nil {
		chunks, errs := s.provider.CompletionStream(ctx, CompletionParams{
			Model: "claude-sonnet-4-5-20251022",
			Messages: []Message{
				{Role: "system", Content: systemPrompt},
				{Role: "user", Content: userPrompt},
			},
			MaxTokens:   600,
			Temperature: ptr(0.3),
		})

		for chunk := range chunks {
			if len(chunk.Choices) > 0 {
				text := chunk.Choices[0].Delta.Content
				buf.WriteString(text)
				fmt.Fprintf(w, "data: %s\n\n", text)
				flusher.Flush()
			}
		}

		if err := <-errs; err != nil {
			fmt.Fprintf(w, "event: error\ndata: %s\n\n", err.Error())
			flusher.Flush()
			return err
		}
	}

	fmt.Fprintf(w, "event: done\ndata: [DONE]\n\n")
	flusher.Flush()

	// Only cache non-empty responses
	if buf.String() != "" {
		// Cache for 30 days
		if err := s.redis.Set(ctx, cacheKey, buf.String(), 30*24*time.Hour); err != nil {
			// Log cache write failure but don't fail the request
			fmt.Printf("failed to cache LLM response: %v\n", err)
		}
	}
	return nil
}

// StreamStudyPlan streams a study plan as Server-Sent Events
func (s *LLMService) StreamStudyPlan(
	ctx context.Context,
	w http.ResponseWriter,
	params PlanParams,
) error {
	systemPrompt := "You are an expert JLPT study planner. Create detailed, actionable study plans."
	userPrompt := s.prompts.GenerateStudyPlan(params)

	cacheKey := s.buildCacheKey("study_plan", userPrompt)

	// Check cache
	if cached, err := s.redis.Get(ctx, cacheKey).Result(); err == nil {
		return s.streamCachedResponse(w, cached)
	}

	// Set SSE headers
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	var buf strings.Builder
	flusher, ok := w.(http.Flusher)
	if !ok {
		return fmt.Errorf("streaming not supported")
	}

	// Stream from LLM if provider is available
	if s.provider != nil {
		chunks, errs := s.provider.CompletionStream(ctx, CompletionParams{
			Model: "claude-sonnet-4-5-20251022",
			Messages: []Message{
				{Role: "system", Content: systemPrompt},
				{Role: "user", Content: userPrompt},
			},
			MaxTokens:   2000,
			Temperature: ptr(0.5),
		})

		for chunk := range chunks {
			if len(chunk.Choices) > 0 {
				text := chunk.Choices[0].Delta.Content
				buf.WriteString(text)
				fmt.Fprintf(w, "data: %s\n\n", text)
				flusher.Flush()
			}
		}

		if err := <-errs; err != nil {
			fmt.Fprintf(w, "event: error\ndata: %s\n\n", err.Error())
			flusher.Flush()
			return err
		}
	}

	fmt.Fprintf(w, "event: done\ndata: [DONE]\n\n")
	flusher.Flush()

	// Cache for 7 days if non-empty
	if buf.String() != "" {
		if err := s.redis.Set(ctx, cacheKey, buf.String(), 7*24*time.Hour); err != nil {
			fmt.Printf("failed to cache study plan: %v\n", err)
		}
	}
	return nil
}
