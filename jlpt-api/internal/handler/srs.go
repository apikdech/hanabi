package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"jlpt-api/internal/middleware"
	"jlpt-api/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/open-spaced-repetition/go-fsrs/v3"
)

type SRSHandler struct {
	srsService SRSServiceInterface
}

type SRSServiceInterface interface {
	GetDueItems(ctx context.Context, userID string, limit int) ([]service.ReviewableItem, error)
	SubmitReview(ctx context.Context, userID, itemKey string, rating fsrs.Rating) (*service.ReviewableItem, error)
	PreviewSchedule(ctx context.Context, userID, itemKey string) (*service.SchedulePreview, error)
}

func NewSRSHandler(srsService SRSServiceInterface) *SRSHandler {
	return &SRSHandler{srsService: srsService}
}

type submitReviewRequest struct {
	ItemKey string `json:"item_key"`
	Rating  int    `json:"rating"` // 1=Again, 2=Hard, 3=Good, 4=Easy
}

func (h *SRSHandler) SubmitReview(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req submitReviewRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Validate item_key
	if req.ItemKey == "" {
		http.Error(w, "item_key is required", http.StatusBadRequest)
		return
	}

	rating := fsrs.Rating(req.Rating)
	if rating < fsrs.Again || rating > fsrs.Easy {
		http.Error(w, "invalid rating", http.StatusBadRequest)
		return
	}

	result, err := h.srsService.SubmitReview(r.Context(), user.ID, req.ItemKey, rating)
	if err != nil {
		if strings.Contains(err.Error(), "card not found") {
			http.Error(w, err.Error(), http.StatusNotFound)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func (h *SRSHandler) PreviewSchedule(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	itemKey := chi.URLParam(r, "item_key")
	if itemKey == "" {
		http.Error(w, "item_key required", http.StatusBadRequest)
		return
	}

	preview, err := h.srsService.PreviewSchedule(r.Context(), user.ID, itemKey)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(preview)
}

func (h *SRSHandler) GetDueItems(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	limitStr := r.URL.Query().Get("limit")
	limit, _ := strconv.Atoi(limitStr)
	if limit == 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	items, err := h.srsService.GetDueItems(r.Context(), user.ID, limit)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"items": items,
		"count": len(items),
	})
}
