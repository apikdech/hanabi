// internal/handler/progress.go
package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	appmiddleware "github.com/jlpt-pwa/jlpt-api/internal/middleware"
	"github.com/redis/go-redis/v9"
)

// ProgressHandler handles progress and stats endpoints
type ProgressHandler struct {
	redis *redis.Client
}

// NewProgressHandler creates a new progress handler
func NewProgressHandler(redis *redis.Client) *ProgressHandler {
	return &ProgressHandler{
		redis: redis,
	}
}

// GetStreak returns the user's current streak
func (h *ProgressHandler) GetStreak(w http.ResponseWriter, r *http.Request) {
	user, ok := appmiddleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}

	_ = user

	// Calculate streak from user answers
	// For now, return mock data
	streak := struct {
		StreakDays   int `json:"streak_days"`
		TotalReviews int `json:"total_reviews"`
	}{
		StreakDays:   5,
		TotalReviews: 128,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(streak)
}

// GetHeatmap returns activity heatmap data for the last 12 weeks
func (h *ProgressHandler) GetHeatmap(w http.ResponseWriter, r *http.Request) {
	user, ok := appmiddleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}

	_ = user

	// Generate last 12 weeks of activity data
	// In a real implementation, this would query the database
	data := generateMockHeatmapData()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"data": data,
	})
}

// GetWeakness returns the user's weakness scores for a given level
func (h *ProgressHandler) GetWeakness(w http.ResponseWriter, r *http.Request) {
	user, ok := appmiddleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}

	levelStr := r.URL.Query().Get("level")
	level, _ := strconv.Atoi(levelStr)
	if level == 0 {
		level = 5
	}

	// Fetch weakness scores from Redis
	key := fmt.Sprintf("weakness:%s:%d", user.UserID, level)
	items, err := h.redis.ZRevRangeWithScores(r.Context(), key, 0, 9).Result()
	if err != nil {
		// Return empty if no data yet
		items = nil
	}

	var weaknesses []map[string]interface{}
	for _, item := range items {
		weaknesses = append(weaknesses, map[string]interface{}{
			"name":  item.Member.(string),
			"score": item.Score,
		})
	}

	// If no weaknesses yet, return mock data
	if len(weaknesses) == 0 {
		weaknesses = []map[string]interface{}{
			{"name": "Grammar particles", "score": 0.75},
			{"name": "Verb conjugations", "score": 0.62},
			{"name": "Kanji readings", "score": 0.48},
			{"name": "Keigo", "score": 0.35},
			{"name": "Listening", "score": 0.28},
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"level":          level,
		"top_weaknesses": weaknesses,
	})
}

// generateMockHeatmapData creates sample activity data for demonstration
func generateMockHeatmapData() []map[string]interface{} {
	var data []map[string]interface{}
	now := time.Now()

	// Generate 12 weeks of data
	for i := 83; i >= 0; i-- {
		date := now.AddDate(0, 0, -i)
		dateStr := date.Format("2006-01-02")

		// Random count with some variation
		count := 0
		if i%7 != 0 { // Skip some days
			count = (i%5)*3 + (i%7)*2
		}

		data = append(data, map[string]interface{}{
			"date":  dateStr,
			"count": count,
		})
	}

	return data
}

// RegisterProgressRoutes registers all progress routes
func RegisterProgressRoutes(r chi.Router, handler *ProgressHandler, jwtSecret string) {
	r.Route("/progress", func(r chi.Router) {
		r.Use(appmiddleware.JWTAuth(jwtSecret))
		r.Get("/streak", handler.GetStreak)
		r.Get("/heatmap", handler.GetHeatmap)
		r.Get("/weakness", handler.GetWeakness)
	})
}
