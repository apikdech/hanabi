package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	generated "github.com/jlpt-pwa/jlpt-api/internal/db/generated"
	"github.com/open-spaced-repetition/go-fsrs/v3"
	"github.com/redis/go-redis/v9"
)

// CardState wraps an FSRS card with JSON serialization
type CardState struct {
	fsrs.Card
}

// SRSService provides spaced repetition scheduling using FSRS
type SRSService struct {
	db    *generated.Queries
	redis *redis.Client
	fsrs  *fsrs.FSRS
}

// NewSRSService creates a new SRS service with default FSRS parameters
func NewSRSService(db *generated.Queries, redis *redis.Client) *SRSService {
	p := fsrs.DefaultParam()
	p.RequestRetention = 0.92
	p.MaximumInterval = 180

	return &SRSService{
		db:    db,
		redis: redis,
		fsrs:  fsrs.NewFSRS(p),
	}
}

// ReviewableItem represents a card ready for review
type ReviewableItem struct {
	ItemKey    string    `json:"item_key"`
	ItemType   string    `json:"item_type"`
	ItemID     int       `json:"item_id"`
	DueAt      time.Time `json:"due_at"`
	State      int       `json:"state"`
	Difficulty float64   `json:"difficulty"`
	Stability  float64   `json:"stability"`
}

// SchedulePreview shows the next review time for each rating option
type SchedulePreview struct {
	Again string `json:"again"`
	Hard  string `json:"hard"`
	Good  string `json:"good"`
	Easy  string `json:"easy"`
}

// OnAnswer processes a quiz answer and updates the card state
func (s *SRSService) OnAnswer(ctx context.Context, userID, itemKey string, isCorrect bool, timeTakenMs int) error {
	card, err := s.loadCard(ctx, userID, itemKey)
	if err != nil {
		card = &CardState{Card: fsrs.NewCard()}
	}

	rating := s.mapToRating(isCorrect, timeTakenMs)
	now := time.Now()

	schedulingInfo := s.fsrs.Repeat(card.Card, now)
	result := schedulingInfo[rating]
	card.Card = result.Card

	if err := s.saveCard(ctx, userID, itemKey, card); err != nil {
		return err
	}

	// Update due queue
	dueKey := fmt.Sprintf("srs:due:%s", userID)
	s.redis.ZAdd(ctx, dueKey, redis.Z{
		Score:  float64(card.Due.Unix()),
		Member: itemKey,
	})

	return nil
}

// mapToRating converts quiz performance to FSRS rating
func (s *SRSService) mapToRating(isCorrect bool, timeTakenMs int) fsrs.Rating {
	if !isCorrect {
		return fsrs.Again
	}
	switch {
	case timeTakenMs > 10000:
		return fsrs.Hard
	case timeTakenMs < 3000:
		return fsrs.Easy
	default:
		return fsrs.Good
	}
}

// loadCard retrieves a card from Redis
func (s *SRSService) loadCard(ctx context.Context, userID, itemKey string) (*CardState, error) {
	key := fmt.Sprintf("srs:item:%s:%s", userID, itemKey)
	data, err := s.redis.Get(ctx, key).Result()
	if err != nil {
		return nil, err
	}

	var card CardState
	if err := json.Unmarshal([]byte(data), &card); err != nil {
		return nil, err
	}
	return &card, nil
}

// saveCard stores a card in Redis
func (s *SRSService) saveCard(ctx context.Context, userID, itemKey string, card *CardState) error {
	key := fmt.Sprintf("srs:item:%s:%s", userID, itemKey)
	data, err := json.Marshal(card)
	if err != nil {
		return fmt.Errorf("failed to marshal card: %w", err)
	}
	return s.redis.Set(ctx, key, data, 0).Err()
}

// GetDueCards returns card keys that are due for review (basic - Phase 1)
func (s *SRSService) GetDueCards(ctx context.Context, userID string, limit int) ([]string, error) {
	key := fmt.Sprintf("srs:due:%s", userID)
	now := float64(time.Now().Unix())

	items, err := s.redis.ZRangeByScore(ctx, key, &redis.ZRangeBy{
		Min: "0",
		Max: fmt.Sprintf("%f", now),
	}).Result()

	if err != nil {
		return nil, err
	}

	if len(items) > limit {
		items = items[:limit]
	}
	return items, nil
}

