package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"jlpt-api/internal/db/generated"
	"jlpt-api/internal/middleware"
)

type QuizHandler struct {
	quizService QuizServiceInterface
}

type QuizServiceInterface interface {
	SelectNextQuestion(ctx context.Context, userID string, level int, mode string) (*generated.Question, error)
}

func NewQuizHandler(quizService QuizServiceInterface) *QuizHandler {
	return &QuizHandler{
		quizService: quizService,
	}
}

func (h *QuizHandler) GetNextQuestion(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	levelStr := r.URL.Query().Get("level")
	level, err := strconv.Atoi(levelStr)
	if err != nil {
		level = user.JlptLevel
	}

	mode := r.URL.Query().Get("mode")
	if mode == "" {
		mode = "sequential" // default
	}

	// Validate mode
	validModes := map[string]bool{"sequential": true, "adaptive": true, "weak-only": true}
	if !validModes[mode] {
		mode = "sequential"
	}

	question, err := h.quizService.SelectNextQuestion(r.Context(), user.ID, level, mode)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(question)
}
