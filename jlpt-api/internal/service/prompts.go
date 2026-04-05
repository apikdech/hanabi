package service

import (
	"fmt"
	"strings"
	"time"
)

type PromptTemplates struct{}

func NewPrompts() *PromptTemplates {
	return &PromptTemplates{}
}

// ExplainerSystemPrompt returns the system prompt for the explainer (Phase 1)
func (p *PromptTemplates) ExplainerSystemPrompt() string {
	return `You are a concise, expert JLPT tutor. 
When a student gets a question wrong, explain:
1. Why their choice was incorrect (1-2 sentences)
2. Why the correct answer is right, with the grammar/vocab rule (2-3 sentences)  
3. A memory tip or mnemonic if helpful (1 sentence, optional)
Use simple English. Include Japanese examples with furigana in parentheses.
Never exceed 120 words total. Be encouraging but direct.`
}

type ExplainParams struct {
	Stem                  string
	ChosenText            string
	ChosenIdx             int
	CorrectText           string
	CorrectIdx            int
	GrammarOrVocabContext string
	Level                 int
}

// ExplainAnswer generates a prompt for explaining an answer (Phase 1)
func (p *PromptTemplates) ExplainAnswer(params ExplainParams) string {
	return fmt.Sprintf(`Question: %s
Student chose: "%s" (option %d)
Correct answer: "%s" (option %d)
Grammar/Vocab reference: %s
JLPT Level: N%d

Explain why the student was wrong and what the correct rule is.`,
		params.Stem, params.ChosenText, params.ChosenIdx,
		params.CorrectText, params.CorrectIdx,
		params.GrammarOrVocabContext, params.Level)
}

// WordAnalysis generates a prompt for analyzing a Japanese word (Phase 2)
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

// PlanParams holds parameters for generating a study plan (Phase 2)
type PlanParams struct {
	Level        int
	ExamDate     time.Time
	WeakAreas    []string
	DailyMinutes int
}

// SentenceParams holds parameters for evaluating a Japanese sentence (Phase 3)
type SentenceParams struct {
	Level          int
	GrammarPattern string
	UserSentence   string
}

// EvaluateSentence generates a prompt for evaluating a student's Japanese sentence
func (p *PromptTemplates) EvaluateSentence(params SentenceParams) string {
	return fmt.Sprintf(`A JLPT N%d student wrote this sentence to practice the grammar pattern "%s":

Student wrote: 「%s」

Evaluate the sentence and return JSON:
{
  "score": 1-5,
  "is_grammatically_correct": true/false,
  "grammar_feedback": "specific grammar feedback",
  "naturalness_feedback": "how native speakers would say it",
  "corrected_sentence": "corrected Japanese if needed, else null",
  "encouragement": "1 encouraging sentence"
}
Return only valid JSON.`,
		params.Level, params.GrammarPattern, params.UserSentence)
}

// GenerateStudyPlan generates a prompt for creating a JLPT study plan (Phase 2)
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

type ListeningParams struct {
	Level         int
	TaskType      string
	Setting       string
	TargetGrammar []string
	TargetVocab   []string
	LineCount     int
}

func (p *PromptTemplates) GenerateListeningScript(params ListeningParams) string {
	return fmt.Sprintf(`Generate a JLPT N%d listening exercise.
Task type: %s
Setting: %s
Target grammar: %s
Target vocabulary: %s

Rules:
- Two or three speakers with distinct roles (e.g. customer/clerk, student/teacher)
- Natural spoken Japanese — use contractions and casual forms appropriate for the setting
- Include 1-2 distractor details that sound plausible but aren't the answer
- Dialogue length: %d lines (each line 5-20 words)
- The correct answer must require understanding the FULL dialogue, not just one line

Return JSON only:
{
  "setting": "brief scene description in English",
  "speakers": [
    {"id": "A", "role": "customer", "gender": "female", "age": "young_adult"}
  ],
  "lines": [
    {"speaker": "A", "jp": "Japanese text", "en": "English translation", "notes": "delivery notes"}
  ],
  "question": {
    "jp": "question text in Japanese",
    "en": "question text in English",
    "options": [
      {"text": "option text", "is_correct": false}
    ]
  },
  "vocab_highlights": [
    {"word": "word from dialogue", "reading": "hiragana", "meaning": "English"}
  ],
  "grammar_in_context": [
    {"pattern": "grammar pattern used", "line_index": 2, "explanation": "brief note"}
  ]
}`,
		params.Level, params.TaskType, params.Setting,
		params.TargetGrammar, params.TargetVocab, params.LineCount)
}
