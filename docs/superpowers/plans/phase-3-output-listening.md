# Phase 3 — Output & Listening Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Sentence Dojo for output practice, Listening Lab with TTS-generated exercises, N2 content (8 weeks)

**Architecture:** Add sentence evaluator LLM feature, TTS provider abstraction (VOICEVOX + Google), audio stitching pipeline, listening exercise generation and caching. Frontend adds writing dojo, listening lab with audio player and transcript sync.

**Tech Stack:** Same + VOICEVOX (or Google Cloud TTS), audio processing libraries

---

## Task 1: Sentence Evaluator LLM Feature

**Files:**
- Modify: `jlpt-api/internal/service/prompts.go` (add sentence evaluation prompt)
- Modify: `jlpt-api/internal/service/llm_service.go` (add evaluator streaming)
- Create: `jlpt-api/internal/handler/dojo.go`

- [ ] **Step 1: Add sentence evaluation prompt**

```go
// Add to internal/service/prompts.go

type SentenceParams struct {
	Level          int
	GrammarPattern string
	UserSentence   string
}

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
```

- [ ] **Step 2: Add sentence evaluation to LLM service**

```go
// Add to internal/service/llm_service.go

type SentenceEvaluation struct {
	Score                int     `json:"score"`
	IsGrammaticallyCorrect bool `json:"is_grammatically_correct"`
	GrammarFeedback      string  `json:"grammar_feedback"`
	NaturalnessFeedback  string  `json:"naturalness_feedback"`
	CorrectedSentence    *string `json:"corrected_sentence"`
	Encouragement        string  `json:"encouragement"`
}

func (s *LLMService) StreamSentenceEvaluation(
	ctx context.Context,
	w http.ResponseWriter,
	params SentenceParams,
) error {
	systemPrompt := "You are a supportive JLPT tutor. Evaluate sentences fairly and encouragingly."
	userPrompt := s.prompts.EvaluateSentence(params)

	// No cache for evaluations (unique each time)

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	chunks, errs := s.provider.CompletionStream(ctx, anyllm.CompletionParams{
		Model: "claude-sonnet-4-5-20251022",
		Messages: []anyllm.Message{
			{Role: anyllm.RoleSystem, Content: systemPrompt},
			{Role: anyllm.RoleUser, Content: userPrompt},
		},
		MaxTokens:   300,
		Temperature: ptr(0.4),
	})

	var buf strings.Builder
	flusher := w.(http.Flusher)

	for chunk := range chunks {
		if len(chunk.Choices) > 0 {
			text := chunk.Choices[0].Delta.Content
			buf.WriteString(text)
			fmt.Fprintf(w, "data: %s\n\n", text)
			flusher.Flush()
		}
	}

	if err := <-errs; err != nil {
		fmt.Fprintf(w, "event: error\ndata: %s\n\n", err.Error())
		flusher.Flush()
		return err
	}

	fmt.Fprintf(w, "event: done\ndata: [DONE]\n\n")
	flusher.Flush()
	return nil
}
```

- [ ] **Step 3: Create dojo handler**

```go
// internal/handler/dojo.go
package handler

import (
	"encoding/json"
	"net/http"

	"github.com/jlpt-pwa/jlpt-api/internal/service"
	appmiddleware "github.com/jlpt-pwa/jlpt-api/internal/middleware"
)

type DojoHandler struct {
	llmService *service.LLMService
}

func NewDojoHandler(llmService *service.LLMService) *DojoHandler {
	return &DojoHandler{llmService: llmService}
}

type evaluateSentenceRequest struct {
	GrammarPattern string `json:"grammar_pattern"`
	Sentence       string `json:"sentence"`
	Level          int    `json:"level"`
}

func (h *DojoHandler) EvaluateSentence(w http.ResponseWriter, r *http.Request) {
	user, ok := appmiddleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	_ = user // For rate limiting

	var req evaluateSentenceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.Level == 0 {
		req.Level = user.JlptLevel
	}

	params := service.SentenceParams{
		Level:          req.Level,
		GrammarPattern: req.GrammarPattern,
		UserSentence:   req.Sentence,
	}

	if err := h.llmService.StreamSentenceEvaluation(r.Context(), w, params); err != nil {
		return
	}
}

func (h *DojoHandler) GetGrammarPrompts(w http.ResponseWriter, r *http.Request) {
	// Return available grammar patterns for dojo practice
	prompts := []map[string]interface{}{
		{"pattern": "〜てもいい", "level": 4, "description": "Permission"},
		{"pattern": "〜なくてもいい", "level": 4, "description": "No obligation"},
		{"pattern": "〜つもり", "level": 4, "description": "Intention"},
		{"pattern": "〜方がいい", "level": 4, "description": "Advice"},
		{"pattern": "〜すぎる", "level": 4, "description": "Too much"},
		{"pattern": "〜やすい/にくい", "level": 4, "description": "Easy/difficult"},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"prompts": prompts,
	})
}
```

- [ ] **Step 4: Wire dojo routes**

```go
// Add to main.go
dojoHandler := handler.NewDojoHandler(llmService)

r.Route("/dojo", func(r chi.Router) {
    r.Use(appmiddleware.JWTAuth(cfg.JWTPrivateKey))
    r.Get("/prompts", dojoHandler.GetGrammarPrompts)
    r.Post("/evaluate", dojoHandler.EvaluateSentence)
})
```

- [ ] **Step 5: Test dojo endpoints**

```bash
# Get prompts
curl -H "Authorization: Bearer $token" \
  http://localhost:8080/api/v1/dojo/prompts

# Evaluate sentence
curl -N -X POST -H "Authorization: Bearer $token" \
  -H "Content-Type: application/json" \
  -d '{"grammar_pattern":"〜てもいい","sentence":"写真を撮ってもいいです","level":4}' \
  http://localhost:8080/api/v1/dojo/evaluate
```

**Expected:** SSE stream with JSON evaluation

- [ ] **Step 6: Commit**

```bash
git add -A
git commit -m "feat: sentence evaluator LLM endpoint for dojo"
```

---

## Task 2: Sentence Dojo Frontend

**Files:**
- Create: `jlpt-pwa/src/routes/dojo/+page.svelte`
- Create: `jlpt-pwa/src/lib/components/dojo/SentenceInput.svelte`
- Create: `jlpt-pwa/src/lib/components/dojo/EvaluationResult.svelte`

- [ ] **Step 1: Write sentence input component**

