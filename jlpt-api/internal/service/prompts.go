package service

import "fmt"

type PromptTemplates struct{}

func NewPrompts() *PromptTemplates {
	return &PromptTemplates{}
}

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
