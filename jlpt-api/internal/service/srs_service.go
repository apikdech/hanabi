package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	generated "github.com/jlpt-pwa/jlpt-api/internal/db/generated"
	"github.com/open-spaced-repetition/go-fsrs/v3"
	"github.com/redis/go-redis/v9"
)

type SRSService struct {
	db    *generated.Queries
	redis *redis.Client
	fsrs  *fsrs.FSRS
}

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

type CardState struct {
	fsrs.Card
}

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

	dueKey := fmt.Sprintf("srs:due:%s", userID)
	s.redis.ZAdd(ctx, dueKey, redis.Z{
		Score:  float64(card.Due.Unix()),
		Member: itemKey,
	})

	return nil
}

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

func (s *SRSService) saveCard(ctx context.Context, userID, itemKey string, card *CardState) error {
	key := fmt.Sprintf("srs:item:%s:%s", userID, itemKey)
	data, _ := json.Marshal(card)
	return s.redis.Set(ctx, key, data, 0).Err()
}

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