```svelte
<!-- src/lib/components/dojo/SentenceInput.svelte -->
<script lang="ts">
	import { createEventDispatcher } from 'svelte';

	export let grammarPattern: string;
	
	let sentence = '';
	const dispatch = createEventDispatcher();

	function submit() {
		if (sentence.trim()) {
			dispatch('submit', { sentence: sentence.trim() });
		}
	}

	function handleKeydown(e: KeyboardEvent) {
		if (e.key === 'Enter' && (e.metaKey || e.ctrlKey)) {
			submit();
		}
	}
</script>

<div class="space-y-4">
	<div class="bg-blue-50 p-4 rounded-lg">
		<div class="text-sm text-blue-600 mb-1">Practice this pattern:</div>
		<div class="text-2xl font-bold text-blue-900">{grammarPattern}</div>
	</div>

	<div>
		<label class="block text-sm font-medium text-gray-700 mb-2">
			Write a sentence using this pattern:
		</label>
		<textarea
			bind:value={sentence}
			on:keydown={handleKeydown}
			placeholder="Type your Japanese sentence here..."
			class="w-full h-32 px-4 py-3 border rounded-lg resize-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
		></textarea>
		<div class="text-sm text-gray-500 mt-1">
			Press Cmd/Ctrl + Enter to submit
		</div>
	</div>

	<button
		on:click={submit}
		disabled={!sentence.trim()}
		class="w-full bg-blue-600 text-white py-3 rounded-lg hover:bg-blue-700 disabled:opacity-50 disabled:cursor-not-allowed"
	>
		Submit for Evaluation
	</button>
</div>
```

- [ ] **Step 2: Write evaluation result component**

```svelte
<!-- src/lib/components/dojo/EvaluationResult.svelte -->
<script lang="ts">
	export let evaluation: {
		score: number;
		is_grammatically_correct: boolean;
		grammar_feedback: string;
		naturalness_feedback: string;
		corrected_sentence: string | null;
		encouragement: string;
	} | null = null;
	export let loading = false;

	$: stars = evaluation ? '★'.repeat(evaluation.score) + '☆'.repeat(5 - evaluation.score) : '';
</script>

<div class="mt-6">
	{#if loading}
		<div class="text-center py-8">
			<div class="animate-pulse space-y-4">
				<div class="h-4 bg-gray-200 rounded w-3/4 mx-auto"></div>
				<div class="h-4 bg-gray-200 rounded w-1/2 mx-auto"></div>
			</div>
		</div>
	{:else if evaluation}
		<div class="bg-white border rounded-lg p-6 shadow-sm" class:border-green-500={evaluation.is_grammatically_correct} class:border-red-500={!evaluation.is_grammatically_correct}>
			<!-- Score -->
			<div class="text-center mb-6">
				<div class="text-4xl mb-2">{stars}</div>
				<div class="text-sm text-gray-600">Score: {evaluation.score}/5</div>
			</div>

			<!-- Grammar -->
			<div class="mb-4">
				<h4 class="font-semibold text-gray-700 mb-2">Grammar Feedback</h4>
				<p class="text-gray-600">{evaluation.grammar_feedback}</p>
			</div>

			<!-- Naturalness -->
			<div class="mb-4">
				<h4 class="font-semibold text-gray-700 mb-2">Naturalness</h4>
				<p class="text-gray-600">{evaluation.naturalness_feedback}</p>
			</div>

			<!-- Correction -->
			{#if evaluation.corrected_sentence}
				<div class="mb-4 bg-yellow-50 p-4 rounded">
					<h4 class="font-semibold text-yellow-800 mb-2">Suggested Correction</h4>
					<p class="text-lg text-yellow-900">{evaluation.corrected_sentence}</p>
				</div>
			{/if}

			<!-- Encouragement -->
			<div class="text-center pt-4 border-t">
				<p class="text-lg font-medium text-green-700">{evaluation.encouragement}</p>
			</div>
		</div>
	{/if}
</div>
```

- [ ] **Step 3: Write dojo page**

```svelte
<!-- src/routes/dojo/+page.svelte -->
<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { auth } from '$lib/stores/auth';
	import { apiFetch } from '$lib/api/client';
	import SentenceInput from '$lib/components/dojo/SentenceInput.svelte';
	import EvaluationResult from '$lib/components/dojo/EvaluationResult.svelte';

	interface GrammarPrompt {
		pattern: string;
		level: number;
		description: string;
	}

	let prompts: GrammarPrompt[] = [];
	let selectedPrompt: GrammarPrompt | null = null;
	let loading = false;
	let evaluation: any = null;
	let evaluating = false;

	onMount(async () => {
		if (!$auth.isAuthenticated) {
			goto('/auth/login');
			return;
		}

		try {
			const response = await apiFetch('/dojo/prompts');
			prompts = response.prompts;
			// Select random prompt matching user's level
			const levelPrompts = prompts.filter(p => p.level <= ($auth.user?.jlpt_level || 5));
			selectedPrompt = levelPrompts[Math.floor(Math.random() * levelPrompts.length)];
		} catch (e) {
			console.error('Failed to load prompts:', e);
		}
	});

	async function handleSubmit(event: CustomEvent) {
		const { sentence } = event.detail;
		evaluating = true;
		evaluation = null;

		try {
			const response = await fetch('http://localhost:8080/api/v1/dojo/evaluate', {
				method: 'POST',
				headers: {
					'Content-Type': 'application/json',
					'Authorization': `Bearer ${localStorage.getItem('access_token')}`
				},
				body: JSON.stringify({
					grammar_pattern: selectedPrompt?.pattern,
					sentence,
					level: $auth.user?.jlpt_level || 5
				})
			});

			const reader = response.body?.getReader();
			const decoder = new TextDecoder();
			let content = '';

			while (reader) {
				const { done, value } = await reader.read();
				if (done) break;

				const chunk = decoder.decode(value);
				const lines = chunk.split('\n');

				for (const line of lines) {
					if (line.startsWith('data: ')) {
						const data = line.slice(6);
						if (data !== '[DONE]') {
							content += data;
							try {
								evaluation = JSON.parse(content);
							} catch (e) {
								// Not complete yet
							}
						}
					}
				}
			}
		} catch (e) {
			console.error('Failed to evaluate:', e);
		} finally {
			evaluating = false;
		}
	}

	function nextPrompt() {
		const levelPrompts = prompts.filter(p => p.level <= ($auth.user?.jlpt_level || 5));
		selectedPrompt = levelPrompts[Math.floor(Math.random() * levelPrompts.length)];
		evaluation = null;
	}
</script>

<div class="max-w-2xl mx-auto py-8">
	<h1 class="text-2xl font-bold mb-2">Sentence Dojo</h1>
	<p class="text-gray-600 mb-8">Practice writing Japanese sentences and get AI feedback</p>

	{#if selectedPrompt}
		<SentenceInput
			grammarPattern={selectedPrompt.pattern}
			on:submit={handleSubmit}
		/>

		<EvaluationResult {evaluation} loading={evaluating} />

		{#if evaluation}
			<button
				on:click={nextPrompt}
				class="mt-6 w-full bg-green-600 text-white py-3 rounded-lg hover:bg-green-700"
			>
				Try Another Pattern
			</button>
		{/if}
	{:else}
		<div class="text-center py-10">Loading...</div>
	{/if}
</div>
```

