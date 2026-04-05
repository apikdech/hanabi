# Phase 2 — Adaptive Engine Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Adaptive quiz engine, SRS review UI, word deep-dive, study plan generator, N5-N3 content (8 weeks)

**Architecture:** Extend Phase 1 backend with weakness-weighted selection algorithm, full SRS review endpoints, word analysis LLM feature. Frontend adds review screen with 4-button FSRS UI, word inspector slide-up panel, and progress heatmap dashboard.

**Tech Stack:** Same as Phase 1 + Chart.js for visualizations

---

## Task 1: Adaptive Quiz Engine

**Files:**
- Modify: `jlpt-api/internal/service/quiz_service.go` (add adaptive selection)
- Modify: `jlpt-api/internal/handler/quiz.go` (support mode parameter)

- [ ] **Step 1: Extend QuizService with adaptive selection**

```go
// Add to internal/service/quiz_service.go

type WeightedItem struct {
	ItemKey       string  // e.g. "grammar:42" or "word:123"
	WeaknessScore float64 // 0.0 (strong) → 1.0 (very weak)
	ItemType      string
	ItemID        int
}

func (s *QuizService) SelectNextQuestion(ctx context.Context, userID string, level int, mode string) (*generated.Question, error) {
	switch mode {
	case "adaptive":
		return s.selectAdaptive(ctx, userID, level)
	case "weak-only":
		return s.selectWeakOnly(ctx, userID, level)
	default:
		return s.db.GetRandomQuestionByLevel(ctx, int16(level))
	}
}

func (s *QuizService) selectAdaptive(ctx context.Context, userID string, level int) (*generated.Question, error) {
	// Fetch weakness scores from Redis
	key := fmt.Sprintf("weakness:%s:%d", userID, level)
	items, err := s.redis.ZRangeWithScores(ctx, key, 0, -1).Result()
	if err != nil || len(items) == 0 {
		// No weakness data yet, fall back to random
		return s.db.GetRandomQuestionByLevel(ctx, int16(level))
	}

	// Bucket items
	var high, medium, low []WeightedItem
	for _, item := range items {
		wi := WeightedItem{
			ItemKey:       item.Member.(string),
			WeaknessScore: item.Score,
		}
		// Parse item key to get type and ID
		wi.ItemType, wi.ItemID = parseItemKey(wi.ItemKey)
		
		switch {
		case item.Score >= 0.6:
			high = append(high, wi)
		case item.Score >= 0.3:
			medium = append(medium, wi)
		default:
			low = append(low, wi)
		}
	}

	// Weighted bucket selection: 60% high, 30% medium, 10% low
	selected := weightedBucketSelect(high, medium, low)
	
	// Find question for this item
	return s.db.GetRandomQuestionForItem(ctx, generated.GetRandomQuestionForItemParams{
		JlptLevel: int16(level),
		ItemType:  selected.ItemType,
		ItemID:    int32(selected.ItemID),
	})
}

func (s *QuizService) selectWeakOnly(ctx context.Context, userID string, level int) (*generated.Question, error) {
	key := fmt.Sprintf("weakness:%s:%d", userID, level)
	items, err := s.redis.ZRevRangeWithScores(ctx, key, 0, 0).Result()
	if err != nil || len(items) == 0 {
		return s.db.GetRandomQuestionByLevel(ctx, int16(level))
	}
	
	selected := WeightedItem{
		ItemKey:       items[0].Member.(string),
		WeaknessScore: items[0].Score,
	}
	selected.ItemType, selected.ItemID = parseItemKey(selected.ItemKey)
	
	return s.db.GetRandomQuestionForItem(ctx, generated.GetRandomQuestionForItemParams{
		JlptLevel: int16(level),
		ItemType:  selected.ItemType,
		ItemID:    int32(selected.ItemID),
	})
}

func parseItemKey(key string) (string, int) {
	var itemType string
	var itemID int
	fmt.Sscanf(key, "%[^:]:%d", &itemType, &itemID)
	return itemType, itemID
}

func weightedBucketSelect(high, medium, low []WeightedItem) WeightedItem {
	// Weighted random: 60% high, 30% medium, 10% low
	r := rand.Float64()
	switch {
	case r < 0.6 && len(high) > 0:
		return high[rand.Intn(len(high))]
	case r < 0.9 && len(medium) > 0:
		return medium[rand.Intn(len(medium))]
	case len(low) > 0:
		return low[rand.Intn(len(low))]
	case len(medium) > 0:
		return medium[rand.Intn(len(medium))]
	case len(high) > 0:
		return high[rand.Intn(len(high))]
	default:
		return WeightedItem{}
	}
}
```

- [ ] **Step 2: Add GetRandomQuestionForItem query**

```sql
-- Add to internal/db/queries/questions.sql

-- name: GetRandomQuestionForItem :one
SELECT * FROM questions 
WHERE jlpt_level = $1 AND (
    (type LIKE 'vocab%' AND word_id = $3) OR
    (type LIKE 'kanji%' AND kanji_id = $3) OR
    (type LIKE 'grammar%' AND grammar_id = $3)
)
ORDER BY RANDOM()
LIMIT 1;
```

- [ ] **Step 3: Update handler to support mode**

```go
// Update GetNextQuestion in internal/handler/quiz.go
func (h *QuizHandler) GetNextQuestion(w http.ResponseWriter, r *http.Request) {
	user, ok := appmiddleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	levelStr := r.URL.Query().Get("level")
	level, err := strconv.Atoi(levelStr)
	if err != nil {
		level = user.JlptLevel
	}

	mode := r.URL.Query().Get("mode")
	if mode == "" {
		mode = "sequential" // default
	}

	// Validate mode
	validModes := map[string]bool{"sequential": true, "adaptive": true, "weak-only": true}
	if !validModes[mode] {
		mode = "sequential"
	}

	question, err := h.quizService.SelectNextQuestion(r.Context(), userID, level, mode)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(question)
}
```

- [ ] **Step 4: Regenerate sqlc**

```bash
cd jlpt-api
sqlc generate
```

- [ ] **Step 5: Add imports and test**

Add to quiz_service.go:
```go
import (
    "math/rand"
    "time"
)

func init() {
    rand.Seed(time.Now().UnixNano())
}
```

Test with curl:
```bash
# Test adaptive mode
curl -H "Authorization: Bearer $token" \
  "http://localhost:8080/api/v1/quiz/next?level=5&mode=adaptive"

# Test weak-only mode
curl -H "Authorization: Bearer $token" \
  "http://localhost:8080/api/v1/quiz/next?level=5&mode=weak-only"
```

- [ ] **Step 6: Commit**

```bash
git add -A
git commit -m "feat: adaptive quiz engine with weakness-weighted selection"
```

---

## Task 2: SRS Review Screen Backend

**Files:**
- Modify: `jlpt-api/internal/service/srs_service.go` (add full review flow)
- Create: `jlpt-api/internal/handler/srs.go` (add review endpoints)

- [ ] **Step 1: Extend SRS service with review flow**

