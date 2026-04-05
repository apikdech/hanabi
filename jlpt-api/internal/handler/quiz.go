package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	generated "github.com/jlpt-pwa/jlpt-api/internal/db/generated"
	appmiddleware "github.com/jlpt-pwa/jlpt-api/internal/middleware"
	"github.com/jlpt-pwa/jlpt-api/internal/service"
)

type QuizHandler struct {
	quizService QuizServiceInterface
}

type QuizServiceInterface interface {
	GetNextQuestion(ctx context.Context, userID string, level int, mode string) (generated.Question, error)
	SubmitAnswer(ctx context.Context, userID string, questionID string, chosenIdx int, timeTakenMs int) (*service.AnswerResult, error)
}

func NewQuizHandler(quizService QuizServiceInterface) *QuizHandler {
	return &QuizHandler{
		quizService: quizService,
	}
}

func (h *QuizHandler) GetNextQuestion(w http.ResponseWriter, r *http.Request) {
	user, ok := appmiddleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	levelStr := r.URL.Query().Get("level")
	level, _ := strconv.Atoi(levelStr)
	if level == 0 {
		level = user.JlptLevel
	}

	mode := r.URL.Query().Get("mode")
	if mode == "" {
		mode = "sequential"
	}

	// Validate mode
	validModes := map[string]bool{"sequential": true, "adaptive": true, "weak-only": true}
	if !validModes[mode] {
		mode = "sequential"
	}

	question, err := h.quizService.GetNextQuestion(r.Context(), user.UserID, level, mode)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(question)
}

type submitAnswerRequest struct {
	QuestionID  string `json:"question_id"`
	ChosenIdx   int    `json:"chosen_idx"`
	TimeTakenMs int    `json:"time_taken_ms"`
}

func (h *QuizHandler) SubmitAnswer(w http.ResponseWriter, r *http.Request) {
	user, ok := appmiddleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req submitAnswerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := h.quizService.SubmitAnswer(r.Context(), user.UserID, req.QuestionID, req.ChosenIdx, req.TimeTakenMs)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}