- [ ] **Step 4: Test dojo flow**

Navigate to http://localhost:5173/dojo and verify:
- Grammar prompts load
- Sentence can be submitted
- Evaluation streams in
- Score and feedback display
- Next pattern button works

- [ ] **Step 5: Commit**

```bash
git add -A
git commit -m "feat: Sentence Dojo frontend with writing and AI evaluation"
```

---

## Task 3: TTS Provider Abstraction

**Files:**
- Create: `jlpt-api/internal/service/tts_service.go`
- Create: `jlpt-api/internal/service/tts_voicevox.go`
- Create: `jlpt-api/internal/service/tts_google.go`

- [ ] **Step 1: Define TTS interface**

```go
// internal/service/tts_service.go
package service

import (
	"context"
	"fmt"
	"time"
)

type TTSProvider interface {
	Synthesize(ctx context.Context, req TTSRequest) (*TTSResult, error)
	AvailableVoices() []Voice
}

type TTSRequest struct {
	Text    string
	VoiceID string
	Speed   float64 // 0.5 - 2.0
	Format  string  // "mp3" | "wav" | "ogg"
}

type TTSResult struct {
	Audio    []byte
	Duration time.Duration
	Format   string
}

type Voice struct {
	ID     string
	Name   string
	Gender string // "male" | "female"
	Age    string // "child" | "young_adult" | "adult" | "elderly"
	Style  string // "normal" | "cheerful" | "serious"
}

var voiceProfiles = map[string]map[string]string{
	"voicevox": {
		"female_young":  "3",  // ずんだもん
		"female_adult":  "1",  // 四国めたん
		"male_young":    "13", // 青山龍星
		"male_adult":    "2",  // 玄野武宏
	},
}

type TTSService struct {
	provider TTSProvider
	baseURL  string
}

func NewTTSService(providerType string, baseURL string) (*TTSService, error) {
	var provider TTSProvider
	var err error

	switch providerType {
	case "voicevox":
		provider, err = NewVoicevoxProvider(baseURL)
	case "google":
		provider, err = NewGoogleTTSProvider()
	default:
		return nil, fmt.Errorf("unknown TTS provider: %s", providerType)
	}

	if err != nil {
		return nil, err
	}

	return &TTSService{
		provider: provider,
		baseURL:  baseURL,
	}, nil
}

func (s *TTSService) SynthesizeLine(ctx context.Context, text, voiceProfile string, speed float64) (*TTSResult, error) {
	voices := s.provider.AvailableVoices()
	var selectedVoice Voice

	// Map profile to voice
	for _, v := range voices {
		if matchesProfile(v, voiceProfile) {
			selectedVoice = v
			break
		}
	}

	return s.provider.Synthesize(ctx, TTSRequest{
		Text:    text,
		VoiceID: selectedVoice.ID,
		Speed:   speed,
		Format:  "mp3",
	})
}

func matchesProfile(voice Voice, profile string) bool {
	// Simple matching logic
	return voice.Gender == profile || voice.Age == profile
}
```

- [ ] **Step 2: Implement VOICEVOX provider**

```go
// internal/service/tts_voicevox.go
package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

type VoicevoxProvider struct {
	baseURL string
	client  *http.Client
}

func NewVoicevoxProvider(baseURL string) (*VoicevoxProvider, error) {
	return &VoicevoxProvider{
		baseURL: baseURL,
		client:  &http.Client{Timeout: 30 * time.Second},
	}, nil
}

func (v *VoicevoxProvider) AvailableVoices() []Voice {
	// VOICEVOX speaker list - hardcoded for now
	return []Voice{
		{ID: "3", Name: "ずんだもん", Gender: "female", Age: "young_adult"},
		{ID: "1", Name: "四国めたん", Gender: "female", Age: "adult"},
		{ID: "13", Name: "青山龍星", Gender: "male", Age: "young_adult"},
		{ID: "2", Name: "玄野武宏", Gender: "male", Age: "adult"},
	}
}

func (v *VoicevoxProvider) Synthesize(ctx context.Context, req TTSRequest) (*TTSResult, error) {
	// 1. Get audio query
	queryURL := fmt.Sprintf("%s/audio_query?text=%s&speaker=%s",
		v.baseURL, url.QueryEscape(req.Text), req.VoiceID)

	httpReq, _ := http.NewRequestWithContext(ctx, "POST", queryURL, nil)
	queryResp, err := v.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("audio_query failed: %w", err)
	}
	defer queryResp.Body.Close()

	if queryResp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("audio_query returned %d", queryResp.StatusCode)
	}

	var queryData map[string]interface{}
	if err := json.NewDecoder(queryResp.Body).Decode(&queryData); err != nil {
		return nil, err
	}

	// Adjust speed if needed
	if req.Speed != 1.0 {
		queryData["speedScale"] = req.Speed
	}

	// 2. Synthesize
	synthBody, _ := json.Marshal(queryData)
	synthURL := fmt.Sprintf("%s/synthesis?speaker=%s", v.baseURL, req.VoiceID)

	synthReq, _ := http.NewRequestWithContext(ctx, "POST", synthURL, bytes.NewReader(synthBody))
	synthReq.Header.Set("Content-Type", "application/json")

	synthResp, err := v.client.Do(synthReq)
	if err != nil {
		return nil, fmt.Errorf("synthesis failed: %w", err)
	}
	defer synthResp.Body.Close()

	if synthResp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("synthesis returned %d", synthResp.StatusCode)
	}

	audio, err := io.ReadAll(synthResp.Body)
	if err != nil {
		return nil, err
	}

	// Estimate duration (rough: ~5 chars per second at normal speed)
	duration := time.Duration(float64(len([]rune(req.Text)))*200) * time.Millisecond
	duration = time.Duration(float64(duration) / req.Speed)

	return &TTSResult{
		Audio:    audio,
		Duration: duration,
		Format:   "wav",
	}, nil
}
```

- [ ] **Step 3: Create Google TTS stub (for production)**

