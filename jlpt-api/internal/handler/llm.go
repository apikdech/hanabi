package handler

import (
	"net/http"

	appmiddleware "github.com/jlpt-pwa/jlpt-api/internal/middleware"
	"github.com/jlpt-pwa/jlpt-api/internal/service"
)

type LLMHandler struct {
	llmService *service.LLMService
}

func NewLLMHandler(llmService *service.LLMService) *LLMHandler {
	return &LLMHandler{llmService: llmService}
}

func (h *LLMHandler) ExplainAnswer(w http.ResponseWriter, r *http.Request) {
	user, ok := appmiddleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	_ = user

	answerID := r.URL.Query().Get("answer_id")
	if answerID == "" {
		http.Error(w, "answer_id required", http.StatusBadRequest)
		return
	}

	// Mock params for Phase 1
	params := service.ExplainParams{
		Stem:                  "What does 「りんご」 mean?",
		ChosenText:            "Orange",
		ChosenIdx:             1,
		CorrectText:           "Apple",
		CorrectIdx:            0,
		GrammarOrVocabContext: "Basic N5 vocabulary",
		Level:                 5,
	}

	if err := h.llmService.StreamExplanation(r.Context(), w, params); err != nil {
		return
	}
}
