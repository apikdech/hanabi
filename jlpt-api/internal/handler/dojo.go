package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/jlpt-pwa/jlpt-api/internal/middleware"
	"github.com/jlpt-pwa/jlpt-api/internal/service"
)

// DojoHandler handles sentence dojo practice
type DojoHandler struct {
	llmService *service.LLMService
}

// NewDojoHandler creates a new dojo handler
func NewDojoHandler(llmService *service.LLMService) *DojoHandler {
	return &DojoHandler{llmService: llmService}
}

type evaluateSentenceRequest struct {
	GrammarPattern string `json:"grammar_pattern"`
	Sentence       string `json:"sentence"`
	Level          int    `json:"level"`
}

// EvaluateSentence evaluates a student's Japanese sentence
func (h *DojoHandler) EvaluateSentence(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	_ = user // For rate limiting (future use)

	var req evaluateSentenceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	if req.Level == 0 {
		req.Level = user.JlptLevel
	}

	params := service.SentenceParams{
		Level:          req.Level,
		GrammarPattern: req.GrammarPattern,
		UserSentence:   req.Sentence,
	}

	if err := h.llmService.StreamSentenceEvaluation(r.Context(), w, params); err != nil {
		// Error already sent via SSE, just log and return
		log.Printf("Sentence evaluation failed: %v", err)
		return
	}
}

// GetGrammarPrompts returns available grammar patterns for dojo practice
func (h *DojoHandler) GetGrammarPrompts(w http.ResponseWriter, r *http.Request) {
	// Return available grammar patterns for dojo practice
	prompts := []map[string]interface{}{
		{"pattern": "〜てもいい", "level": 4, "description": "Permission"},
		{"pattern": "〜なくてもいい", "level": 4, "description": "No obligation"},
		{"pattern": "〜つもり", "level": 4, "description": "Intention"},
		{"pattern": "〜方がいい", "level": 4, "description": "Advice"},
		{"pattern": "〜すぎる", "level": 4, "description": "Too much"},
		{"pattern": "〜やすい/にくい", "level": 4, "description": "Easy/difficult"},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"prompts": prompts,
	})
}
