package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jlpt-pwa/jlpt-api/pkg/anyllm"
	"github.com/redis/go-redis/v9"
)

type LLMService struct {
	provider anyllm.Provider
	model    string
	redis    *redis.Client
	prompts  *PromptTemplates
	cacheTTL time.Duration
}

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

type Synonym struct {
	Word       string `json:"word"`
	Reading    string `json:"reading"`
	Difference string `json:"difference"`
}

type Antonym struct {
	Word    string `json:"word"`
	Reading string `json:"reading"`
}

type Example struct {
	Jp    string `json:"jp"`
	En    string `json:"en"`
	Level string `json:"level"`
}

// SentenceEvaluation holds the result of evaluating a Japanese sentence (Phase 3)
type SentenceEvaluation struct {
	Score                  int     `json:"score"`
	IsGrammaticallyCorrect bool    `json:"is_grammatically_correct"`
	GrammarFeedback        string  `json:"grammar_feedback"`
	NaturalnessFeedback    string  `json:"naturalness_feedback"`
	CorrectedSentence      *string `json:"corrected_sentence"`
	Encouragement          string  `json:"encouragement"`
}

// LLMConfig holds configuration for the LLM service
type LLMConfig struct {
	Provider string
	Model    string
	APIKey   string
	BaseURL  string
}

// Helper functions for pointer conversion
func intPtr(i int) *int {
	return &i
}

func float64Ptr(f float64) *float64 {
	return &f
}

func NewLLMService(cfg LLMConfig, redis *redis.Client) (*LLMService, error) {
	provider, err := anyllm.NewProvider(anyllm.ProviderConfig{
		Provider: cfg.Provider,
		Model:    cfg.Model,
		APIKey:   cfg.APIKey,
		BaseURL:  cfg.BaseURL,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create LLM provider: %w", err)
	}

	return &LLMService{
		provider: provider,
		model:    cfg.Model,
		redis:    redis,
		prompts:  NewPrompts(),
		cacheTTL: 7 * 24 * time.Hour,
	}, nil
}

func (s *LLMService) buildCacheKey(feature, prompt string) string {
	hash := sha256.Sum256([]byte(prompt))
	return fmt.Sprintf("llm:%s:%s", feature, hex.EncodeToString(hash[:]))
}

func (s *LLMService) streamCachedResponse(w http.ResponseWriter, cached string) error {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		return fmt.Errorf("response writer does not support flushing")
	}
	fmt.Fprintf(w, "data: %s\n\n", cached)
	flusher.Flush()
	fmt.Fprintf(w, "event: done\ndata: [DONE]\n\n")
	flusher.Flush()
	return nil
}

// getModel returns the model to use, falling back to a default if not configured
func (s *LLMService) getModel(defaultModel string) string {
	if s.model != "" {
		return s.model
	}
	return defaultModel
}

// StreamExplanation streams an answer explanation as Server-Sent Events (Phase 1)
func (s *LLMService) StreamExplanation(ctx context.Context, w http.ResponseWriter, params ExplainParams) error {
	systemPrompt := s.prompts.ExplainerSystemPrompt()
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

	flusher, ok := w.(http.Flusher)
	if !ok {
		return fmt.Errorf("response writer does not support flushing")
	}

	// Build completion params
	completionParams := anyllm.CompletionParams{
		Model: s.getModel("claude-sonnet-4-20250514"),
		Messages: []anyllm.Message{
			{Role: anyllm.RoleSystem, Content: systemPrompt},
			{Role: anyllm.RoleUser, Content: userPrompt},
		},
		MaxTokens:   intPtr(500),
		Temperature: float64Ptr(0.7),
	}

	// Call the LLM provider
	chunks, errs := s.provider.CompletionStream(ctx, completionParams)

	// Stream chunks to the response
	var buf strings.Builder
streamLoop:
	for {
		select {
		case chunk, ok := <-chunks:
			if !ok {
				break streamLoop
			}
			// Extract text from chunk
			if len(chunk.Choices) > 0 {
				text := chunk.Choices[0].Delta.Content
				if text != "" {
					buf.WriteString(text)
					fmt.Fprintf(w, "data: %s\n\n", text)
					flusher.Flush()
				}
			}

		case err := <-errs:
			if err != nil {
				fmt.Fprintf(w, "event: error\ndata: %s\n\n", err.Error())
				flusher.Flush()
				return err
			}
			break streamLoop

		case <-ctx.Done():
			return ctx.Err()
		}
	}

	// Signal completion
	fmt.Fprintf(w, "event: done\ndata: [DONE]\n\n")
	flusher.Flush()

	// Cache the response
	s.redis.Set(ctx, cacheKey, buf.String(), s.cacheTTL)
	return nil
}

