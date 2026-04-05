package service

import (
	"fmt"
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
