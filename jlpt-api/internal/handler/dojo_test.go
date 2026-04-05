package handler

import (
	"testing"
)

func TestEvaluateSentenceRequest_Struct(t *testing.T) {
	req := evaluateSentenceRequest{
		GrammarPattern: "〜てもいい",
		Sentence:       "写真を撮ってもいいです",
		Level:          4,
	}

	if req.GrammarPattern != "〜てもいい" {
		t.Errorf("Expected GrammarPattern '〜てもいい', got %s", req.GrammarPattern)
	}

	if req.Sentence != "写真を撮ってもいいです" {
		t.Errorf("Expected Sentence '写真を撮ってもいいです', got %s", req.Sentence)
	}

	if req.Level != 4 {
		t.Errorf("Expected Level 4, got %d", req.Level)
	}
}

func TestEvaluateSentenceRequest_DefaultLevel(t *testing.T) {
	req := evaluateSentenceRequest{
		GrammarPattern: "〜方がいい",
		Sentence:       "早く行った方がいい",
		Level:          0, // Level not provided
	}

	if req.Level != 0 {
		t.Errorf("Expected Level 0 (not provided), got %d", req.Level)
	}

	// In the actual handler, Level 0 would be replaced with user's JLPT level
	// This is just testing the struct behavior
}