// StreamWordAnalysis streams a word analysis as Server-Sent Events (Phase 2)
func (s *LLMService) StreamWordAnalysis(
	ctx context.Context,
	w http.ResponseWriter,
	word string,
	level int,
) error {
	systemPrompt := "You are a Japanese language expert. Provide detailed word analysis in JSON format."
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

	flusher, ok := w.(http.Flusher)
	if !ok {
		return fmt.Errorf("response writer does not support flushing")
	}

	// Build completion params
	completionParams := anyllm.CompletionParams{
		Model: s.getModel("claude-sonnet-4-20250514"),
		Messages: []anyllm.Message{
			{Role: anyllm.RoleSystem, Content: systemPrompt},
			{Role: anyllm.RoleUser, Content: userPrompt},
		},
		MaxTokens:   intPtr(800),
		Temperature: float64Ptr(0.5),
	}

	// Call the LLM provider
	chunks, errs := s.provider.CompletionStream(ctx, completionParams)

	// Stream chunks to the response
	var buf strings.Builder
streamLoop:
	for {
		select {
		case chunk, ok := <-chunks:
			if !ok {
				break streamLoop
			}
			// Extract text from chunk
			if len(chunk.Choices) > 0 {
				text := chunk.Choices[0].Delta.Content
				if text != "" {
					buf.WriteString(text)
					fmt.Fprintf(w, "data: %s\n\n", text)
					flusher.Flush()
				}
			}

		case err := <-errs:
			if err != nil {
				fmt.Fprintf(w, "event: error\ndata: %s\n\n", err.Error())
				flusher.Flush()
				return err
			}
			break streamLoop

		case <-ctx.Done():
			return ctx.Err()
		}
	}

	// Signal completion
	fmt.Fprintf(w, "event: done\ndata: [DONE]\n\n")
	flusher.Flush()

	// Cache the response
	s.redis.Set(ctx, cacheKey, buf.String(), s.cacheTTL)
	return nil
}

// StreamStudyPlan streams a study plan as Server-Sent Events (Phase 2)
func (s *LLMService) StreamStudyPlan(
	ctx context.Context,
	w http.ResponseWriter,
	params PlanParams,
) error {
	systemPrompt := "You are a JLPT study plan expert. Generate structured study plans in JSON format."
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

	flusher, ok := w.(http.Flusher)
	if !ok {
		return fmt.Errorf("response writer does not support flushing")
	}

	// Build completion params
	completionParams := anyllm.CompletionParams{
		Model: s.getModel("claude-sonnet-4-20250514"),
		Messages: []anyllm.Message{
			{Role: anyllm.RoleSystem, Content: systemPrompt},
			{Role: anyllm.RoleUser, Content: userPrompt},
		},
		MaxTokens:   intPtr(1000),
		Temperature: float64Ptr(0.7),
	}

	// Call the LLM provider
	chunks, errs := s.provider.CompletionStream(ctx, completionParams)

	// Stream chunks to the response
	var buf strings.Builder
streamLoop:
	for {
		select {
		case chunk, ok := <-chunks:
			if !ok {
				break streamLoop
			}
			// Extract text from chunk
			if len(chunk.Choices) > 0 {
				text := chunk.Choices[0].Delta.Content
				if text != "" {
					buf.WriteString(text)
					fmt.Fprintf(w, "data: %s\n\n", text)
					flusher.Flush()
				}
			}

		case err := <-errs:
			if err != nil {
				fmt.Fprintf(w, "event: error\ndata: %s\n\n", err.Error())
				flusher.Flush()
				return err
			}
			break streamLoop

		case <-ctx.Done():
			return ctx.Err()
		}
	}

	// Signal completion
	fmt.Fprintf(w, "event: done\ndata: [DONE]\n\n")
	flusher.Flush()

	// Cache for 7 days if non-empty
	s.redis.Set(ctx, cacheKey, buf.String(), 7*24*time.Hour)
	return nil
}

