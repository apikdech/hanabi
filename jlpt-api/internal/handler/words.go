package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/jlpt-pwa/jlpt-api/internal/middleware"
	"github.com/jlpt-pwa/jlpt-api/internal/service"
)

type WordsHandler struct {
	llmService *service.LLMService
}

func NewWordsHandler(llmService *service.LLMService) *WordsHandler {
	return &WordsHandler{llmService: llmService}
}

func (h *WordsHandler) GetWordDeepDive(w http.ResponseWriter, r *http.Request) {
	_, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "unauthorized"})
		return
	}

	word := chi.URLParam(r, "word")
	if word == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "word required"})
		return
	}

	levelStr := r.URL.Query().Get("level")
	level := 5
	if levelStr != "" {
		parsedLevel, err := strconv.Atoi(levelStr)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "invalid level"})
			return
		}
		level = parsedLevel
	}

	if err := h.llmService.StreamWordAnalysis(r.Context(), w, word, level); err != nil {
		// Error already sent as SSE
		return
	}
}
