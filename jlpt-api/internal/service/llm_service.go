package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jlpt-pwa/jlpt-api/pkg/anyllm"
	"github.com/redis/go-redis/v9"
)

type LLMService struct {
	apiKey   string
	provider anyllm.Provider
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

func NewLLMService(apiKey string, redis *redis.Client) *LLMService {
	return &LLMService{
		apiKey:   apiKey,
		provider: anyllm.NewAnthropicProvider(apiKey),
		redis:    redis,
		prompts:  NewPrompts(),
		cacheTTL: 7 * 24 * time.Hour,
	}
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

// StreamExplanation streams an answer explanation as Server-Sent Events (Phase 1)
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
	flusher, ok := w.(http.Flusher)
	if !ok {
		return fmt.Errorf("response writer does not support flushing")
	}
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

// StreamWordAnalysis streams a word analysis as Server-Sent Events (Phase 2)
func (s *LLMService) StreamWordAnalysis(
	ctx context.Context,
	w http.ResponseWriter,
	word string,
	level int,
) error {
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

	// For Phase 2, return a mock response for now
	flusher, ok := w.(http.Flusher)
	if !ok {
		return fmt.Errorf("response writer does not support flushing")
	}
	mockResponse := fmt.Sprintf(`{"word":"%s","reading":"placeholder","meaning":"placeholder meaning","nuance":"placeholder nuance","synonyms":[],"antonyms":[],"examples":[],"common_mistakes":"none","jlpt_note":"N%d level"}`, word, level)

	fmt.Fprintf(w, "data: %s\n\n", mockResponse)
	flusher.Flush()

	fmt.Fprintf(w, "event: done\ndata: [DONE]\n\n")
	flusher.Flush()

	// Cache the response
	s.redis.Set(ctx, cacheKey, mockResponse, s.cacheTTL)
	return nil
}

// StreamStudyPlan streams a study plan as Server-Sent Events (Phase 2)
func (s *LLMService) StreamStudyPlan(
	ctx context.Context,
	w http.ResponseWriter,
	params PlanParams,
) error {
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

	// For Phase 2, return a mock response for now
	flusher, ok := w.(http.Flusher)
	if !ok {
		return fmt.Errorf("response writer does not support flushing")
	}
	mockResponse := `{"overview":"Study plan overview","weekly_themes":[],"exam_week_strategy":"Review all materials"}`

	fmt.Fprintf(w, "data: %s\n\n", mockResponse)
	flusher.Flush()

	fmt.Fprintf(w, "event: done\ndata: [DONE]\n\n")
	flusher.Flush()

	// Cache for 7 days if non-empty
	s.redis.Set(ctx, cacheKey, mockResponse, 7*24*time.Hour)
	return nil
}

// StreamSentenceEvaluation streams a sentence evaluation as Server-Sent Events (Phase 3)
func (s *LLMService) StreamSentenceEvaluation(
	ctx context.Context,
	w http.ResponseWriter,
	params SentenceParams,
) error {
	systemPrompt := "You are a supportive JLPT tutor. Evaluate sentences fairly and encouragingly."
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
		Model: "claude-sonnet-4-5-20251022",
		Messages: []anyllm.Message{
			{Role: anyllm.RoleSystem, Content: systemPrompt},
			{Role: anyllm.RoleUser, Content: userPrompt},
		},
		MaxTokens:   300,
		Temperature: 0.4,
	}

	// Call the LLM provider
	chunks, errs, done := s.provider.CompletionStream(ctx, completionParams)

	// Stream chunks to the response
	var buf strings.Builder
streamLoop:
	for {
		select {
		case chunk, ok := <-chunks:
			if !ok {
				break streamLoop
			}
			buf.WriteString(chunk)
			fmt.Fprintf(w, "data: %s\n\n", chunk)
			flusher.Flush()

		case err := <-errs:
			if err != nil {
				fmt.Fprintf(w, "event: error\ndata: %s\n\n", err.Error())
				flusher.Flush()
				return err
			}

		case <-done:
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
