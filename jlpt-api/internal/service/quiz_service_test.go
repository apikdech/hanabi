package service

import (
	"testing"
)

func TestWeightedBucketSelect(t *testing.T) {
	high := []WeightedItem{
		{ItemKey: "grammar:1", WeaknessScore: 0.8, ItemType: "grammar", ItemID: 1},
		{ItemKey: "grammar:2", WeaknessScore: 0.7, ItemType: "grammar", ItemID: 2},
	}
	medium := []WeightedItem{
		{ItemKey: "word:3", WeaknessScore: 0.5, ItemType: "word", ItemID: 3},
		{ItemKey: "word:4", WeaknessScore: 0.4, ItemType: "word", ItemID: 4},
	}
	low := []WeightedItem{
		{ItemKey: "kanji:5", WeaknessScore: 0.2, ItemType: "kanji", ItemID: 5},
	}

	// Test that we always get a valid item when buckets have items
	for i := 0; i < 100; i++ {
		selected := weightedBucketSelect(high, medium, low)
		if selected.ItemKey == "" {
			t.Error("Expected non-empty item key")
		}
	}
}

func TestParseItemKey(t *testing.T) {
	tests := []struct {
		input        string
		expectedType string
		expectedID   int
	}{
		{"grammar:42", "grammar", 42},
		{"word:123", "word", 123},
		{"kanji:5", "kanji", 5},
		{"type:999", "type", 999},
	}

	for _, tt := range tests {
		itemType, itemID, err := parseItemKey(tt.input)
		if err != nil {
			t.Errorf("parseItemKey(%q) returned unexpected error: %v", tt.input, err)
			continue
		}
		if itemType != tt.expectedType {
			t.Errorf("parseItemKey(%q) type = %q, want %q", tt.input, itemType, tt.expectedType)
		}
		if itemID != tt.expectedID {
			t.Errorf("parseItemKey(%q) id = %d, want %d", tt.input, itemID, tt.expectedID)
		}
	}
}

func TestWeightedBucketSelectDistribution(t *testing.T) {
	high := []WeightedItem{{ItemKey: "high:1", WeaknessScore: 0.8}}
	medium := []WeightedItem{{ItemKey: "medium:1", WeaknessScore: 0.5}}
	low := []WeightedItem{{ItemKey: "low:1", WeaknessScore: 0.1}}

	highCount := 0
	mediumCount := 0
	lowCount := 0
	iterations := 10000

	for i := 0; i < iterations; i++ {
		selected := weightedBucketSelect(high, medium, low)
		switch selected.ItemKey {
		case "high:1":
			highCount++
		case "medium:1":
			mediumCount++
		case "low:1":
			lowCount++
		}
	}

	highRate := float64(highCount) / float64(iterations)
	mediumRate := float64(mediumCount) / float64(iterations)
	lowRate := float64(lowCount) / float64(iterations)

	// Expected: ~60% high, ~30% medium, ~10% low
	// Allow some tolerance for randomness
	if highRate < 0.55 || highRate > 0.65 {
		t.Errorf("High bucket rate = %f, expected ~0.60", highRate)
	}
	if mediumRate < 0.25 || mediumRate > 0.35 {
		t.Errorf("Medium bucket rate = %f, expected ~0.30", mediumRate)
	}
	if lowRate < 0.05 || lowRate > 0.15 {
		t.Errorf("Low bucket rate = %f, expected ~0.10", lowRate)
	}
}

func TestWeightedBucketSelectFallbacks(t *testing.T) {
	// Test when high is empty
	high := []WeightedItem{}
	medium := []WeightedItem{{ItemKey: "medium:1", WeaknessScore: 0.5}}
	low := []WeightedItem{{ItemKey: "low:1", WeaknessScore: 0.1}}

	for i := 0; i < 100; i++ {
		selected := weightedBucketSelect(high, medium, low)
		if selected.ItemKey != "medium:1" && selected.ItemKey != "low:1" {
			t.Errorf("Expected medium or low, got %q", selected.ItemKey)
		}
	}

	// Test when high and medium are empty
	high = []WeightedItem{}
	medium = []WeightedItem{}
	low = []WeightedItem{{ItemKey: "low:1", WeaknessScore: 0.1}}

	for i := 0; i < 100; i++ {
		selected := weightedBucketSelect(high, medium, low)
		if selected.ItemKey != "low:1" {
			t.Errorf("Expected low, got %q", selected.ItemKey)
		}
	}

	// Test when all buckets are empty
	high = []WeightedItem{}
	medium = []WeightedItem{}
	low = []WeightedItem{}

	selected := weightedBucketSelect(high, medium, low)
	if selected.ItemKey != "" {
		t.Errorf("Expected empty item, got %q", selected.ItemKey)
	}
}

func BenchmarkWeightedBucketSelect(b *testing.B) {
	high := []WeightedItem{
		{ItemKey: "grammar:1", WeaknessScore: 0.8},
		{ItemKey: "grammar:2", WeaknessScore: 0.7},
	}
	medium := []WeightedItem{
		{ItemKey: "word:3", WeaknessScore: 0.5},
	}
	low := []WeightedItem{
		{ItemKey: "kanji:5", WeaknessScore: 0.2},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		weightedBucketSelect(high, medium, low)
	}
}
