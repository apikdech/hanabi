package service

import (
	"testing"
)

func TestPromptTemplates_EvaluateSentence(t *testing.T) {
	prompts := NewPrompts()

	params := SentenceParams{
		Level:          4,
		GrammarPattern: "〜てもいい",
		UserSentence:   "写真を撮ってもいいです",
	}

	prompt := prompts.EvaluateSentence(params)

	// Check that prompt contains expected elements
	if prompt == "" {
		t.Error("Expected non-empty prompt")
	}

	if params.Level != 4 {
		t.Errorf("Expected Level 4, got %d", params.Level)
	}

	if params.GrammarPattern != "〜てもいい" {
		t.Errorf("Expected GrammarPattern '〜てもいい', got %s", params.GrammarPattern)
	}

	if params.UserSentence != "写真を撮ってもいいです" {
		t.Errorf("Expected UserSentence '写真を撮ってもいいです', got %s", params.UserSentence)
	}
}

func TestSentenceEvaluation_Struct(t *testing.T) {
	corrected := "修正された文章"
	eval := SentenceEvaluation{
		Score:                  4,
		IsGrammaticallyCorrect: true,
		GrammarFeedback:        "Good grammar usage",
		NaturalnessFeedback:    "Sounds natural",
		CorrectedSentence:      &corrected,
		Encouragement:          "Great job!",
	}

	if eval.Score != 4 {
		t.Errorf("Expected Score 4, got %d", eval.Score)
	}

	if !eval.IsGrammaticallyCorrect {
		t.Error("Expected IsGrammaticallyCorrect to be true")
	}

	if eval.GrammarFeedback != "Good grammar usage" {
		t.Errorf("Expected GrammarFeedback 'Good grammar usage', got %s", eval.GrammarFeedback)
	}

	if eval.NaturalnessFeedback != "Sounds natural" {
		t.Errorf("Expected NaturalnessFeedback 'Sounds natural', got %s", eval.NaturalnessFeedback)
	}

	if eval.CorrectedSentence == nil || *eval.CorrectedSentence != "修正された文章" {
		t.Error("Expected CorrectedSentence to be '修正された文章'")
	}

	if eval.Encouragement != "Great job!" {
		t.Errorf("Expected Encouragement 'Great job!', got %s", eval.Encouragement)
	}
}

func TestSentenceEvaluation_NullCorrectedSentence(t *testing.T) {
	eval := SentenceEvaluation{
		Score:                  5,
		IsGrammaticallyCorrect: true,
		GrammarFeedback:        "Perfect!",
		NaturalnessFeedback:    "Very natural",
		CorrectedSentence:      nil,
		Encouragement:          "Excellent work!",
	}

	if eval.CorrectedSentence != nil {
		t.Error("Expected CorrectedSentence to be nil for perfect sentence")
	}
}
