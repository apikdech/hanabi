package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	appmiddleware "github.com/jlpt-pwa/jlpt-api/internal/middleware"
	"github.com/jlpt-pwa/jlpt-api/internal/service"
)

type SRSHandler struct {
	srsService *service.SRSService
}

func NewSRSHandler(srsService *service.SRSService) *SRSHandler {
	return &SRSHandler{srsService: srsService}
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

	cards, err := h.srsService.GetDueCards(r.Context(), user.UserID, limit)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"due_cards": cards,
		"count":     len(cards),
	})
}
