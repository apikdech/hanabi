package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

type LLMService struct {
	apiKey   string
	redis    *redis.Client
	prompts  *PromptTemplates
	cacheTTL time.Duration
}

func NewLLMService(apiKey string, redis *redis.Client) *LLMService {
	return &LLMService{
		apiKey:   apiKey,
		redis:    redis,
		prompts:  NewPrompts(),
		cacheTTL: 7 * 24 * time.Hour,
	}
}

func (s *LLMService) buildCacheKey(feature, prompt string) string {
	hash := sha256.Sum256([]byte(prompt))
	return fmt.Sprintf("llm:%s:%s", feature, hex.EncodeToString(hash[:]))
}

func (s *LLMService) StreamExplanation(ctx context.Context, w http.ResponseWriter, params ExplainParams) error {
	_ = s.prompts.ExplainerSystemPrompt()
	userPrompt := s.prompts.ExplainAnswer(params)
	cacheKey := s.buildCacheKey("explainer", userPrompt)

	// Check cache
	if cached, err := s.redis.Get(ctx, cacheKey).Result(); err == nil {
		return s.streamCachedResponse(w, cached)
	}

	// Set SSE headers
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	// For Phase 1, simulate streaming with a simple response
	// In production, this would call Anthropic API
	flusher := w.(http.Flusher)
	response := "This is a placeholder explanation. The student chose incorrectly because this grammar pattern requires は as the topic marker, not が which marks the subject."

	chunks := strings.Split(response, " ")
	var buf strings.Builder
	for _, chunk := range chunks {
		buf.WriteString(chunk + " ")
		fmt.Fprintf(w, "data: %s\n\n", chunk+" ")
		flusher.Flush()
		time.Sleep(50 * time.Millisecond) // Simulate streaming delay
	}

	fmt.Fprintf(w, "event: done\ndata: [DONE]\n\n")
	flusher.Flush()

	s.redis.Set(ctx, cacheKey, buf.String(), s.cacheTTL)
	return nil
}

func (s *LLMService) streamCachedResponse(w http.ResponseWriter, cached string) error {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher := w.(http.Flusher)
	fmt.Fprintf(w, "data: %s\n\n", cached)
	flusher.Flush()
	fmt.Fprintf(w, "event: done\ndata: [DONE]\n\n")
	flusher.Flush()
	return nil
}
