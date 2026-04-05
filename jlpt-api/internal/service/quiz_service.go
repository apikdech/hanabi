package service

import (
	"context"
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"jlpt-api/internal/db/generated"
	"jlpt-api/redis"
)

func init() {
	rand.Seed(time.Now().UnixNano())
}

type QuizService struct {
	db    *generated.Queries
	redis *redis.Client
}

func NewQuizService(db *generated.Queries, redis *redis.Client) *QuizService {
	return &QuizService{
		db:    db,
		redis: redis,
	}
}

type WeightedItem struct {
	ItemKey       string  // e.g. "grammar:42" or "word:123"
	WeaknessScore float64 // 0.0 (strong) → 1.0 (very weak)
	ItemType      string
	ItemID        int
}

func (s *QuizService) SelectNextQuestion(ctx context.Context, userID string, level int, mode string) (*generated.Question, error) {
	switch mode {
	case "adaptive":
		return s.selectAdaptive(ctx, userID, level)
	case "weak-only":
		return s.selectWeakOnly(ctx, userID, level)
	default:
		return s.db.GetRandomQuestionByLevel(ctx, int16(level))
	}
}

func (s *QuizService) selectAdaptive(ctx context.Context, userID string, level int) (*generated.Question, error) {
	// Fetch weakness scores from Redis
	key := fmt.Sprintf("weakness:%s:%d", userID, level)
	items, err := s.redis.ZRangeWithScores(ctx, key, 0, -1).Result()
	if err != nil || len(items) == 0 {
		// No weakness data yet, fall back to random
		return s.db.GetRandomQuestionByLevel(ctx, int16(level))
	}

	// Bucket items
	var high, medium, low []WeightedItem
	for _, item := range items {
		wi := WeightedItem{
			ItemKey:       item.Member.(string),
			WeaknessScore: item.Score,
		}
		// Parse item key to get type and ID
		wi.ItemType, wi.ItemID = parseItemKey(wi.ItemKey)

		switch {
		case item.Score >= 0.6:
			high = append(high, wi)
		case item.Score >= 0.3:
			medium = append(medium, wi)
		default:
			low = append(low, wi)
		}
	}

	// Weighted bucket selection: 60% high, 30% medium, 10% low
	selected := weightedBucketSelect(high, medium, low)

	// Find question for this item
	return s.db.GetRandomQuestionForItem(ctx, generated.GetRandomQuestionForItemParams{
		JlptLevel: int16(level),
		ItemType:  selected.ItemType,
		ItemID:    int32(selected.ItemID),
	})
}

func (s *QuizService) selectWeakOnly(ctx context.Context, userID string, level int) (*generated.Question, error) {
	key := fmt.Sprintf("weakness:%s:%d", userID, level)
	items, err := s.redis.ZRevRangeWithScores(ctx, key, 0, 0).Result()
	if err != nil || len(items) == 0 {
		return s.db.GetRandomQuestionByLevel(ctx, int16(level))
	}

	selected := WeightedItem{
		ItemKey:       items[0].Member.(string),
		WeaknessScore: items[0].Score,
	}
	selected.ItemType, selected.ItemID = parseItemKey(selected.ItemKey)

	return s.db.GetRandomQuestionForItem(ctx, generated.GetRandomQuestionForItemParams{
		JlptLevel: int16(level),
		ItemType:  selected.ItemType,
		ItemID:    int32(selected.ItemID),
	})
}

func parseItemKey(key string) (string, int) {
	parts := strings.Split(key, ":")
	if len(parts) != 2 {
		return "", 0
	}
	itemType := parts[0]
	itemID, _ := strconv.Atoi(parts[1])
	return itemType, itemID
}

func weightedBucketSelect(high, medium, low []WeightedItem) WeightedItem {
	// Weighted random: 60% high, 30% medium, 10% low
	r := rand.Float64()
	switch {
	case r < 0.6 && len(high) > 0:
		return high[rand.Intn(len(high))]
	case r < 0.9 && len(medium) > 0:
		return medium[rand.Intn(len(medium))]
	case len(low) > 0:
		return low[rand.Intn(len(low))]
	case len(medium) > 0:
		return medium[rand.Intn(len(medium))]
	case len(high) > 0:
		return high[rand.Intn(len(high))]
	default:
		return WeightedItem{}
	}
}
