package handler

import (
	"encoding/json"
	"net/http"
	"time"

	appmiddleware "github.com/jlpt-pwa/jlpt-api/internal/middleware"
	"github.com/jlpt-pwa/jlpt-api/internal/service"
)

// PlanHandler handles study plan generation
type PlanHandler struct {
	llmService *service.LLMService
}

// NewPlanHandler creates a new plan handler
func NewPlanHandler(llmService *service.LLMService) *PlanHandler {
	return &PlanHandler{llmService: llmService}
}

type generatePlanRequest struct {
	ExamDate     string   `json:"exam_date"`
	WeakAreas    []string `json:"weak_areas"`
	DailyMinutes int      `json:"daily_minutes"`
}

// GeneratePlan generates a personalized study plan
func (h *PlanHandler) GeneratePlan(w http.ResponseWriter, r *http.Request) {
	user, ok := appmiddleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}

	var req generatePlanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request"}`, http.StatusBadRequest)
		return
	}

	examDate, err := time.Parse("2006-01-02", req.ExamDate)
	if err != nil {
		http.Error(w, `{"error":"invalid exam_date format (YYYY-MM-DD)"}`, http.StatusBadRequest)
		return
	}

	params := service.PlanParams{
		Level:        user.JlptLevel,
		ExamDate:     examDate,
		WeakAreas:    req.WeakAreas,
		DailyMinutes: req.DailyMinutes,
	}

	if err := h.llmService.StreamStudyPlan(r.Context(), w, params); err != nil {
		return
	}
}
