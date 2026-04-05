package service

import (
	"testing"
	"time"

	"github.com/open-spaced-repetition/go-fsrs/v3"
)

func TestHumanDuration(t *testing.T) {
	tests := []struct {
		duration time.Duration
		expected string
	}{
		{30 * time.Minute, "30 min"},
		{2 * time.Hour, "2 hr"},
		{48 * time.Hour, "2 days"},
		{5 * 24 * time.Hour, "5 days"},
	}

	for _, tt := range tests {
		result := humanDuration(tt.duration)
		if result != tt.expected {
			t.Errorf("humanDuration(%v) = %s, expected %s", tt.duration, result, tt.expected)
		}
	}
}

func TestReviewableItem(t *testing.T) {
	item := ReviewableItem{
		ItemKey:    "word:123",
		ItemType:   "word",
		ItemID:     123,
		DueAt:      time.Now(),
		State:      1,
		Difficulty: 5.0,
		Stability:  100.0,
	}

	if item.ItemKey != "word:123" {
		t.Error("unexpected item key")
	}
	if item.ItemType != "word" {
		t.Error("unexpected item type")
	}
	if item.ItemID != 123 {
		t.Error("unexpected item ID")
	}
}

func TestSchedulePreview(t *testing.T) {
	preview := SchedulePreview{
		Again: "10 min",
		Hard:  "2 hr",
		Good:  "1 days",
		Easy:  "5 days",
	}

	if preview.Again != "10 min" {
		t.Error("unexpected again value")
	}
	if preview.Easy != "5 days" {
		t.Error("unexpected easy value")
	}
}

func TestMapToRating(t *testing.T) {
	service := &SRSService{}

	tests := []struct {
		isCorrect   bool
		timeTakenMs int
		expected    fsrs.Rating
	}{
		{false, 1000, fsrs.Again}, // Wrong answer = Again
		{true, 5000, fsrs.Good},   // Correct in normal time = Good
		{true, 15000, fsrs.Hard},  // Correct but slow = Hard
		{true, 2000, fsrs.Easy},   // Correct and fast = Easy
	}

	for _, tt := range tests {
		rating := service.mapToRating(tt.isCorrect, tt.timeTakenMs)
		if rating != tt.expected {
			t.Errorf("mapToRating(%v, %d) = %v, expected %v",
				tt.isCorrect, tt.timeTakenMs, rating, tt.expected)
		}
	}
}

func TestCardState(t *testing.T) {
	card := &CardState{
		Card: fsrs.NewCard(),
	}

	if card.Card.State != fsrs.New {
		t.Errorf("expected new card state, got %v", card.Card.State)
	}
}