// StreamSentenceEvaluation streams a sentence evaluation as Server-Sent Events (Phase 3)
func (s *LLMService) StreamSentenceEvaluation(
	ctx context.Context,
	w http.ResponseWriter,
	params SentenceParams,
) error {
	systemPrompt := "You are a supportive JLPT tutor. Evaluate sentences fairly and encouragingly. Return JSON format."
	userPrompt := s.prompts.EvaluateSentence(params)

	// No cache for evaluations (unique each time)

	// Set SSE headers
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		return fmt.Errorf("response writer does not support flushing")
	}

	// Build completion params
	completionParams := anyllm.CompletionParams{
		Model: s.getModel("claude-sonnet-4-20250514"),
		Messages: []anyllm.Message{
			{Role: anyllm.RoleSystem, Content: systemPrompt},
			{Role: anyllm.RoleUser, Content: userPrompt},
		},
		MaxTokens:   intPtr(500),
		Temperature: float64Ptr(0.4),
	}

	// Call the LLM provider
	chunks, errs := s.provider.CompletionStream(ctx, completionParams)

	// Stream chunks to the response
	var buf strings.Builder
streamLoop:
	for {
		select {
		case chunk, ok := <-chunks:
			if !ok {
				break streamLoop
			}
			// Extract text from chunk
			if len(chunk.Choices) > 0 {
				text := chunk.Choices[0].Delta.Content
				if text != "" {
					buf.WriteString(text)
					fmt.Fprintf(w, "data: %s\n\n", text)
					flusher.Flush()
				}
			}

		case err := <-errs:
			if err != nil {
				fmt.Fprintf(w, "event: error\ndata: %s\n\n", err.Error())
				flusher.Flush()
				return err
			}
			break streamLoop

		case <-ctx.Done():
			return ctx.Err()
		}
	}

	// Signal completion
	fmt.Fprintf(w, "event: done\ndata: [DONE]\n\n")
	flusher.Flush()

	return nil
}

// ListeningScript types for Phase 3 listening exercises
type ListeningScript struct {
	Setting          string           `json:"setting"`
	Speakers         []Speaker        `json:"speakers"`
	Lines            []Line           `json:"lines"`
	Question         Question         `json:"question"`
	VocabHighlights  []VocabHighlight `json:"vocab_highlights"`
	GrammarInContext []GrammarContext `json:"grammar_in_context"`
}

type Speaker struct {
	ID     string `json:"id"`
	Role   string `json:"role"`
	Gender string `json:"gender"`
	Age    string `json:"age"`
}

type Line struct {
	Speaker string `json:"speaker"`
	Jp      string `json:"jp"`
	En      string `json:"en"`
	Notes   string `json:"notes"`
}

type Question struct {
	Jp      string   `json:"jp"`
	En      string   `json:"en"`
	Options []Option `json:"options"`
}

type Option struct {
	Text      string `json:"text"`
	IsCorrect bool   `json:"is_correct"`
}

type VocabHighlight struct {
	Word    string `json:"word"`
	Reading string `json:"reading"`
	Meaning string `json:"meaning"`
}

type GrammarContext struct {
	Pattern     string `json:"pattern"`
	LineIndex   int    `json:"line_index"`
	Explanation string `json:"explanation"`
}

func (s *LLMService) GenerateListeningScript(
	ctx context.Context,
	params ListeningParams,
) (*ListeningScript, error) {
	systemPrompt := "You are an expert JLPT listening exercise creator. Generate realistic dialogues with natural Japanese. Return JSON format."
	userPrompt := s.prompts.GenerateListeningScript(params)

	cacheKey := s.buildCacheKey("listening", userPrompt)

	// Check cache
	if cached, err := s.redis.Get(ctx, cacheKey).Result(); err == nil {
		var script ListeningScript
		if err := json.Unmarshal([]byte(cached), &script); err == nil {
			return &script, nil
		}
	}

	// Non-streaming for batch generation
	completionParams := anyllm.CompletionParams{
		Model: s.getModel("gpt-4o-mini"),
		Messages: []anyllm.Message{
			{Role: anyllm.RoleSystem, Content: systemPrompt},
			{Role: anyllm.RoleUser, Content: userPrompt},
		},
		MaxTokens:   intPtr(1000),
		Temperature: float64Ptr(0.7),
	}

	resp, err := s.provider.Completion(ctx, completionParams)
	if err != nil {
		return nil, err
	}

	content := resp.Choices[0].Message.ContentString()

	// Parse JSON
	var script ListeningScript
	if err := json.Unmarshal([]byte(content), &script); err != nil {
		return nil, fmt.Errorf("failed to parse script: %w", err)
	}

	// Cache for 30 days
	s.redis.Set(ctx, cacheKey, content, 30*24*time.Hour)

	return &script, nil
}