```go
// Add to internal/service/srs_service.go

type ReviewableItem struct {
	ItemKey     string    `json:"item_key"`
	ItemType    string    `json:"item_type"`
	ItemID      int       `json:"item_id"`
	DueAt       time.Time `json:"due_at"`
	State       int       `json:"state"`
	Difficulty  float64   `json:"difficulty"`
	Stability   float64   `json:"stability"`
}

type SchedulePreview struct {
	Again string `json:"again"`
	Hard  string `json:"hard"`
	Good  string `json:"good"`
	Easy  string `json:"easy"`
}

func (s *SRSService) GetDueItems(ctx context.Context, userID string, limit int) ([]ReviewableItem, error) {
	key := fmt.Sprintf("srs:due:%s", userID)
	now := float64(time.Now().Unix())

	items, err := s.redis.ZRangeByScoreWithScores(ctx, key, &redis.ZRangeBy{
		Min: "0",
		Max: fmt.Sprintf("%f", now),
	}).Result()
	if err != nil {
		return nil, err
	}

	var result []ReviewableItem
	for _, item := range items {
		if len(result) >= limit {
			break
		}

		itemKey := item.Member.(string)
		card, err := s.loadCard(ctx, userID, itemKey)
		if err != nil {
			continue
		}

		itemType, itemID := parseItemKey(itemKey)
		result = append(result, ReviewableItem{
			ItemKey:    itemKey,
			ItemType:   itemType,
			ItemID:     itemID,
			DueAt:      card.Due,
			State:      int(card.State),
			Difficulty: card.Difficulty,
			Stability:  card.Stability,
		})
	}

	return result, nil
}

func (s *SRSService) SubmitReview(ctx context.Context, userID, itemKey string, rating fsrs.Rating) (*ReviewableItem, error) {
	card, err := s.loadCard(ctx, userID, itemKey)
	if err != nil {
		return nil, fmt.Errorf("card not found: %w", err)
	}

	now := time.Now()
	schedulingInfo := s.params.Repeat(card.Card, now)
	result := schedulingInfo[rating]
	card.Card = result.Card

	// Save updated card
	if err := s.saveCard(ctx, userID, itemKey, card); err != nil {
		return nil, err
	}

	// Update due queue
	dueKey := fmt.Sprintf("srs:due:%s", userID)
	s.redis.ZAdd(ctx, dueKey, redis.Z{
		Score:  float64(card.Due.Unix()),
		Member: itemKey,
	})

	itemType, itemID := parseItemKey(itemKey)
	return &ReviewableItem{
		ItemKey:    itemKey,
		ItemType:   itemType,
		ItemID:     itemID,
		DueAt:      card.Due,
		State:      int(card.State),
		Difficulty: card.Difficulty,
		Stability:  card.Stability,
	}, nil
}

func (s *SRSService) PreviewSchedule(ctx context.Context, userID, itemKey string) (*SchedulePreview, error) {
	card, err := s.loadCard(ctx, userID, itemKey)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	schedulingInfo := s.params.Repeat(card.Card, now)

	return &SchedulePreview{
		Again: humanDuration(schedulingInfo[fsrs.Again].Card.Due.Sub(now)),
		Hard:  humanDuration(schedulingInfo[fsrs.Hard].Card.Due.Sub(now)),
		Good:  humanDuration(schedulingInfo[fsrs.Good].Card.Due.Sub(now)),
		Easy:  humanDuration(schedulingInfo[fsrs.Easy].Card.Due.Sub(now)),
	}, nil
}

func humanDuration(d time.Duration) string {
	if d < time.Hour {
		return fmt.Sprintf("%d min", int(d.Minutes()))
	} else if d < 24*time.Hour {
		return fmt.Sprintf("%d hr", int(d.Hours()))
	} else {
		return fmt.Sprintf("%d days", int(d.Hours()/24))
	}
}
```

- [ ] **Step 2: Add SRS queries for content lookup**

```sql
-- Add to internal/db/queries/questions.sql

-- name: GetWordByID :one
SELECT * FROM words WHERE id = $1;

-- name: GetKanjiByID :one
SELECT * FROM kanji WHERE id = $1;

-- name: GetGrammarByID :one
SELECT * FROM grammar_points WHERE id = $1;
```

- [ ] **Step 3: Extend SRS handler**

```go
// Update internal/handler/srs.go

type submitReviewRequest struct {
	ItemKey string `json:"item_key"`
	Rating  int    `json:"rating"` // 1=Again, 2=Hard, 3=Good, 4=Easy
}

func (h *SRSHandler) SubmitReview(w http.ResponseWriter, r *http.Request) {
	user, ok := appmiddleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req submitReviewRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	rating := fsrs.Rating(req.Rating)
	if rating < fsrs.Again || rating > fsrs.Easy {
		http.Error(w, "invalid rating", http.StatusBadRequest)
		return
	}

	result, err := h.srsService.SubmitReview(r.Context(), user.UserID, req.ItemKey, rating)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func (h *SRSHandler) PreviewSchedule(w http.ResponseWriter, r *http.Request) {
	user, ok := appmiddleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	itemKey := chi.URLParam(r, "item_key")
	if itemKey == "" {
		http.Error(w, "item_key required", http.StatusBadRequest)
		return
	}

	preview, err := h.srsService.PreviewSchedule(r.Context(), user.UserID, itemKey)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(preview)
}

func (h *SRSHandler) GetDueItems(w http.ResponseWriter, r *http.Request) {
	user, ok := appmiddleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	limitStr := r.URL.Query().Get("limit")
	limit, _ := strconv.Atoi(limitStr)
	if limit == 0 {
		limit = 20
	}

	items, err := h.srsService.GetDueItems(r.Context(), user.UserID, limit)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"items": items,
		"count": len(items),
	})
}
```

- [ ] **Step 4: Wire new routes**

```go
// Update main.go route registration
r.Route("/srs", func(r chi.Router) {
    r.Use(appmiddleware.JWTAuth(cfg.JWTPrivateKey))
    r.Get("/due", srsHandler.GetDueItems)
    r.Post("/review", srsHandler.SubmitReview)
    r.Get("/preview/{item_key}", srsHandler.PreviewSchedule)
})
```

- [ ] **Step 5: Test SRS endpoints**

```bash
# Get due items
curl -H "Authorization: Bearer $token" \
  "http://localhost:8080/api/v1/srs/due?limit=20"

# Preview schedule
curl -H "Authorization: Bearer $token" \
  "http://localhost:8080/api/v1/srs/preview/word:123"

# Submit review
curl -X POST -H "Authorization: Bearer $token" \
  -H "Content-Type: application/json" \
  -d '{"item_key":"word:123","rating":3}' \
  http://localhost:8080/api/v1/srs/review
```

- [ ] **Step 6: Commit**

```bash
git add -A
git commit -m "feat: full SRS review endpoints with schedule preview"
```

---

## Task 3: SRS Review Screen Frontend

**Files:**
- Create: `jlpt-pwa/src/routes/review/+page.svelte`
- Create: `jlpt-pwa/src/lib/components/srs/ReviewCard.svelte`
- Create: `jlpt-pwa/src/lib/stores/srs.ts`

- [ ] **Step 1: Write SRS store**