```go
// internal/service/tts_google.go
package service

import (
	"context"
	"fmt"
)

type GoogleTTSProvider struct {
	// Add Google Cloud client here
}

func NewGoogleTTSProvider() (*GoogleTTSProvider, error) {
	return nil, fmt.Errorf("Google TTS not yet implemented")
}

func (g *GoogleTTSProvider) AvailableVoices() []Voice {
	return []Voice{
		{ID: "ja-JP-Neural2-B", Name: "Japanese Female 1", Gender: "female", Age: "adult"},
		{ID: "ja-JP-Wavenet-D", Name: "Japanese Male 1", Gender: "male", Age: "adult"},
	}
}

func (g *GoogleTTSProvider) Synthesize(ctx context.Context, req TTSRequest) (*TTSResult, error) {
	return nil, fmt.Errorf("Google TTS not yet implemented")
}
```

- [ ] **Step 4: Commit**

```bash
git add -A
git commit -m "feat: TTS provider abstraction with VOICEVOX implementation"
```

---

## Task 4: Listening Script Generator

**Files:**
- Modify: `jlpt-api/internal/service/prompts.go` (add listening script prompt)
- Modify: `jlpt-api/internal/service/llm_service.go` (add script generation)
- Create: `jlpt-api/internal/handler/listening.go`

- [ ] **Step 1: Add listening script prompt**

```go
// Add to internal/service/prompts.go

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
```

- [ ] **Step 2: Add listening script generation**

```go
// Add to internal/service/llm_service.go

type ListeningScript struct {
	Setting          string         `json:"setting"`
	Speakers         []Speaker      `json:"speakers"`
	Lines            []Line         `json:"lines"`
	Question         Question       `json:"question"`
	VocabHighlights  []VocabHighlight `json:"vocab_highlights"`
	GrammarInContext []GrammarContext `json:"grammar_in_context"`
}

type Speaker struct {
	ID     string `json:"id"`
	Role   string `json:"role"`
	Gender string `json:"gender"`
	Age    string `json:"age"`
}

type Line struct {
	Speaker string `json:"speaker"`
	Jp      string `json:"jp"`
	En      string `json:"en"`
	Notes   string `json:"notes"`
}

type Question struct {
	Jp      string         `json:"jp"`
	En      string         `json:"en"`
	Options []Option       `json:"options"`
}

type Option struct {
	Text      string `json:"text"`
	IsCorrect bool   `json:"is_correct"`
}

type VocabHighlight struct {
	Word    string `json:"word"`
	Reading string `json:"reading"`
	Meaning string `json:"meaning"`
}

type GrammarContext struct {
	Pattern     string `json:"pattern"`
	LineIndex   int    `json:"line_index"`
	Explanation string `json:"explanation"`
}

func (s *LLMService) GenerateListeningScript(
	ctx context.Context,
	params ListeningParams,
) (*ListeningScript, error) {
	systemPrompt := "You are an expert JLPT listening exercise creator. Generate realistic dialogues with natural Japanese."
	userPrompt := s.prompts.GenerateListeningScript(params)

	cacheKey := s.buildCacheKey("listening", userPrompt)

	// Check cache
	if cached, err := s.redis.Get(ctx, cacheKey).Result(); err == nil {
		var script ListeningScript
		if err := json.Unmarshal([]byte(cached), &script); err == nil {
			return &script, nil
		}
	}

	// Non-streaming for batch generation
	resp, err := s.provider.Completion(ctx, anyllm.CompletionParams{
		Model: "gpt-4o-mini", // Cheaper model for generation
		Messages: []anyllm.Message{
			{Role: anyllm.RoleSystem, Content: systemPrompt},
			{Role: anyllm.RoleUser, Content: userPrompt},
		},
		MaxTokens:   800,
		Temperature: ptr(0.7),
	})
	if err != nil {
		return nil, err
	}

	content := resp.Choices[0].Message.Content
	
	// Parse JSON
	var script ListeningScript
	if err := json.Unmarshal([]byte(content), &script); err != nil {
		return nil, fmt.Errorf("failed to parse script: %w", err)
	}

	// Cache for 30 days
	s.redis.Set(ctx, cacheKey, content, 30*24*time.Hour)

	return &script, nil
}
```

- [ ] **Step 3: Create listening exercises migration**

```sql
-- internal/db/migrations/004_listening_exercises.sql

CREATE TABLE listening_exercises (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  jlpt_level      SMALLINT NOT NULL CHECK (jlpt_level BETWEEN 1 AND 5),
  task_type       TEXT NOT NULL CHECK (task_type IN (
    'topic_comprehension',
    'key_point',
    'general_comprehension',
    'quick_response'
  )),
  script          JSONB NOT NULL,
  question        JSONB NOT NULL,
  audio_url       TEXT,
  line_audio_urls TEXT[],
  duration_ms     INT,
  vocab_targets   TEXT[],
  grammar_targets TEXT[],
  reviewed        BOOLEAN DEFAULT false,
  created_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX listening_level_type_idx ON listening_exercises(jlpt_level, task_type);
```

- [ ] **Step 4: Create listening handler**

```go
// internal/handler/listening.go
package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/jlpt-pwa/jlpt-api/internal/service"
	appmiddleware "github.com/jlpt-pwa/jlpt-api/internal/middleware"
)

type ListeningHandler struct {
	llmService *service.LLMService
	ttsService *service.TTSService
	db         *generated.Queries
}

func NewListeningHandler(llmService *service.LLMService, ttsService *service.TTSService, db *generated.Queries) *ListeningHandler {
	return &ListeningHandler{
		llmService: llmService,
		ttsService: ttsService,
		db:         db,
	}
}

type generateExerciseRequest struct {
	Level         int      `json:"level"`
	TaskType      string   `json:"task_type"`
	Setting       string   `json:"setting"`
	TargetGrammar []string `json:"target_grammar"`
	TargetVocab   []string `json:"target_vocab"`
}

func (h *ListeningHandler) GenerateExercise(w http.ResponseWriter, r *http.Request) {
	user, ok := appmiddleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	_ = user

	var req generateExerciseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	params := service.ListeningParams{
		Level:         req.Level,
		TaskType:      req.TaskType,
		Setting:       req.Setting,
		TargetGrammar: req.TargetGrammar,
		TargetVocab:   req.TargetVocab,
		LineCount:     8,
	}

	// Generate script via LLM
	script, err := h.llmService.GenerateListeningScript(r.Context(), params)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// TODO: Generate audio via TTS (Phase 3 continued)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(script)
}

func (h *ListeningHandler) ListExercises(w http.ResponseWriter, r *http.Request) {
	levelStr := r.URL.Query().Get("level")
	level, _ := strconv.Atoi(levelStr)

	taskType := r.URL.Query().Get("task_type")

	// Query from database
	exercises, err := h.db.GetListeningExercises(r.Context(), generated.GetListeningExercisesParams{
		JlptLevel: int16(level),
		TaskType:  taskType,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(exercises)
}
```

- [ ] **Step 5: Add listening queries**