// GetDueItems returns items that are due for review with full card details (enhanced - Phase 2)
func (s *SRSService) GetDueItems(ctx context.Context, userID string, limit int) ([]ReviewableItem, error) {
	key := fmt.Sprintf("srs:due:%s", userID)
	now := float64(time.Now().Unix())

	items, err := s.redis.ZRangeByScoreWithScores(ctx, key, &redis.ZRangeBy{
		Min: "0",
		Max: fmt.Sprintf("%f", now),
	}).Result()
	if err != nil {
		return nil, err
	}

	var result []ReviewableItem
	for _, item := range items {
		if len(result) >= limit {
			break
		}

		itemKey := item.Member.(string)
		card, err := s.loadCard(ctx, userID, itemKey)
		if err != nil {
			// Log error but continue - card might have been deleted
			fmt.Printf("Warning: failed to load card for %s: %v\n", itemKey, err)
			continue
		}

		itemType, itemID, err := parseItemKey(itemKey)
		if err != nil {
			// Log error but continue - malformed item key
			fmt.Printf("Warning: failed to parse item key %s: %v\n", itemKey, err)
			continue
		}
		result = append(result, ReviewableItem{
			ItemKey:    itemKey,
			ItemType:   itemType,
			ItemID:     itemID,
			DueAt:      card.Due,
			State:      int(card.State),
			Difficulty: card.Difficulty,
			Stability:  card.Stability,
		})
	}

	return result, nil
}

// SubmitReview processes a direct SRS review with a specific rating
func (s *SRSService) SubmitReview(ctx context.Context, userID, itemKey string, rating fsrs.Rating) (*ReviewableItem, error) {
	card, err := s.loadCard(ctx, userID, itemKey)
	if err != nil {
		return nil, fmt.Errorf("card not found: %w", err)
	}

	now := time.Now()
	schedulingInfo := s.fsrs.Repeat(card.Card, now)
	result := schedulingInfo[rating]
	card.Card = result.Card

	// Save updated card
	if err := s.saveCard(ctx, userID, itemKey, card); err != nil {
		return nil, err
	}

	// Update due queue
	dueKey := fmt.Sprintf("srs:due:%s", userID)
	s.redis.ZAdd(ctx, dueKey, redis.Z{
		Score:  float64(card.Due.Unix()),
		Member: itemKey,
	})

	itemType, itemID, err := parseItemKey(itemKey)
	if err != nil {
		return nil, fmt.Errorf("invalid item key: %w", err)
	}
	return &ReviewableItem{
		ItemKey:    itemKey,
		ItemType:   itemType,
		ItemID:     itemID,
		DueAt:      card.Due,
		State:      int(card.State),
		Difficulty: card.Difficulty,
		Stability:  card.Stability,
	}, nil
}

// PreviewSchedule shows when the card would be due for each rating option
func (s *SRSService) PreviewSchedule(ctx context.Context, userID, itemKey string) (*SchedulePreview, error) {
	card, err := s.loadCard(ctx, userID, itemKey)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	schedulingInfo := s.fsrs.Repeat(card.Card, now)

	return &SchedulePreview{
		Again: humanDuration(schedulingInfo[fsrs.Again].Card.Due.Sub(now)),
		Hard:  humanDuration(schedulingInfo[fsrs.Hard].Card.Due.Sub(now)),
		Good:  humanDuration(schedulingInfo[fsrs.Good].Card.Due.Sub(now)),
		Easy:  humanDuration(schedulingInfo[fsrs.Easy].Card.Due.Sub(now)),
	}, nil
}

// humanDuration formats a duration in human-readable form
func humanDuration(d time.Duration) string {
	if d < time.Hour {
		mins := int(d.Minutes())
		if mins == 1 {
			return "1 min"
		}
		return fmt.Sprintf("%d min", mins)
	} else if d < 24*time.Hour {
		hrs := int(d.Hours())
		if hrs == 1 {
			return "1 hr"
		}
		return fmt.Sprintf("%d hr", hrs)
	} else {
		days := int(d.Hours() / 24)
		if days == 1 {
			return "1 day"
		}
		return fmt.Sprintf("%d days", days)
	}
}

// parseItemKey parses an item key like "word:123" into type and ID
func parseItemKey(key string) (string, int, error) {
	parts := strings.Split(key, ":")
	if len(parts) != 2 {
		return "", 0, fmt.Errorf("invalid item key format: %s (expected type:id)", key)
	}
	itemType := parts[0]
	itemID, err := strconv.Atoi(parts[1])
	if err != nil {
		return "", 0, fmt.Errorf("invalid item ID in key %s: %w", key, err)
	}
	return itemType, itemID, nil
}

// SRSForQuizInterface defines methods needed by the quiz service
type SRSForQuizInterface interface {
	OnAnswer(ctx context.Context, userID, itemKey string, isCorrect bool, timeTakenMs int) error
}

// Ensure SRSService implements the interface for quiz service integration
var _ SRSForQuizInterface = (*SRSService)(nil)
