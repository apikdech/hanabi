package service

import (
	"fmt"
	"strings"
	"time"
)

// PromptTemplates manages prompts for LLM interactions
type PromptTemplates struct{}

// NewPromptTemplates creates a new prompt templates instance
func NewPromptTemplates() *PromptTemplates {
	return &PromptTemplates{}
}

// WordAnalysis generates a prompt for analyzing a Japanese word
func (p *PromptTemplates) WordAnalysis(word string, level int) string {
	return fmt.Sprintf(`Analyze the Japanese word "%s" for a JLPT N%d student.
Return a JSON object with this exact structure:
{
  "word": "%s",
  "reading": "hiragana reading",
  "meaning": "primary English meaning",
  "nuance": "subtle meaning / register / connotation (2-3 sentences)",
  "synonyms": [{"word": "...", "reading": "...", "difference": "..."}],
  "antonyms": [{"word": "...", "reading": "..."}],
  "examples": [
    {"jp": "Japanese sentence", "en": "English translation", "level": "N3"}
  ],
  "common_mistakes": "what learners often confuse (1-2 sentences)",
  "jlpt_note": "how this word appears on JLPT exams"
}
Return only valid JSON, no markdown.`, word, level, word)
}

// PlanParams holds parameters for generating a study plan
type PlanParams struct {
	Level        int
	ExamDate     time.Time
	WeakAreas    []string
	DailyMinutes int
}

// GenerateStudyPlan generates a prompt for creating a JLPT study plan
func (p *PromptTemplates) GenerateStudyPlan(params PlanParams) string {
	daysUntil := int(params.ExamDate.Sub(time.Now()).Hours() / 24)

	return fmt.Sprintf(`Create a JLPT N%d study plan.
Exam date: %s (%d days away)
Self-reported weak areas: %s
Daily study time available: %d minutes

Return a JSON study plan with this structure:
{
  "overview": "2-sentence summary",
  "weekly_themes": [
    {
      "week": 1,
      "focus": "theme title",
      "grammar_targets": ["pattern1", "pattern2"],
      "vocab_targets": ["word group 1"],
      "daily_minutes": { "grammar": 10, "vocab": 10, "review": 5 },
      "milestone": "what student should be able to do by end of week"
    }
  ],
  "exam_week_strategy": "what to do the final week"
}
Return only valid JSON.`,
		params.Level,
		params.ExamDate.Format("2006-01-02"),
		daysUntil,
		strings.Join(params.WeakAreas, ", "),
		params.DailyMinutes,
	)
}