```sql
-- internal/db/queries/listening.sql

-- name: CreateListeningExercise :one
INSERT INTO listening_exercises (jlpt_level, task_type, script, question, vocab_targets, grammar_targets)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetListeningExercises :many
SELECT * FROM listening_exercises 
WHERE ($1 = 0 OR jlpt_level = $1) 
AND ($2 = '' OR task_type = $2)
AND reviewed = true
ORDER BY created_at DESC
LIMIT 50;

-- name: GetListeningExercise :one
SELECT * FROM listening_exercises WHERE id = $1;

-- name: UpdateListeningExerciseAudio :exec
UPDATE listening_exercises 
SET audio_url = $2, line_audio_urls = $3, duration_ms = $4
WHERE id = $1;
```

- [ ] **Step 6: Wire listening routes**

```go
// Add to main.go
listeningHandler := handler.NewListeningHandler(llmService, ttsService, queries)

r.Route("/listening", func(r chi.Router) {
    r.Use(appmiddleware.JWTAuth(cfg.JWTPrivateKey))
    r.Get("/exercises", listeningHandler.ListExercises)
    r.Get("/exercises/{id}", listeningHandler.GetExercise)
})

r.Route("/llm", func(r chi.Router) {
    r.Use(appmiddleware.JWTAuth(cfg.JWTPrivateKey))
    r.Get("/explain", llmHandler.ExplainAnswer)
    r.Post("/plan", planHandler.GeneratePlan)
    r.Post("/listening", listeningHandler.GenerateExercise)
})
```

- [ ] **Step 7: Regenerate sqlc and run migrations**

```bash
cd jlpt-api
migrate -path internal/db/migrations -database "$DATABASE_URL" up
sqlc generate
```

- [ ] **Step 8: Test listening generation**

```bash
curl -X POST -H "Authorization: Bearer $token" \
  -H "Content-Type: application/json" \
  -d '{"level":4,"task_type":"topic_comprehension","setting":"restaurant","target_grammar":["〜てもいい"],"target_vocab":["注文","メニュー"]}' \
  http://localhost:8080/api/v1/llm/listening
```

**Expected:** JSON with generated dialogue script

- [ ] **Step 9: Commit**

```bash
git add -A
git commit -m "feat: listening script generator with dialogue structure"
```

---

## Task 5: Audio Pipeline and Stitching

**Files:**
- Create: `jlpt-api/internal/service/audio_pipeline.go`
- Modify: `jlpt-api/internal/handler/listening.go` (add audio generation)

- [ ] **Step 1: Create audio pipeline service**

```go
// internal/service/audio_pipeline.go
package service

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type AudioPipeline struct {
	ttsService *TTSService
	storageDir string
}

func NewAudioPipeline(ttsService *TTSService, storageDir string) *AudioPipeline {
	return &AudioPipeline{
		ttsService: ttsService,
		storageDir: storageDir,
	}
}

type LineAudio struct {
	LineIndex  int
	AudioData  []byte
	Duration   time.Duration
	SpeakerID  string
}

type ExerciseAudio struct {
	FullAudioURL    string
	LineAudioURLs   []string
	TotalDuration   time.Duration
}

func (p *AudioPipeline) GenerateExerciseAudio(
	ctx context.Context,
	exerciseID string,
	script *ListeningScript,
) (*ExerciseAudio, error) {
	// Assign voices to speakers
	speakerVoices := p.assignVoices(script.Speakers)

	// Generate audio for each line
	var lineAudios []LineAudio
	var totalDuration time.Duration

	for i, line := range script.Lines {
		voice := speakerVoices[line.Speaker]
		
		result, err := p.ttsService.SynthesizeLine(ctx, line.Jp, voice, 1.0)
		if err != nil {
			return nil, fmt.Errorf("failed to synthesize line %d: %w", i, err)
		}

		lineAudios = append(lineAudios, LineAudio{
			LineIndex: i,
			AudioData: result.Audio,
			Duration:  result.Duration,
			SpeakerID: line.Speaker,
		})
		
		totalDuration += result.Duration
		// Add pause between lines (300-500ms)
		totalDuration += 400 * time.Millisecond
	}

	// Save individual line audio files
	var lineURLs []string
	for _, la := range lineAudios {
		filename := fmt.Sprintf("%s_line_%d.wav", exerciseID, la.LineIndex)
		filepath := filepath.Join(p.storageDir, filename)
		
		if err := os.WriteFile(filepath, la.AudioData, 0644); err != nil {
			return nil, err
		}
		
		lineURLs = append(lineURLs, "/audio/"+filename)
	}

	// Stitch audio with pauses (simplified - in production use audio library)
	fullAudio := p.stitchAudio(lineAudios)
	fullFilename := fmt.Sprintf("%s_full.wav", exerciseID)
	fullFilepath := filepath.Join(p.storageDir, fullFilename)
	
	if err := os.WriteFile(fullFilepath, fullAudio, 0644); err != nil {
		return nil, err
	}

	return &ExerciseAudio{
		FullAudioURL:  "/audio/" + fullFilename,
		LineAudioURLs: lineURLs,
		TotalDuration: totalDuration,
	}, nil
}

func (p *AudioPipeline) assignVoices(speakers []Speaker) map[string]string {
	// Simple voice assignment based on gender
	voiceMap := make(map[string]string)
	voiceIndex := map[string]int{"female": 0, "male": 0}
	
	femaleVoices := []string{"female_young", "female_adult"}
	maleVoices := []string{"male_young", "male_adult"}
	
	for _, speaker := range speakers {
		if speaker.Gender == "female" {
			voiceMap[speaker.ID] = femaleVoices[voiceIndex["female"]%len(femaleVoices)]
			voiceIndex["female"]++
		} else {
			voiceMap[speaker.ID] = maleVoices[voiceIndex["male"]%len(maleVoices)]
			voiceIndex["male"]++
		}
	}
	
	return voiceMap
}

func (p *AudioPipeline) stitchAudio(lineAudios []LineAudio) []byte {
	// Simplified: just concatenate
	// In production, use proper audio stitching with silence gaps
	var buf bytes.Buffer
	for _, la := range lineAudios {
		buf.Write(la.AudioData)
		// Add silence placeholder (real implementation needs proper audio library)
	}
	return buf.Bytes()
}
```

- [ ] **Step 2: Update listening handler to generate audio**