```typescript
// src/lib/stores/srs.ts
import { writable, derived } from 'svelte/store';

interface SRSItem {
	item_key: string;
	item_type: string;
	item_id: number;
	state: number;
}

interface SRSState {
	queue: SRSItem[];
	currentIndex: number;
	isLoading: boolean;
}

function createSRSStore() {
	const { subscribe, set, update } = writable<SRSState>({
		queue: [],
		currentIndex: 0,
		isLoading: false
	});

	return {
		subscribe,
		setQueue: (queue: SRSItem[]) => {
			set({ queue, currentIndex: 0, isLoading: false });
		},
		advance: () => {
			update(s => ({ ...s, currentIndex: s.currentIndex + 1 }));
		},
		setLoading: (loading: boolean) => {
			update(s => ({ ...s, isLoading: loading }));
		},
		reset: () => {
			set({ queue: [], currentIndex: 0, isLoading: false });
		},
		currentItem: derived({ subscribe }, $s => $s.queue[$s.currentIndex] || null),
		remaining: derived({ subscribe }, $s => $s.queue.length - $s.currentIndex),
		isComplete: derived({ subscribe }, $s => $s.currentIndex >= $s.queue.length)
	};
}

export const srsSession = createSRSStore();
```

- [ ] **Step 2: Write ReviewCard component**

```svelte
<!-- src/lib/components/srs/ReviewCard.svelte -->
<script lang="ts">
	import { createEventDispatcher } from 'svelte';
	import { apiFetch } from '$lib/api/client';

	export let itemKey: string;
	export let itemType: string;
	
	const dispatch = createEventDispatcher();
	
	let preview: {
		again: string;
		hard: string;
		good: string;
		easy: string;
	} | null = null;
	let loading = true;
	
	// FSRS ratings
	const ratings = [
		{ value: 1, label: 'Again', key: 'again', color: 'bg-red-500' },
		{ value: 2, label: 'Hard', key: 'hard', color: 'bg-orange-500' },
		{ value: 3, label: 'Good', key: 'good', color: 'bg-blue-500' },
		{ value: 4, label: 'Easy', key: 'easy', color: 'bg-green-500' }
	];
	
	$: loadPreview(itemKey);
	
	async function loadPreview(key: string) {
		loading = true;
		try {
			preview = await apiFetch(`/srs/preview/${key}`);
		} catch (e) {
			console.error('Failed to load preview:', e);
		} finally {
			loading = false;
		}
	}
	
	function submitReview(rating: number) {
		dispatch('review', { rating });
	}
	
	function handleKeydown(e: KeyboardEvent) {
		switch(e.key) {
			case '1': submitReview(1); break;
			case '2': submitReview(2); break;
			case '3': submitReview(3); break;
			case '4': submitReview(4); break;
		}
	}
</script>

<svelte:window on:keydown={handleKeydown} />

<div class="bg-white rounded-lg shadow-lg p-8 max-w-2xl mx-auto">
	<!-- Card content (simplified for Phase 2) -->
	<div class="text-center mb-8">
		<div class="text-sm text-gray-500 mb-2 uppercase">{itemType}</div>
		<div class="text-4xl font-bold mb-4">{itemKey}</div>
		<div class="text-gray-600">Review this item</div>
	</div>
	
	<!-- Answer buttons with preview -->
	<div class="grid grid-cols-4 gap-3">
		{#each ratings as rating}
			<button
				on:click={() => submitReview(rating.value)}
				class="{rating.color} text-white p-4 rounded-lg hover:opacity-90 transition"
			>
				<div class="font-semibold">{rating.label}</div>
				{#if preview}
					<div class="text-sm opacity-75">{preview[rating.key as keyof typeof preview]}</div>
				{:else if loading}
					<div class="text-sm opacity-75">...</div>
				{/if}
			</button>
		{/each}
	</div>
	
	<div class="mt-4 text-center text-sm text-gray-500">
		Press 1-4 to rate • Space to show answer
	</div>
</div>
```

- [ ] **Step 3: Write review page**

```svelte
<!-- src/routes/review/+page.svelte -->
<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { apiFetch } from '$lib/api/client';
	import { auth } from '$lib/stores/auth';
	import { srsSession } from '$lib/stores/srs';
	import ReviewCard from '$lib/components/srs/ReviewCard.svelte';

	onMount(async () => {
		if (!$auth.isAuthenticated) {
			goto('/auth/login');
			return;
		}
		await loadDueItems();
	});

	async function loadDueItems() {
		srsSession.setLoading(true);
		try {
			const response = await apiFetch('/srs/due?limit=20');
			srsSession.setQueue(response.items);
		} catch (e) {
			console.error('Failed to load due items:', e);
		} finally {
			srsSession.setLoading(false);
		}
	}

	async function handleReview(event: CustomEvent) {
		const { rating } = event.detail;
		const currentItem = $srsSession.queue[$srsSession.currentIndex];
		
		try {
			await apiFetch('/srs/review', {
				method: 'POST',
				body: JSON.stringify({
					item_key: currentItem.item_key,
					rating
				})
			});
			srsSession.advance();
		} catch (e) {
			console.error('Failed to submit review:', e);
		}
	}
</script>

<div class="max-w-4xl mx-auto py-8">
	<h1 class="text-2xl font-bold mb-6">SRS Review</h1>
	
	{#if $srsSession.isLoading}
		<div class="text-center py-10">
			<div class="animate-spin h-8 w-8 border-4 border-blue-600 border-t-transparent rounded-full mx-auto"></div>
		</div>
	{:else if $srsSession.queue.length === 0}
		<div class="text-center py-10 bg-white rounded-lg shadow">
			<h2 class="text-xl font-semibold mb-4">No cards due!</h2>
			<p class="text-gray-600 mb-4">You're all caught up. Great job!</p>
			<a href="/quiz/N5" class="text-blue-600 hover:underline">Take a quiz instead →</a>
		</div>
	{:else}
		<div class="mb-4 flex justify-between items-center">
			<div class="text-sm text-gray-500">
				Card {$srsSession.currentIndex + 1} of {$srsSession.queue.length}
			</div>
			<div class="w-48 h-2 bg-gray-200 rounded-full">
				<div 
					class="h-full bg-blue-600 rounded-full transition-all"
					style="width: {(($srsSession.currentIndex) / $srsSession.queue.length) * 100}%"
				></div>
			</div>
		</div>
		
		{#if $srsSession.currentIndex < $srsSession.queue.length}
			<ReviewCard
				itemKey={$srsSession.queue[$srsSession.currentIndex].item_key}
				itemType={$srsSession.queue[$srsSession.currentIndex].item_type}
				on:review={handleReview}
			/>
		{:else}
			<div class="text-center py-10 bg-white rounded-lg shadow">
				<h2 class="text-xl font-semibold mb-4">Review Complete!</h2>
				<p class="text-gray-600 mb-4">You reviewed {$srsSession.queue.length} cards.</p>
				<button 
					on:click={() => srsSession.reset()}
					class="bg-blue-600 text-white px-6 py-2 rounded hover:bg-blue-700"
				>
					Review More
				</button>
			</div>
		{/if}
	{/if}
</div>
```

- [ ] **Step 4: Test review flow**

Navigate to http://localhost:5173/review and verify:
- Due items load
- Review card displays with 4 buttons
- Schedule preview loads
- Reviews submit successfully
- Progress bar advances

- [ ] **Step 5: Commit**

```bash
git add -A
git commit -m "feat: SRS review screen with 4-button FSRS rating UI"
```

---

## Task 4: Word Deep-Dive LLM Feature

**Files:**
- Modify: `jlpt-api/internal/service/llm_service.go` (add word analysis)
- Modify: `jlpt-api/internal/service/prompts.go` (add word prompt)
- Create: `jlpt-api/internal/handler/words.go`

- [ ] **Step 1: Add word analysis prompt**

```go
// Add to internal/service/prompts.go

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
```

- [ ] **Step 2: Add word streaming to LLM service**

