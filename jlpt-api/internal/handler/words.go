package handler

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"jlpt-api/internal/middleware"
	"jlpt-api/internal/service"
)

type WordsHandler struct {
	llmService *service.LLMService
}

func NewWordsHandler(llmService *service.LLMService) *WordsHandler {
	return &WordsHandler{llmService: llmService}
}

func (h *WordsHandler) GetWordDeepDive(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	_ = user // For rate limiting in future

	word := chi.URLParam(r, "word")
	if word == "" {
		http.Error(w, "word required", http.StatusBadRequest)
		return
	}

	levelStr := r.URL.Query().Get("level")
	level := 5
	if levelStr != "" {
		level, _ = strconv.Atoi(levelStr)
	}

	if err := h.llmService.StreamWordAnalysis(r.Context(), w, word, level); err != nil {
		// Error already sent as SSE
		return
	}
}