```go
// Add to internal/handler/listening.go

type AudioPipeline interface {
	GenerateExerciseAudio(ctx context.Context, exerciseID string, script *service.ListeningScript) (*service.ExerciseAudio, error)
}

func (h *ListeningHandler) GenerateExerciseWithAudio(w http.ResponseWriter, r *http.Request) {
	// ... existing generation code ...

	// Generate audio
	exerciseID := uuid.New().String()
	audio, err := h.audioPipeline.GenerateExerciseAudio(r.Context(), exerciseID, script)
	if err != nil {
		// Log error but still return script
		fmt.Printf("Audio generation failed: %v\n", err)
	}

	// Save exercise to database with audio URLs
	// ... save to DB ...

	response := map[string]interface{}{
		"exercise_id":     exerciseID,
		"script":          script,
		"audio":           audio,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
```

- [ ] **Step 3: Add audio serving endpoint**

```go
// Add static file serving for audio
r.Route("/audio", func(r chi.Router) {
    r.Use(appmiddleware.JWTAuth(cfg.JWTPrivateKey))
    r.Get("/{filename}", func(w http.ResponseWriter, r *http.Request) {
        filename := chi.URLParam(r, "filename")
        filepath := filepath.Join(audioStorageDir, filename)
        http.ServeFile(w, r, filepath)
    })
})
```

- [ ] **Step 4: Commit**

```bash
git add -A
git commit -m "feat: audio pipeline with TTS synthesis and file storage"
```

---

## Task 6: Listening Lab Frontend

**Files:**
- Create: `jlpt-pwa/src/routes/listening/+page.svelte`
- Create: `jlpt-pwa/src/lib/components/listening/AudioPlayer.svelte`
- Create: `jlpt-pwa/src/lib/components/listening/Transcript.svelte`
- Create: `jlpt-pwa/src/lib/components/listening/ComprehensionQuestion.svelte`

- [ ] **Step 1: Write audio player component**

```svelte
<!-- src/lib/components/listening/AudioPlayer.svelte -->
<script lang="ts">
	import { onMount, onDestroy } from 'svelte';

	export let audioUrl: string;
	export let speed = 1.0;
	export let mode: 'practice' | 'exam' = 'practice';

	let audio: HTMLAudioElement;
	let isPlaying = false;
	let currentTime = 0;
	let duration = 0;
	let playCount = 0;

	onMount(() => {
		audio = new Audio(audioUrl);
		audio.addEventListener('loadedmetadata', () => {
			duration = audio.duration;
		});
		audio.addEventListener('timeupdate', () => {
			currentTime = audio.currentTime;
		});
		audio.addEventListener('ended', () => {
			isPlaying = false;
			playCount++;
		});
		audio.playbackRate = speed;
	});

	onDestroy(() => {
		if (audio) {
			audio.pause();
			audio.src = '';
		}
	});

	function togglePlay() {
		if (isPlaying) {
			audio.pause();
		} else {
			audio.play();
		}
		isPlaying = !isPlaying;
	}

	function setSpeed(newSpeed: number) {
		speed = newSpeed;
		if (audio) {
			audio.playbackRate = speed;
		}
	}

	$: if (audio && speed !== audio.playbackRate) {
		audio.playbackRate = speed;
	}
</script>

<div class="bg-gray-900 text-white p-6 rounded-lg">
	<div class="flex items-center gap-4 mb-4">
		<button
			on:click={togglePlay}
			class="w-12 h-12 bg-blue-600 rounded-full flex items-center justify-center hover:bg-blue-700"
		>
			{#if isPlaying}
				<svg class="w-6 h-6" fill="currentColor" viewBox="0 0 24 24">
					<path d="M6 4h4v16H6V4zm8 0h4v16h-4V4z"/>
				</svg>
			{:else}
				<svg class="w-6 h-6" fill="currentColor" viewBox="0 0 24 24">
					<path d="M8 5v14l11-7z"/>
				</svg>
			{/if}
		</button>

		<div class="flex-1">
			<div class="h-2 bg-gray-700 rounded-full overflow-hidden">
				<div 
					class="h-full bg-blue-500 transition-all"
					style="width: {(currentTime / duration) * 100}%"
				></div>
			</div>
			<div class="flex justify-between text-sm mt-1 text-gray-400">
				<span>{Math.floor(currentTime)}s</span>
				<span>{Math.floor(duration)}s</span>
			</div>
		</div>
	</div>

	{#if mode === 'practice'}
		<div class="flex gap-2 justify-center">
			{#each [0.75, 1.0, 1.25] as s}
				<button
					on:click={() => setSpeed(s)}
					class="px-3 py-1 rounded {speed === s ? 'bg-blue-600' : 'bg-gray-700'} text-sm"
				>
					{s}x
				</button>
			{/each}
		</div>
	{/if}

	{#if mode === 'exam'}
		<div class="text-center text-sm text-gray-400">
			Plays: {playCount}/2
		</div>
	{/if}
</div>
```

- [ ] **Step 2: Write transcript component**

```svelte
<!-- src/lib/components/listening/Transcript.svelte -->
<script lang="ts">
	import { createEventDispatcher } from 'svelte';

	export let lines: Array<{
		speaker: string;
		jp: string;
		en: string;
	}> = [];
	export let activeLine: number = -1;
	export let showEnglish = false;

	const dispatch = createEventDispatcher();

	function onLineClick(index: number) {
		dispatch('linetap', { index });
	}
</script>

<div class="bg-white border rounded-lg p-4 space-y-2">
	{#each lines as line, index}
		<div 
			class="p-3 rounded cursor-pointer transition {activeLine === index ? 'bg-blue-100' : 'hover:bg-gray-50'}"
			on:click={() => onLineClick(index)}
		>
			<div class="flex items-baseline gap-2">
				<span class="font-semibold text-blue-600 min-w-[2rem]">{line.speaker}</span>
				<span class="text-lg">{line.jp}</span>
			</div>
			{#if showEnglish}
				<div class="text-gray-600 mt-1 text-sm ml-8">{line.en}</div>
			{/if}
		</div>
	{/each}
</div>
```

- [ ] **Step 3: Write comprehension question component**

```svelte
<!-- src/lib/components/listening/ComprehensionQuestion.svelte -->
<script lang="ts">
	import { createEventDispatcher } from 'svelte';

	export let question: {
		jp: string;
		en: string;
		options: Array<{ text: string; is_correct: boolean }>;
	};
	export let disabled = false;
	export let answered = false;
	export let selectedOption: number | null = null;

	const dispatch = createEventDispatcher();

	function selectOption(index: number) {
		if (disabled || answered) return;
		dispatch('answer', { index });
	}
</script>

<div class="bg-white border rounded-lg p-6">
	<div class="mb-6">
		<div class="text-lg font-medium mb-2">{question.jp}</div>
		<div class="text-gray-600">{question.en}</div>
	</div>

	<div class="space-y-3">
		{#each question.options as option, index}
			<button
				on:click={() => selectOption(index)}
				disabled={disabled || answered}
				class="w-full p-4 text-left border rounded-lg transition {answered && option.is_correct ? 'bg-green-100 border-green-500' : ''} {answered && selectedOption === index && !option.is_correct ? 'bg-red-100 border-red-500' : ''} {!answered ? 'hover:bg-gray-50' : ''}"
			>
				<span class="font-semibold mr-2">{String.fromCharCode(65 + index)}.</span>
				{option.text}
			</button>
		{/each}
	</div>
</div>
```