```go
// Add to internal/service/llm_service.go

type WordAnalysisResult struct {
	Word            string              `json:"word"`
	Reading         string              `json:"reading"`
	Meaning         string              `json:"meaning"`
	Nuance          string              `json:"nuance"`
	Synonyms        []Synonym           `json:"synonyms"`
	Antonyms        []Antonym           `json:"antonyms"`
	Examples        []Example           `json:"examples"`
	CommonMistakes  string              `json:"common_mistakes"`
	JlptNote        string              `json:"jlpt_note"`
}

type Synonym struct {
	Word       string `json:"word"`
	Reading    string `json:"reading"`
	Difference string `json:"difference"`
}

type Antonym struct {
	Word    string `json:"word"`
	Reading string `json:"reading"`
}

type Example struct {
	Jp     string `json:"jp"`
	En     string `json:"en"`
	Level  string `json:"level"`
}

func (s *LLMService) StreamWordAnalysis(
	ctx context.Context,
	w http.ResponseWriter,
	word string,
	level int,
) error {
	systemPrompt := "You are a Japanese language expert. Provide detailed word analysis in structured JSON format."
	userPrompt := s.prompts.WordAnalysis(word, level)

	cacheKey := s.buildCacheKey("word_dive", userPrompt)

	// Check cache
	if cached, err := s.redis.Get(ctx, cacheKey).Result(); err == nil {
		return s.streamCachedResponse(w, cached)
	}

	// Set SSE headers
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	// Stream from LLM
	chunks, errs := s.provider.CompletionStream(ctx, anyllm.CompletionParams{
		Model: "claude-sonnet-4-5-20251022",
		Messages: []anyllm.Message{
			{Role: anyllm.RoleSystem, Content: systemPrompt},
			{Role: anyllm.RoleUser, Content: userPrompt},
		},
		MaxTokens:   600,
		Temperature: ptr(0.3),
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

	// Cache for 30 days
	s.redis.Set(ctx, cacheKey, buf.String(), 30*24*time.Hour)
	return nil
}
```

- [ ] **Step 3: Create words handler**

```go
// internal/handler/words.go
package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jlpt-pwa/jlpt-api/internal/service"
	appmiddleware "github.com/jlpt-pwa/jlpt-api/internal/middleware"
)

type WordsHandler struct {
	llmService *service.LLMService
}

func NewWordsHandler(llmService *service.LLMService) *WordsHandler {
	return &WordsHandler{llmService: llmService}
}

func (h *WordsHandler) GetWordDeepDive(w http.ResponseWriter, r *http.Request) {
	user, ok := appmiddleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	_ = user // For rate limiting in future

	word := chi.URLParam(r, "word")
	if word == "" {
		http.Error(w, "word required", http.StatusBadRequest)
		return
	}

	levelStr := r.URL.Query().Get("level")
	level := 5
	if levelStr != "" {
		level, _ = strconv.Atoi(levelStr)
	}

	if err := h.llmService.StreamWordAnalysis(r.Context(), w, word, level); err != nil {
		// Error already sent as SSE
		return
	}
}
```

- [ ] **Step 4: Wire word routes**

```go
// Add to main.go
wordsHandler := handler.NewWordsHandler(llmService)

r.Route("/words", func(r chi.Router) {
    r.Use(appmiddleware.JWTAuth(cfg.JWTPrivateKey))
    r.Get("/{word}", wordsHandler.GetWordDeepDive)
})
```

- [ ] **Step 5: Test word endpoint**

```bash
curl -N -H "Authorization: Bearer $token" \
  "http://localhost:8080/api/v1/words/心配?level=4"
```

**Expected:** SSE stream with JSON analysis

- [ ] **Step 6: Commit**

```bash
git add -A
git commit -m "feat: word deep-dive LLM endpoint with JSON analysis"
```

---

## Task 5: WordInspector Component

**Files:**
- Create: `jlpt-pwa/src/lib/components/word/WordInspector.svelte`
- Create: `jlpt-pwa/src/lib/components/word/WordInspector.stories.svelte` (optional)

- [ ] **Step 1: Write WordInspector component**

```svelte
<!-- src/lib/components/word/WordInspector.svelte -->
<script lang="ts">
	import { onDestroy } from 'svelte';
	import { connectSSE } from '$lib/api/sse';

	export let word: string;
	export let level: number = 5;
	export let isOpen: boolean = false;

	let analysis: {
		word: string;
		reading: string;
		meaning: string;
		nuance: string;
		synonyms: Array<{ word: string; reading: string; difference: string }>;
		antonyms: Array<{ word: string; reading: string }>;
		examples: Array<{ jp: string; en: string; level: string }>;
		common_mistakes: string;
		jlpt_note: string;
	} | null = null;
	
	let loading = false;
	let error = '';
	let sseCleanup: (() => void) | null = null;
	let rawContent = '';

	$: if (isOpen && word) {
		loadAnalysis();
	}

	$: if (!isOpen) {
		sseCleanup?.();
		sseCleanup = null;
	}

	function loadAnalysis() {
		loading = true;
		error = '';
		rawContent = '';
		analysis = null;

		sseCleanup = connectSSE(
			`http://localhost:8080/api/v1/words/${encodeURIComponent(word)}?level=${level}`,
			(chunk: string) => {
				rawContent += chunk;
				// Try to parse partial JSON
				try {
					const parsed = JSON.parse(rawContent);
					analysis = parsed;
				} catch (e) {
					// Not complete yet, that's fine
				}
			},
			() => {
				loading = false;
				// Final parse
				try {
					analysis = JSON.parse(rawContent);
				} catch (e) {
					error = 'Failed to parse analysis';
				}
			},
			(err) => {
				error = err;
				loading = false;
			}
		);
	}

	onDestroy(() => {
		sseCleanup?.();
	});

	function close() {
		isOpen = false;
	}
</script>

