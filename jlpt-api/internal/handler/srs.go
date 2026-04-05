package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	appmiddleware "github.com/jlpt-pwa/jlpt-api/internal/middleware"
	"github.com/jlpt-pwa/jlpt-api/internal/service"
	"github.com/open-spaced-repetition/go-fsrs/v3"
)

type SRSHandler struct {
	srsService SRSServiceInterface
}

type SRSServiceInterface interface {
	GetDueCards(ctx context.Context, userID string, limit int) ([]string, error)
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
	user, ok := appmiddleware.GetUserFromContext(r.Context())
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

	result, err := h.srsService.SubmitReview(r.Context(), user.UserID, req.ItemKey, rating)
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
	user, ok := appmiddleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	itemKey := chi.URLParam(r, "item_key")
	if itemKey == "" {
		http.Error(w, "item_key required", http.StatusBadRequest)
		return
	}

	preview, err := h.srsService.PreviewSchedule(r.Context(), user.UserID, itemKey)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(preview)
}

func (h *SRSHandler) GetDueCards(w http.ResponseWriter, r *http.Request) {
	user, ok := appmiddleware.GetUserFromContext(r.Context())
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

	// Try GetDueItems first for enhanced data, fall back to GetDueCards
	items, err := h.srsService.GetDueItems(r.Context(), user.UserID, limit)
	if err != nil || len(items) == 0 {
		// Fall back to basic GetDueCards
		cards, err := h.srsService.GetDueCards(r.Context(), user.UserID, limit)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"due_cards": cards,
			"count":     len(cards),
			"items":     []interface{}{},
		})
		return
	}

	// Return enhanced items
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"due_cards": items,
		"count":     len(items),
		"items":     items,
	})
}