- [ ] **Step 4: Write listening page**

```svelte
<!-- src/routes/listening/+page.svelte -->
<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { auth } from '$lib/stores/auth';
	import { apiFetch } from '$lib/api/client';
	import AudioPlayer from '$lib/components/listening/AudioPlayer.svelte';
	import Transcript from '$lib/components/listening/Transcript.svelte';
	import ComprehensionQuestion from '$lib/components/listening/ComprehensionQuestion.svelte';

	let exercises: any[] = [];
	let currentExercise: any = null;
	let loading = true;
	let mode: 'practice' | 'exam' = 'practice';
	let showTranscript = false;
	let currentLine = -1;
	let answered = false;
	let selectedOption: number | null = null;

	onMount(async () => {
		if (!$auth.isAuthenticated) {
			goto('/auth/login');
			return;
		}

		await loadExercises();
	});

	async function loadExercises() {
		try {
			const response = await apiFetch('/listening/exercises?level=4');
			exercises = response;
			if (exercises.length > 0) {
				currentExercise = exercises[0];
			}
		} catch (e) {
			console.error('Failed to load exercises:', e);
		} finally {
			loading = false;
		}
	}

	function handleAnswer(event: CustomEvent) {
		selectedOption = event.detail.index;
		answered = true;
		if (mode === 'practice') {
			showTranscript = true;
		}
	}

	function nextExercise() {
		const currentIndex = exercises.indexOf(currentExercise);
		if (currentIndex < exercises.length - 1) {
			currentExercise = exercises[currentIndex + 1];
			answered = false;
			selectedOption = null;
			showTranscript = false;
		}
	}
</script>

<div class="max-w-4xl mx-auto py-8">
	<h1 class="text-2xl font-bold mb-6">Listening Lab</h1>

	<!-- Mode selector -->
	<div class="flex gap-2 mb-6">
		<button
			on:click={() => mode = 'practice'}
			class="px-4 py-2 rounded {mode === 'practice' ? 'bg-blue-600 text-white' : 'bg-gray-200'}"
		>
			Practice Mode
		</button>
		<button
			on:click={() => mode = 'exam'}
			class="px-4 py-2 rounded {mode === 'exam' ? 'bg-blue-600 text-white' : 'bg-gray-200'}"
		>
			Exam Mode
		</button>
	</div>

	{#if loading}
		<div class="text-center py-10">Loading exercises...</div>
	{:else if currentExercise}
		<div class="space-y-6">
			{#if currentExercise.audio_url}
				<AudioPlayer
					audioUrl={currentExercise.audio_url}
					{mode}
				/>
			{/if}

			{#if mode === 'practice'}
				<div class="flex gap-2">
					<button
						on:click={() => showTranscript = !showTranscript}
						class="px-4 py-2 border rounded hover:bg-gray-50"
					>
						{showTranscript ? 'Hide' : 'Show'} Transcript
					</button>
				</div>

				{#if showTranscript}
					<Transcript
						lines={currentExercise.script.lines}
						activeLine={currentLine}
						showEnglish={answered}
					/>
				{/if}
			{/if}

			{#if mode === 'exam' && answered}
				<Transcript
					lines={currentExercise.script.lines}
					activeLine={-1}
					showEnglish={true}
				/>
			{/if}

			<ComprehensionQuestion
				question={currentExercise.question}
				disabled={mode === 'exam' && !answered}
				{answered}
				{selectedOption}
				on:answer={handleAnswer}
			/>

			{#if answered}
				<button
					on:click={nextExercise}
					class="w-full bg-green-600 text-white py-3 rounded-lg hover:bg-green-700"
				>
					Next Exercise
				</button>
			{/if}
		</div>
	{:else}
		<div class="text-center py-10">
			<p class="text-gray-600">No exercises available yet.</p>
		</div>
	{/if}
</div>
```

- [ ] **Step 5: Test listening lab**

Navigate to http://localhost:5173/listening and verify:
- Exercises list
- Audio player controls
- Speed adjustment in practice mode
- Transcript toggle
- Question answering
- Correct/incorrect feedback

- [ ] **Step 6: Commit**

```bash
git add -A
git commit -m "feat: Listening Lab frontend with audio player and transcript"
```

---

## Task 7: N2 Content Seeding

**Files:**
- Create: `jlpt-api/data/grammar_n2.csv`
- Modify: `jlpt-api/cmd/seed/main.go`

- [ ] **Step 1: Create N2 grammar CSV**