{#if isOpen}
	<div class="fixed inset-0 z-50 flex items-end justify-center sm:items-center">
		<!-- Backdrop -->
		<div 
			class="absolute inset-0 bg-black/50 transition-opacity"
			on:click={close}
		></div>
		
		<!-- Panel -->
		<div class="relative bg-white rounded-t-lg sm:rounded-lg w-full max-w-2xl max-h-[90vh] overflow-y-auto shadow-xl transform transition-transform">
			<!-- Header -->
			<div class="sticky top-0 bg-white border-b p-4 flex justify-between items-center">
				<h2 class="text-xl font-bold">{word}</h2>
				<button on:click={close} class="text-gray-500 hover:text-gray-700">
					<svg class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
						<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
					</svg>
				</button>
			</div>
			
			<!-- Content -->
			<div class="p-4">
				{#if loading && !analysis}
					<div class="text-center py-8">
						<div class="animate-spin h-8 w-8 border-4 border-blue-600 border-t-transparent rounded-full mx-auto"></div>
						<p class="mt-4 text-gray-600">Analyzing...</p>
					</div>
				{:else if error}
					<div class="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded">
						{error}
					</div>
				{:else if analysis}
					<div class="space-y-6">
						<!-- Basic Info -->
						<div class="text-center">
							<div class="text-3xl font-bold mb-2">{analysis.word}</div>
							<div class="text-xl text-gray-600 mb-1">{analysis.reading}</div>
							<div class="text-lg">{analysis.meaning}</div>
						</div>
						
						<!-- Nuance -->
						<div>
							<h3 class="font-semibold text-gray-700 mb-2">Nuance</h3>
							<p class="text-gray-600">{analysis.nuance}</p>
						</div>
						
						<!-- Examples -->
						<div>
							<h3 class="font-semibold text-gray-700 mb-2">Examples</h3>
							<div class="space-y-2">
								{#each analysis.examples as example}
									<div class="bg-gray-50 p-3 rounded">
										<div class="text-lg mb-1">{example.jp}</div>
										<div class="text-gray-600">{example.en}</div>
										<span class="text-xs text-gray-500">{example.level}</span>
									</div>
								{/each}
							</div>
						</div>
						
						<!-- Synonyms -->
						{#if analysis.synonyms.length > 0}
							<div>
								<h3 class="font-semibold text-gray-700 mb-2">Synonyms</h3>
								<div class="space-y-2">
									{#each analysis.synonyms as syn}
										<div class="bg-blue-50 p-2 rounded">
											<span class="font-medium">{syn.word}</span>
											<span class="text-gray-600">({syn.reading})</span>
											<p class="text-sm text-gray-600 mt-1">{syn.difference}</p>
										</div>
									{/each}
								</div>
							</div>
						{/if}
						
						<!-- Common Mistakes -->
						{#if analysis.common_mistakes}
							<div class="bg-yellow-50 border border-yellow-200 p-3 rounded">
								<h3 class="font-semibold text-yellow-800 mb-1">Common Mistakes</h3>
								<p class="text-yellow-700">{analysis.common_mistakes}</p>
							</div>
						{/if}
					</div>
				{/if}
			</div>
		</div>
	</div>
{/if}
```

- [ ] **Step 2: Integrate into quiz question card**

```svelte
<!-- Update QuestionCard or quiz page to use WordInspector -->
<script>
	import WordInspector from '$lib/components/word/WordInspector.svelte';
	
	let selectedWord: string | null = null;
	let inspectorOpen = false;
	
	function onWordTap(word: string) {
		selectedWord = word;
		inspectorOpen = true;
	}
</script>

<!-- In question display, make words tappable -->
{#if $quizSession.currentQuestion}
	<h2 class="text-xl font-semibold mb-6">
		<!-- Parse and make words clickable -->
		{@html $quizSession.currentQuestion.stem.replace(
			/([\u4e00-\u9faf]+)/g, 
			'<span class="cursor-pointer text-blue-600 hover:underline" on:click={() => onWordTap("$1")}>$1</span>'
		)}
	</h2>
{/if}

<WordInspector 
	word={selectedWord || ''} 
	level={level}
	isOpen={inspectorOpen}
/>
```

- [ ] **Step 3: Test WordInspector**

Navigate to quiz page and click on any kanji word. Verify:
- Inspector slides up
- SSE analysis streams in
- All sections display correctly
- Close button works

- [ ] **Step 4: Commit**

```bash
git add -A
git commit -m "feat: WordInspector slide-up panel with LLM deep-dive"
```

---

## Task 6: Study Plan Generator

**Files:**
- Modify: `jlpt-api/internal/service/prompts.go` (add study plan prompt)
- Modify: `jlpt-api/internal/service/llm_service.go` (add study plan streaming)
- Create: `jlpt-api/internal/handler/plan.go`
- Create: `jlpt-api/internal/db/queries/plans.sql`

- [ ] **Step 1: Add study plan prompt**

```go
// Add to internal/service/prompts.go

type PlanParams struct {
	Level       int
	ExamDate    time.Time
	WeakAreas   []string
	DailyMinutes int
}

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
```

- [ ] **Step 2: Add study plan table migration**

```sql
-- internal/db/migrations/003_study_plans.sql

CREATE TABLE study_plans (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  content     JSONB NOT NULL,
  generated_at TIMESTAMPTZ DEFAULT NOW(),
  valid_until TIMESTAMPTZ
);

CREATE INDEX study_plans_user_idx ON study_plans(user_id, generated_at DESC);
```

- [ ] **Step 3: Add study plan queries**

```sql
-- internal/db/queries/plans.sql

-- name: CreateStudyPlan :one
INSERT INTO study_plans (user_id, content, valid_until)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetLatestStudyPlan :one
SELECT * FROM study_plans 
WHERE user_id = $1 
ORDER BY generated_at DESC 
LIMIT 1;
```

- [ ] **Step 4: Add study plan streaming to LLM service**

```go
// Add to internal/service/llm_service.go

func (s *LLMService) StreamStudyPlan(
	ctx context.Context,
	w http.ResponseWriter,
	params PlanParams,
) error {
	systemPrompt := "You are an expert JLPT study planner. Create detailed, actionable study plans."
	userPrompt := s.prompts.GenerateStudyPlan(params)

	cacheKey := s.buildCacheKey("study_plan", userPrompt)

	// Check cache
	if cached, err := s.redis.Get(ctx, cacheKey).Result(); err == nil {
		return s.streamCachedResponse(w, cached)
	}

	// Set SSE headers
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	chunks, errs := s.provider.CompletionStream(ctx, anyllm.CompletionParams{
		Model: "claude-sonnet-4-5-20251022",
		Messages: []anyllm.Message{
			{Role: anyllm.RoleSystem, Content: systemPrompt},
			{Role: anyllm.RoleUser, Content: userPrompt},
		},
		MaxTokens:   2000,
		Temperature: ptr(0.5),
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

	// Cache for 7 days
	s.redis.Set(ctx, cacheKey, buf.String(), 7*24*time.Hour)
	return nil
}
```

- [ ] **Step 5: Create plan handler**

```go
// internal/handler/plan.go
package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/jlpt-pwa/jlpt-api/internal/service"
	appmiddleware "github.com/jlpt-pwa/jlpt-api/internal/middleware"
)

type PlanHandler struct {
	llmService *service.LLMService
}

func NewPlanHandler(llmService *service.LLMService) *PlanHandler {
	return &PlanHandler{llmService: llmService}
}

type generatePlanRequest struct {
	ExamDate     string   `json:"exam_date"`
	WeakAreas    []string `json:"weak_areas"`
	DailyMinutes int      `json:"daily_minutes"`
}

func (h *PlanHandler) GeneratePlan(w http.ResponseWriter, r *http.Request) {
	user, ok := appmiddleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req generatePlanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	examDate, err := time.Parse("2006-01-02", req.ExamDate)
	if err != nil {
		http.Error(w, "invalid exam_date format (YYYY-MM-DD)", http.StatusBadRequest)
		return
	}

	params := service.PlanParams{
		Level:        user.JlptLevel,
		ExamDate:     examDate,
		WeakAreas:    req.WeakAreas,
		DailyMinutes: req.DailyMinutes,
	}

	if err := h.llmService.StreamStudyPlan(r.Context(), w, params); err != nil {
		return
	}
}
```

- [ ] **Step 6: Wire plan route**

```go
// Add to main.go
planHandler := handler.NewPlanHandler(llmService)

r.Route("/llm", func(r chi.Router) {
    r.Use(appmiddleware.JWTAuth(cfg.JWTPrivateKey))
    r.Get("/explain", llmHandler.ExplainAnswer)
    r.Post("/plan", planHandler.GeneratePlan)
})
```

- [ ] **Step 7: Regenerate sqlc and run migrations**

```bash
cd jlpt-api
migrate -path internal/db/migrations -database "$DATABASE_URL" up
sqlc generate
```

- [ ] **Step 8: Commit**

```bash
git add -A
git commit -m "feat: study plan generator LLM endpoint with weekly themes"
```

---

## Task 7: Onboarding Wizard

**Files:**
- Create: `jlpt-pwa/src/routes/onboarding/+page.svelte`
- Create: `jlpt-pwa/src/routes/plan/+page.svelte`

- [ ] **Step 1: Write onboarding page**

```svelte
<!-- src/routes/onboarding/+page.svelte -->
<script lang="ts">
	import { goto } from '$app/navigation';
	import { apiFetch } from '$lib/api/client';
	import { auth } from '$lib/stores/auth';

	let step = 1;
	let examDate = '';
	let dailyMinutes = 30;
	let weakAreas: string[] = [];
	let loading = false;
	let generatedPlan: any = null;

	const weakAreaOptions = [
		'Grammar particles (は vs が)',
		'Verb conjugations',
		'Keigo (honorifics)',
		'Kanji readings',
		'Listening comprehension',
		'Reading speed'
	];

	function toggleWeakArea(area: string) {
		if (weakAreas.includes(area)) {
			weakAreas = weakAreas.filter(a => a !== area);
		} else {
			weakAreas = [...weakAreas, area];
		}
	}

	async function generatePlan() {
		loading = true;
		
		try {
			const response = await fetch('http://localhost:8080/api/v1/llm/plan', {
				method: 'POST',
				headers: {
					'Content-Type': 'application/json',
					'Authorization': `Bearer ${localStorage.getItem('access_token')}`
				},
				body: JSON.stringify({
					exam_date: examDate,
					weak_areas: weakAreas,
					daily_minutes: dailyMinutes
				})
			});

			// Handle SSE response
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
						}
					}
				}
			}

			generatedPlan = JSON.parse(content);
			step = 4;
		} catch (e) {
			console.error('Failed to generate plan:', e);
		} finally {
			loading = false;
		}
	}

	function finishOnboarding() {
		// Save plan to backend (optional)
		goto('/');
	}
</script>

<div class="max-w-lg mx-auto py-10">
	<h1 class="text-2xl font-bold mb-6 text-center">Welcome to JLPT PWA!</h1>
	
	<!-- Progress indicator -->
	<div class="flex mb-8">
		{#each [1, 2, 3, 4] as s}
			<div class="flex-1 h-2 rounded mx-1 {s <= step ? 'bg-blue-600' : 'bg-gray-200'}"></div>
		{/each}
	</div>

	{#if step === 1}
		<div class="space-y-4">
			<h2 class="text-xl font-semibold">When is your JLPT exam?</h2>
			<input
				type="date"
				bind:value={examDate}
				class="w-full px-4 py-3 border rounded-lg"
			/>
			<button
				on:click={() => step = 2}
				disabled={!examDate}
				class="w-full bg-blue-600 text-white py-3 rounded-lg disabled:opacity-50"
			>
				Continue
			</button>
		</div>
	{:else if step === 2}
		<div class="space-y-4">
			<h2 class="text-xl font-semibold">How much time can you study daily?</h2>
			<div class="py-4">
				<input
					type="range"
					min="10"
					max="120"
					step="5"
					bind:value={dailyMinutes}
					class="w-full"
				/>
				<div class="text-center mt-2 text-lg font-semibold">{dailyMinutes} minutes</div>
			</div>
			<button
				on:click={() => step = 3}
				class="w-full bg-blue-600 text-white py-3 rounded-lg"
			>
				Continue
			</button>
		</div>
	{:else if step === 3}
		<div class="space-y-4">
			<h2 class="text-xl font-semibold">What are your weak areas?</h2>
			<p class="text-gray-600">Select all that apply</p>
			
			<div class="space-y-2">
				{#each weakAreaOptions as area}
					<button
						on:click={() => toggleWeakArea(area)}
						class="w-full p-3 border rounded-lg text-left {weakAreas.includes(area) ? 'bg-blue-100 border-blue-500' : 'hover:bg-gray-50'}"
					>
						<span class="mr-2">{weakAreas.includes(area) ? '☑️' : '⬜️'}</span>
						{area}
					</button>
				{/each}
			</div>
			
			<button
				on:click={generatePlan}
				disabled={loading || weakAreas.length === 0}
				class="w-full bg-blue-600 text-white py-3 rounded-lg disabled:opacity-50"
			>
				{loading ? 'Generating...' : 'Generate Study Plan'}
			</button>
		</div>
	{:else if step === 4 && generatedPlan}
		<div class="space-y-6">
			<h2 class="text-xl font-semibold">Your Study Plan</h2>
			
			<div class="bg-blue-50 p-4 rounded-lg">
				<p class="text-blue-900">{generatedPlan.overview}</p>
			</div>
			
			<div class="space-y-4">
				<h3 class="font-semibold">Weekly Schedule</h3>
				{#each generatedPlan.weekly_themes as week}
					<div class="border rounded-lg p-4">
						<div class="font-semibold mb-2">Week {week.week}: {week.focus}</div>
						<div class="text-sm text-gray-600 mb-2">{week.milestone}</div>
						<div class="text-sm">
							<span class="font-medium">Grammar:</span> {week.grammar_targets.join(', ')}
						</div>
						<div class="text-sm">
							<span class="font-medium">Vocab:</span> {week.vocab_targets.join(', ')}
						</div>
					</div>
				{/each}
			</div>
			
			<div class="bg-yellow-50 border border-yellow-200 p-4 rounded-lg">
				<h3 class="font-semibold text-yellow-800 mb-2">Final Week Strategy</h3>
				<p class="text-yellow-700">{generatedPlan.exam_week_strategy}</p>
			</div>
			
			<button
				on:click={finishOnboarding}
				class="w-full bg-green-600 text-white py-3 rounded-lg"
			>
				Start Studying!
			</button>
		</div>
	{/if}
</div>
```

- [ ] **Step 2: Write plan display page**

```svelte
<!-- src/routes/plan/+page.svelte -->
<script lang="ts">
	import { onMount } from 'svelte';
	import { apiFetch } from '$lib/api/client';

	let plan: any = null;
	let loading = true;

	onMount(async () => {
		try {
			plan = await apiFetch('/plan/latest');
		} catch (e) {
			console.error('Failed to load plan:', e);
		} finally {
			loading = false;
		}
	});
</script>

<div class="max-w-4xl mx-auto py-8">
	<h1 class="text-2xl font-bold mb-6">My Study Plan</h1>
	
	{#if loading}
		<div class="text-center py-10">Loading...</div>
	{:else if !plan}
		<div class="text-center py-10 bg-white rounded-lg shadow">
			<p class="text-gray-600 mb-4">No study plan yet.</p>
			<a href="/onboarding" class="text-blue-600 hover:underline">Create one now →</a>
		</div>
	{:else}
		<!-- Display plan -->
		<div class="bg-white rounded-lg shadow p-6">
			<p class="text-gray-600">Generated on {new Date(plan.generated_at).toLocaleDateString()}</p>
			<!-- Plan content display -->
		</div>
	{/if}
</div>
```

- [ ] **Step 3: Add get latest plan endpoint**

```go
// Add to plan handler
func (h *PlanHandler) GetLatestPlan(w http.ResponseWriter, r *http.Request) {
	user, ok := appmiddleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	queries := generated.New(h.db) // Need to add db to handler
	plan, err := queries.GetLatestStudyPlan(r.Context(), user.UserID)
	if err != nil {
		http.Error(w, "no plan found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(plan)
}
```

- [ ] **Step 4: Test onboarding flow**

Navigate to http://localhost:5173/onboarding and verify:
- All 4 steps work
- Study plan generates via SSE
- Plan displays correctly
- Redirects to dashboard

- [ ] **Step 5: Commit**

```bash
git add -A
git commit -m "feat: onboarding wizard with study plan generator"
```

---

## Task 8: Progress Dashboard with Heatmap

**Files:**
- Modify: `jlpt-pwa/src/routes/+page.svelte` (enhance dashboard)
- Create: `jlpt-pwa/src/lib/components/ui/ActivityHeatmap.svelte`

- [ ] **Step 1: Create activity heatmap component**

```svelte
<!-- src/lib/components/ui/ActivityHeatmap.svelte -->
<script lang="ts">
	export let data: { date: string; count: number }[] = [];

	const days = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'];
	
	// Generate last 12 weeks of dates
	function generateWeeks() {
		const weeks = [];
		const today = new Date();
		for (let i = 11; i >= 0; i--) {
			const weekStart = new Date(today);
			weekStart.setDate(today.getDate() - (i * 7 + today.getDay()));
			weeks.push(weekStart);
		}
		return weeks;
	}

	function getIntensity(count: number): string {
		if (count === 0) return 'bg-gray-100';
		if (count < 10) return 'bg-green-200';
		if (count < 20) return 'bg-green-300';
		if (count < 30) return 'bg-green-400';
		return 'bg-green-500';
	}

	function getCountForDate(dateStr: string): number {
		const entry = data.find(d => d.date === dateStr);
		return entry ? entry.count : 0;
	}

	const weeks = generateWeeks();
</script>

<div class="overflow-x-auto">
	<div class="flex gap-1">
		<!-- Day labels -->
		<div class="flex flex-col gap-1 mr-2">
			{#each days as day}
				<div class="h-3 text-xs text-gray-500 flex items-center">{day}</div>
			{/each}
		</div>
		
		<!-- Weeks -->
		{#each weeks as weekStart}
			<div class="flex flex-col gap-1">
				{#each Array(7) as _, dayIndex}
					{@const date = new Date(weekStart)}
					{@const date.setDate(weekStart.getDate() + dayIndex)}
					{@const dateStr = date.toISOString().split('T')[0]}
					{@const count = getCountForDate(dateStr)}
					<div 
						class="w-3 h-3 rounded-sm {getIntensity(count)}"
						title="{dateStr}: {count} reviews"
					></div>
				{/each}
			</div>
		{/each}
	</div>
	
	<!-- Legend -->
	<div class="flex items-center gap-2 mt-3 text-xs text-gray-500">
		<span>Less</span>
		<div class="flex gap-1">
			<div class="w-3 h-3 bg-gray-100 rounded-sm"></div>
			<div class="w-3 h-3 bg-green-200 rounded-sm"></div>
			<div class="w-3 h-3 bg-green-300 rounded-sm"></div>
			<div class="w-3 h-3 bg-green-400 rounded-sm"></div>
			<div class="w-3 h-3 bg-green-500 rounded-sm"></div>
		</div>
		<span>More</span>
	</div>
</div>
```

- [ ] **Step 2: Update dashboard page**

```svelte
<!-- Update src/routes/+page.svelte -->
<script lang="ts">
	// ... existing imports
	import ActivityHeatmap from '$lib/components/ui/ActivityHeatmap.svelte';
	import { onMount } from 'svelte';

	let activityData: { date: string; count: number }[] = [];
	let weaknessData: any = null;

	onMount(async () => {
		// ... existing auth check
		
		try {
			const [progress, srs, heatmap, weakness] = await Promise.all([
				apiFetch('/progress/streak'),
				apiFetch('/srs/due?limit=1'),
				apiFetch('/progress/heatmap'),
				apiFetch('/progress/weakness?level=5')
			]);
			
			stats.due_count = srs.count;
			activityData = heatmap.data;
			weaknessData = weakness;
		} catch (e) {
			console.error('Failed to load stats:', e);
		} finally {
			loading = false;
		}
	});
</script>

<!-- Add to dashboard -->
<div class="grid grid-cols-1 lg:grid-cols-2 gap-6 mb-8">
	<div class="bg-white rounded-lg shadow p-6">
		<h3 class="font-semibold mb-4">Activity Heatmap</h3>
		<ActivityHeatmap data={activityData} />
	</div>
	
	{#if weaknessData}
		<div class="bg-white rounded-lg shadow p-6">
			<h3 class="font-semibold mb-4">Weak Areas</h3>
			<div class="space-y-3">
				{#each weaknessData.top_weaknesses.slice(0, 5) as item}
					<div class="flex justify-between items-center">
						<span class="text-sm">{item.name}</span>
						<div class="w-24 h-2 bg-gray-200 rounded-full overflow-hidden">
							<div 
								class="h-full bg-red-500 rounded-full"
								style="width: {item.score * 100}%"
							></div>
						</div>
					</div>
				{/each}
			</div>
		</div>
	{/if}
</div>
```

- [ ] **Step 3: Add progress endpoints to backend**

```go
// Create internal/handler/progress.go
package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/jlpt-pwa/jlpt-api/internal/service"
	appmiddleware "github.com/jlpt-pwa/jlpt-api/internal/middleware"
)

type ProgressHandler struct {
	quizService *service.QuizService
	redis       *redis.Client
}

func (h *ProgressHandler) GetHeatmap(w http.ResponseWriter, r *http.Request) {
	user, ok := appmiddleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	// Get activity from user_answers table
	// Group by date
	data := []map[string]interface{}{
		// Mock data for now
		{"date": "2026-01-01", "count": 15},
		{"date": "2026-01-02", "count": 23},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"data": data,
	})
}

func (h *ProgressHandler) GetWeakness(w http.ResponseWriter, r *http.Request) {
	user, ok := appmiddleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	levelStr := r.URL.Query().Get("level")
	level, _ := strconv.Atoi(levelStr)
	if level == 0 {
		level = 5
	}

	key := fmt.Sprintf("weakness:%s:%d", user.UserID, level)
	items, err := h.redis.ZRevRangeWithScores(r.Context(), key, 0, 9).Result()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var weaknesses []map[string]interface{}
	for _, item := range items {
		weaknesses = append(weaknesses, map[string]interface{}{
			"name":  item.Member.(string),
			"score": item.Score,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"level":         level,
		"top_weaknesses": weaknesses,
	})
}
```

- [ ] **Step 4: Wire progress routes**

```go
// Add to main.go
progressHandler := handler.NewProgressHandler(quizService, redisClient)

r.Route("/progress", func(r chi.Router) {
    r.Use(appmiddleware.JWTAuth(cfg.JWTPrivateKey))
    r.Get("/heatmap", progressHandler.GetHeatmap)
    r.Get("/weakness", progressHandler.GetWeakness)
})
```

- [ ] **Step 5: Test dashboard**

Navigate to http://localhost:5173/ and verify:
- Heatmap displays
- Weakness bars show
- Stats load correctly

- [ ] **Step 6: Commit**

```bash
git add -A
git commit -m "feat: progress dashboard with activity heatmap and weakness bars"
```

---

## Task 9: N4 and N3 Content Seeding

**Files:**
- Modify: `jlpt-api/cmd/seed/main.go` (extend to N4, N3)
- Create: `jlpt-api/data/grammar_n4.csv`
- Create: `jlpt-api/data/grammar_n3.csv`

- [ ] **Step 1: Extend seed to handle N4/N3**

```go
// Modify cmd/seed/main.go seedJmdict function
func seedJmdict(ctx context.Context, queries *generated.Queries, path string, levels []int) error {
	// ... existing code
	for _, entry := range dict.Entries {
		level := entry.GetJlptLevel()
		if level == 0 {
			continue
		}

		// Check if this level is in our target list
		shouldSeed := false
		for _, targetLevel := range levels {
			if level == targetLevel {
				shouldSeed = true
				break
			}
		}
		if !shouldSeed {
			continue
		}

		// ... rest of insertion
	}
	return nil
}
```

- [ ] **Step 2: Create N4 grammar CSV**

```csv
# data/grammar_n4.csv
jlpt_level,pattern,meaning_en,explanation,example_jp,example_en,notes
4,てもいい,it's okay to,Permission to do something,写真を撮ってもいいですか。,Is it okay to take photos?,Used to ask/give permission
4,なくてもいい,don't have to,No obligation,明日は来なくてもいいです。,You don't have to come tomorrow.,Negative permission
4,はじめて,for the first time,Doing something first time,日本に来たのはじめてです。,It's my first time coming to Japan.,の is nominalizer
4,あとで,after doing,Later/afterward,食べたあとで、薬を飲みます。,After eating I take medicine.,Verb in past tense + あとで
4,ている,in progress,Continuous action,今、ご飯を食べています。,I'm eating now (in progress).,Different from habitual 食べます
4,てある,state resulting from action,Intentional state,窓が開けてあります。,The window is open (was opened).,Focus on resulting state
4,てしまう,do completely/regret,Completion/regret,お金を全部使ってしまいました。,I spent all the money (regret).,しまいました = past regret
4,つもり,intend to,Intention/plan,来年、日本へ行くつもりです。,I intend to go to Japan next year.,Different from と思う
4,かもしれない,maybe/perhaps,Uncertainty,明日は雨かもしれません。,It may rain tomorrow.,Lower certainty than でしょう
4,すぎる,too much,Excess,この料理は辛すぎます。,This dish is too spicy.,Attach to adjective/verb stem
4,やすい/にくい,easy/difficult to,Ease/difficulty,この本は読みやすいです。,This book is easy to read.,Attach to verb stem
4,方がいい,it's better to,Advice/suggestion,もっと野菜を食べた方がいいですよ。,You should eat more vegetables.,Past tense for positive advice
4,そうだ,I heard that,Reported speech,田中さんは結婚したそうです。,I heard Tanaka-san got married.,From hearsay not direct observation
4,ようだ,it seems that,Conjecture from evidence,雨が降りそうです。,It looks like rain (clouds).,Based on visible evidence
4,らしい,it seems/apparently,Conjecture/conformity,彼は学生らしいです。,He seems to be a student.,Can mean 'appropriate to'
4,まま,as is/without changing,Unchanged state,靴のまま入らないでください。,Please don't enter with shoes on.,No change from previous state
4,のに,even though,Unexpected result,せっかく来たのに、留守でした。,Even though I came all this way they weren't home.,Expresses surprise/disappointment
4,のような/みたい,like/similar to,Similarity/appearance,鳥のように空を飛びたい。,I want to fly like a bird.,ような for nouns のように for verbs
4,によって/による,differ depending on,Vary by,国によって習慣が違います。,Customs differ by country.,による for noun modification
4,について,about/concerning,Topic marker,日本の文化について勉強しています。,I'm studying about Japanese culture.,Formal topic marker
4,にとって,for/regarding,Perspective,私にとって、家族は大切です。,For me family is important.,From someone's perspective
4,として,as/in the capacity of,Role/position,先生として働いています。,I work as a teacher.,Capacity or role
4,一方で,on the other hand,Contrast,彼は優しい。一方で、厳しいこともある。,He's kind. On the other hand he can be strict.,Formal contrast
4,かわりに,instead of,in place of,私が行くかわりに、彼が行きます。,He'll go instead of me.,Substitution or compensation
4,について,concerning/about,Topic marker,環境問題について話し合いました。,We discussed about environmental issues.,Formal about
4,に対して,toward/in contrast to,Direction/contrast,お客様に対して丁寧に話す。,Speak politely toward customers.,Also for contrast
4,にわたって,throughout/over period,Throughout,3年にわたる研究,Research spanning 3 years,Time or space extent
4,につれて,as/when/as…then,Parallel change,年を取るにつれて、忘れがちになる。,As you age you tend to forget.,Two things changing together
4,にしたがって,according to/following,Following rules,指示にしたがって作業してください。,Please work according to instructions.,Following guidance/rules
4,に応じて,depending on,According to,能力に応じて仕事を配分する。,Distribute work depending on ability.,Proportional allocation
4,を通じて/を通して,through/by means of,Through/throughout,友人を通じてその仕事を知った。,I learned about that job through a friend.,Means or throughout period
4,をはじめ,starting with/including,Starting with,社長をはじめ、全員参加した。,Starting with the president everyone attended.,Listing representative first
4,に関して,concerning/related to,Formal topic,この件に関して、お知らせします。,Concerning this matter I inform you.,Very formal
4,をめぐって,concerning/about (disputed),Controversial topic,環境問題をめぐる議論,Debate concerning environmental issues,Often controversial
4,をこめて,with/full of,Full of emotion,感謝をこめてプレゼントします。,I give this present full of gratitude.,Emotional content
```

- [ ] **Step 3: Run seeding for N4/N3**

```bash
cd jlpt-api
go run cmd/seed/main.go \
  --jmdict ./data/JMdict_e.gz \
  --grammar ./data/grammar_n4.csv \
  --levels 4 \
  --db-url "$DATABASE_URL"

# Note: Need to modify to support multiple grammar files
```

- [ ] **Step 4: Generate N4/N3 questions via LLM**

Create script `cmd/generate/main.go` for Phase 3.

For Phase 2, manually add sample questions to database or generate with simple script.

- [ ] **Step 5: Commit**

```bash
git add -A
git commit -m "feat: N4 and N3 seed data with grammar points"
```

---

## Phase 2 Completion Checklist

- [ ] Adaptive quiz engine with weakness-weighted selection
- [ ] SRS review endpoints (due items, submit review, preview schedule)
- [ ] SRS review screen with 4-button FSRS UI
- [ ] Word deep-dive LLM endpoint
- [ ] WordInspector slide-up component
- [ ] Study plan generator LLM endpoint
- [ ] Onboarding wizard
- [ ] Progress dashboard with activity heatmap
- [ ] Weakness bars in dashboard
- [ ] N4 and N3 seed data

**Success Criteria Met:**
- [ ] Adaptive mode surfaces weak areas 60% of time
- [ ] SRS review shows 4 buttons with preview intervals
- [ ] Word tap opens inspector with streaming analysis
- [ ] Onboarding generates personalized study plan
- [ ] Dashboard shows heatmap and weakness bars
- [ ] N5-N3 content available

---

## Next Phase

After completing Phase 2, move to **Phase 3 Implementation Plan**:
- Sentence Dojo (output practice)
- Listening Lab with TTS
- Audio pipeline and stitching
- N2 content
