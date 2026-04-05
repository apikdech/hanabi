// internal/handler/listening.go
package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/jlpt-pwa/jlpt-api/internal/db/generated"
	appmiddleware "github.com/jlpt-pwa/jlpt-api/internal/middleware"
	"github.com/jlpt-pwa/jlpt-api/internal/service"
)

type ListeningHandler struct {
	llmService *service.LLMService
	ttsService *service.TTSService
	db         *db.Queries
}

func NewListeningHandler(llmService *service.LLMService, ttsService *service.TTSService, dbQueries *db.Queries) *ListeningHandler {
	return &ListeningHandler{
		llmService: llmService,
		ttsService: ttsService,
		db:         dbQueries,
	}
}

type generateExerciseRequest struct {
	Level         int      `json:"level"`
	TaskType      string   `json:"task_type"`
	Setting       string   `json:"setting"`
	TargetGrammar []string `json:"target_grammar"`
	TargetVocab   []string `json:"target_vocab"`
}

func (h *ListeningHandler) GenerateExercise(w http.ResponseWriter, r *http.Request) {
	user, ok := appmiddleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	_ = user

	var req generateExerciseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	params := service.ListeningParams{
		Level:         req.Level,
		TaskType:      req.TaskType,
		Setting:       req.Setting,
		TargetGrammar: req.TargetGrammar,
		TargetVocab:   req.TargetVocab,
		LineCount:     8,
	}

	// Generate script via LLM
	script, err := h.llmService.GenerateListeningScript(r.Context(), params)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// TODO: Generate audio via TTS (Phase 3 continued)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(script)
}

func (h *ListeningHandler) ListExercises(w http.ResponseWriter, r *http.Request) {
	levelStr := r.URL.Query().Get("level")
	level, _ := strconv.Atoi(levelStr)

	taskType := r.URL.Query().Get("task_type")

	// Query from database
	exercises, err := h.db.GetListeningExercises(r.Context(), db.GetListeningExercisesParams{
		Column1: int32(level),
		Column2: taskType,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(exercises)
}

func (h *ListeningHandler) GetExercise(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		http.Error(w, "id required", http.StatusBadRequest)
		return
	}

	// Parse UUID
	var id pgtype.UUID
	if err := id.Scan(idStr); err != nil {
		http.Error(w, "invalid id format", http.StatusBadRequest)
		return
	}

	// Query from database
	exercise, err := h.db.GetListeningExercise(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(exercise)
}