```csv
# data/grammar_n2.csv (abbreviated - ~200 patterns)
jlpt_level,pattern,meaning_en,explanation,example_jp,example_en,notes
2,〜がち,tend to / prone to,Tendency toward negative things,年を取ると、忘れがちになる。,When you get old you tend to forget.,Only for negative tendencies
2,〜っぽい,-ish / quite / tendency,Characteristic or tendency,子供っぽい行動,Childish behavior,Can be negative
2,〜気味,slightly / -ish,Slight condition,風邪気味で、今日は休みます。,I'm feeling slightly sick so I'll rest today.,For temporary conditions
2,〜げ,appearing / seeming,Appearance of emotion,悲しげな顔,sad-looking face,Emotional appearance only
2,〜がたい,hard to / difficult to,Difficult to do,信じがたい話,a hard-to-believe story,Expresses difficulty
2,〜にくい,hard to / difficult to,Difficult to do (physical),このペンは書きにくい。,This pen is hard to write with.,Physical difficulty
2,〜やすい,easy to / prone to,Easy to do (physical),このボタンは外れやすい。,This button comes off easily.,Physical tendency
2,〜かねない,might / there is a risk,Potential negative outcome,うそをつくと、信用を失いかねない。,If you lie you might lose trust.,Risk/worry
2,〜かねる,cannot / having difficulty,Unable to do (polite),承知しかねます。,I cannot accept that.,Polite refusal
2,〜ずにはいられない,cannot help but,Emotional compulsion,彼の話を聞いて、笑わずにはいられなかった。,Hearing his story I couldn't help but laugh.,Emotional inability to stop
2,〜ないことには,without doing / unless,Prerequisite,行かないことにはわからない。,You won't know unless you go.,Necessary condition
2,〜ないことはない,not impossible / might,Soft possibility,できないことはない。,It's not impossible (you might be able to).,Double negative for soft possibility
2,〜ずにはすまない,must / have to,Strong obligation,責任を取らずにはすまない。,I must take responsibility.,Cannot get away without doing
2,〜を余儀なくされる,forced to / compelled,External compulsion,悪天候で中止を余儀なくされた。,Bad weather forced us to cancel.,External circumstances force action
2,〜を禁じえない,cannot help but feel,Emotional response,感動を禁じえない。,I cannot help but be moved.,Emotional inevitability
2,〜にたえない,unworthy of / cannot bear,Emotional inability,批判にたえない作品,work unworthy of criticism,Too much to bear emotionally
2,〜にたえる,worthwhile / can bear,Worthy of,見るにたえる絵, painting worth seeing,Worthwhile action
2,〜べき,should / ought to,Strong obligation/expectation,もっと勉強すべきだ。,You should study more.,Moral/social obligation
2,〜べきではない,should not,Strong prohibition,人を欺くべきではない。,You should not deceive people.,Moral prohibition
2,〜ものだ,should / ought to,General truth/advice,親の言うことを聞くものだ。,You should listen to your parents.,General advice
2,〜ものではない,should not,General prohibition,人の失敗を笑うものではない。,You shouldn't laugh at others' failures.,General prohibition
2,〜ものか,definitely not / how could,Strong denial,そんなことはあるものか。,How could that happen?!,Rhetorical strong denial
2,〜（よ）うものなら,if one were to,Strong consequence,遅刻しようものなら、クビだ。,If you're late you'll be fired.,Warning/threat
2,〜ともなると / ともなれば,when it comes to / if,High level condition,彼ともなると、話が違う。,When it comes to him the story is different.,For important/high-level cases
2,〜だけのことはある,worth / there is a reason,Worthwhile characteristic,名門校だけのことはある。,As expected from a prestigious school.,Recognition of value
2,〜だけあって,precisely because / as expected of,Expected characteristic,プロだけあって、上手だ。,As expected of a pro he's skilled.,Positive expectation confirmed
2,〜ながら（も）,although / while,Strong contrast,貧しながらも、幸せに暮らした。,Although poor they lived happily.,Emphatic contrast
2,〜つつ,while / although,Formal contrast,知りつつ、黙っていた。,Although I knew I remained silent.,More formal than ながら
2,〜つつも,even while / despite,Stronger contrast,忙しさにつつも、勉強を続けた。,Despite being busy I continued studying.,Strong contrast despite difficulty
2,〜反面,on the other hand / while,Contrasting characteristics,便利な反面、危険でもある。,Convenient but also dangerous.,Objectively contrasting characteristics
2,〜一方（で）,on the one hand / while,Objective contrast,仕事が忙しい一方で、趣味も大切にしている。,While work is busy I also value hobbies.,Neutral contrast
2,〜とはいえ,although / even though,Concession,高いとはいえ、買う価値がある。,Although expensive it's worth buying.,Acknowledging counterpoint
2,〜と言わず,not only / both,Inclusive listing,子供と言わず大人も楽しめる。,Not only children but adults can enjoy too.,Inclusive both/all
2,〜ともなると,when it becomes / if it comes to,High level situation,社長ともなると、自由がない。,When you become president you have no freedom.,High level/specific situation
2,〜ないことには〜ない,cannot without / must first,Prerequisite relationship,やってみないことには、わからない。,You can't know without trying.,Necessary first step
2,〜てからでないと〜ない,not until / only after,Strict sequence,卒業してからでないと、就職できない。,You can't get a job until you graduate.,Strict order required
2,〜て以来,since / from when,Continuous from point,日本に来て以来、毎日忙しい。,Since coming to Japan I've been busy every day.,Continuous state from point
2,〜てこのかた,since / for the past,Continuous period,10年てこのかた、会っていない。,Haven't met for the past 10 years.,Long continuous period
2,〜て以来の,first time since,Notable occurrence,生まれて以来の大失敗。,Biggest failure since being born.,Emphasizing significance
2,〜た末（に）,after / in the end,After much consideration,議論した末に、決定した。,Decided after much discussion.,Result of lengthy process
2,〜たきり,only / just and then,Single occurrence only,一度行ったきり、行っていない。,Only went once haven't been since.,Happened only once
2,〜たところで〜ない,even if / no point,Pointless even if,今さら始めたところで、間に合わない。,Even if you start now you won't make it.,No use even if
2,〜たところだった,was just about to,Near occurrence,もう少しで忘れるところだった。,I was just about to forget.,Near miss
2,〜かのように,as if / like,Appearance/simulation,夢を見ているかのように感じた。,Felt as if I were dreaming.,Simulated appearance
2,〜かのような,as if / like,Appearance (adjective),夢かのような体験,dream-like experience,Adjectival usage
2,〜かねない,might / could happen,Concerned possibility,危険を冒しかねない。,Might take a dangerous risk.,Risk/worry
2,〜きらいがある,tend to / somewhat,Negative tendency,甘えきらいがある。,Tend to be spoiled.,Slight negative tendency
2,〜きらいはない,not reluctant / don't mind,Willingness,手伝うきらいはない。,I don't mind helping.,Not opposed to
```

- [ ] **Step 2: Run N2 seeding**

```bash
cd jlpt-api
go run cmd/seed/main.go \
  --jmdict ./data/JMdict_e.gz \
  --grammar ./data/grammar_n2.csv \
  --levels 2 \
  --db-url "$DATABASE_URL"
```

- [ ] **Step 3: Commit**

```bash
git add -A
git commit -m "feat: N2 seed data with grammar patterns"
```

---

## Phase 3 Completion Checklist

- [ ] Sentence evaluator LLM endpoint
- [ ] Sentence Dojo screen with writing and AI feedback
- [ ] TTS provider abstraction (VOICEVOX)
- [ ] Audio pipeline with synthesis and file storage
- [ ] Listening script generator
- [ ] Listening exercises API
- [ ] Audio serving endpoints
- [ ] Listening Lab frontend
- [ ] Audio player with speed control
- [ ] Transcript component with line replay
- [ ] Comprehension questions
- [ ] Practice and exam modes
- [ ] N2 content seeding

**Success Criteria Met:**
- [ ] User can write sentences and get AI evaluation
- [ ] Listening exercises generate via LLM
- [ ] TTS produces audio files
- [ ] Practice mode: speed control, transcript toggle
- [ ] Exam mode: limited plays, no transcript during audio
- [ ] N2 content available

---

## Next Phase

After completing Phase 3, move to **Phase 4 Implementation Plan**:
- N1 content and mock exam simulator
- Stripe billing integration
- Production hardening
- Performance optimization
