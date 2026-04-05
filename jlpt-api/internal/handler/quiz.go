package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	appmiddleware "github.com/jlpt-pwa/jlpt-api/internal/middleware"
	"github.com/jlpt-pwa/jlpt-api/internal/service"
)

type QuizHandler struct {
	quizService *service.QuizService
}

func NewQuizHandler(quizService *service.QuizService) *QuizHandler {
	return &QuizHandler{quizService: quizService}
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
