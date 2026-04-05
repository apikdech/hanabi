# JLPT PWA — Technical Specification
> Version 1.1 | April 2026  
> Stack: Go (backend) · SvelteKit (frontend) · PostgreSQL · Redis · any-llm-go (multi-provider LLM)

---

## Table of Contents

1. [Project Overview](#1-project-overview)
2. [Problem Statement](#2-problem-statement)
3. [System Architecture](#3-system-architecture)
4. [Data Models](#4-data-models)
5. [Backend Specification (Go)](#5-backend-specification-go)
6. [Frontend Specification (SvelteKit PWA)](#6-frontend-specification-sveltekit-pwa)
7. [LLM Integration](#7-llm-integration)
8. [Seed Data Pipeline](#8-seed-data-pipeline)
9. [Quiz Engine](#9-quiz-engine)
10. [Spaced Repetition System (SRS)](#10-spaced-repetition-system-srs)
11. [Authentication & Authorization](#11-authentication--authorization)
12. [API Reference](#12-api-reference)
13. [Deployment](#13-deployment)
14. [Development Phases](#14-development-phases)

---

## 1. Project Overview

JLPT PWA is an AI-augmented Progressive Web App for Japanese Language Proficiency Test (JLPT) preparation. It covers all five levels (N5–N1) and differentiates from existing apps through:

- **LLM-powered explanations** on every wrong answer
- **Adaptive quiz engine** that surfaces weakest content first
- **Output practice** — users write sentences evaluated by AI
- **Vocabulary deep-dive** — tap any word for nuanced AI analysis
- **Listening Lab** — structured JLPT-format listening exercises with TTS
- **Offline-first PWA** — works without internet after first load
- **FSRS spaced repetition** — modern, research-backed scheduling algorithm
- **Multi-provider LLM** — dynamically route features to different LLM providers

### Tech Stack Summary

| Layer | Technology | Version |
|---|---|---|
| Backend language | Go | 1.22+ |
| HTTP router | Chi | v5 |
| Database | PostgreSQL | 16 |
| Cache / SRS store | Redis | 7 |
| ORM / query gen | sqlc | v1.26 |
| DB migrations | golang-migrate | v4 |
| Frontend framework | SvelteKit | 2.x |
| CSS | Tailwind CSS | v4 |
| PWA / Service Worker | Vite PWA plugin (Workbox) | latest |
| LLM abstraction | any-llm-go (Mozilla AI) | v0.9+ |
| LLM providers | Anthropic, OpenAI, Gemini, DeepSeek, Ollama | configurable |
| SRS algorithm | FSRS via go-fsrs | v3 |
| TTS (listening) | VOICEVOX (self-hosted) or Google Cloud TTS | configurable |
| Auth | JWT (access) + refresh token in httpOnly cookie | — |
| Containerization | Docker + Docker Compose | — |
| Deployment target | Fly.io or Railway | — |

---

## 2. Problem Statement

### 2.1 Gaps in Existing JLPT Apps

| # | Problem | User Impact |
|---|---|---|
| P1 | Wrong answers give no meaningful explanation | Users repeat same mistakes; no conceptual growth |
| P2 | No output / speaking practice | Learners recognize patterns but cannot produce them |
| P3 | Static, non-adaptive question order | Strong areas drilled equally with weak areas; inefficient |
| P4 | Vocabulary taught in isolation | No understanding of nuance, register, or synonyms |
| P5 | Listening practice is thin or absent | Listening section under-prepared |
| P6 | No exam-date-aware study planning | Learners run out of time or over-prepare wrong sections |

### 2.2 Our Solutions

| Problem | Solution | LLM Involved? |
|---|---|---|
| P1 | AI Explainer: contextual wrong-answer explanation streamed in real time | ✅ Yes |
| P2 | Sentence Dojo: write sentences using target grammar, AI evaluates | ✅ Yes |
| P3 | Adaptive engine: weakness-weighted question selection | ❌ No (algorithmic) |
| P4 | Word Inspector: tap any word for deep-dive (nuance, synonyms, JLPT freq) | ✅ Yes |
| P5 | Listening Lab: TTS-generated JLPT-format dialogues with structured exercises | ✅ Partial |
| P6 | Study Planner: onboarding wizard → LLM generates 60-day countdown plan | ✅ Yes |

---

## 3. System Architecture

### 3.1 High-Level Diagram

```
┌─────────────────────────────────────────────────────────────────┐
│                        Client (Browser)                          │
│                                                                  │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │                 SvelteKit PWA                             │   │
│  │  ┌─────────────┐  ┌──────────────┐  ┌────────────────┐  │   │
│  │  │  Quiz Engine │  │  SRS Review  │  │  AI Features   │  │   │
│  │  │  (client)    │  │  (client)    │  │  (SSE stream)  │  │   │
│  │  └─────────────┘  └──────────────┘  └────────────────┘  │   │
│  │                                                           │   │
│  │  ┌──────────────────────────────────────────────────┐    │   │
│  │  │  Service Worker (Workbox)                         │    │   │
│  │  │  - Cache: static assets, vocab, grammar data      │    │   │
│  │  │  - Background sync: answer submissions            │    │   │
│  │  └──────────────────────────────────────────────────┘    │   │
│  │                                                           │   │
│  │  ┌────────────────────────────────────────────────┐      │   │
│  │  │  IndexedDB (local-first)                        │      │   │
│  │  │  - SRS card states    - Quiz session progress   │      │   │
│  │  │  - Cached vocab       - Pending answer sync     │      │   │
│  │  └────────────────────────────────────────────────┘      │   │
│  └──────────────────────────────────────────────────────────┘   │
└──────────────────────────┬──────────────────────────────────────┘
                           │ HTTPS / SSE
                           ▼
┌─────────────────────────────────────────────────────────────────┐
│                     Go API Server                                │
│                                                                  │
│  ┌──────────┐  ┌──────────────┐  ┌────────────────────────┐    │
│  │  Auth    │  │  Quiz API    │  │  LLM Gateway           │    │
│  │  Handler │  │  Handler     │  │  (SSE streaming)       │    │
│  └──────────┘  └──────────────┘  └───────────┬────────────┘    │
│                                               │                  │
│  ┌──────────┐  ┌──────────────┐  ┌───────────┴────────────┐   │
│  │  SRS     │  │  Planner API │  │  any-llm-go            │   │
│  │  Handler │  │  Handler     │  │  Provider Registry     │   │
│  └──────────┘  └──────────────┘  │  ┌─────┐ ┌─────┐      │   │
│                                   │  │Anthr│ │OpenAI│ ... │   │
│  ┌──────────────┐                │  └─────┘ └─────┘      │   │
│  │  Listening   │                └────────────────────────┘   │
│  │  Handler     │                                              │
│  └──────────────┘                                              │
│                                                                  │
│  ┌────────────────────────┐  ┌───────────────────────────────┐  │
│  │  PostgreSQL            │  │  Redis                        │  │
│  │  - users               │  │  - LLM response cache         │  │
│  │  - questions           │  │  - SRS scheduler queue (FSRS) │  │
│  │  - words / kanji       │  │  - rate limit counters        │  │
│  │  - grammar_points      │  │  - session tokens             │  │
│  │  - user_answers        │  │  - weakness scores            │  │
│  │  - srs_cards (FSRS)    │  │                               │  │
│  │  - study_plans         │  └───────────────────────────────┘  │
│  │  - listening_exercises │                                      │
│  └────────────────────────┘                                      │
└──────────────────────────┬──────────────────────────────────────┘
                           │ HTTPS (via any-llm-go)
                           ▼
          ┌───────────────────────────────┐
          │  LLM Providers (configurable) │
          │  ┌─────────┐ ┌──────┐        │
          │  │Anthropic│ │OpenAI│ ...    │
          │  └─────────┘ └──────┘        │
          └───────────────────────────────┘
```

### 3.2 Request Flow — Standard Quiz Answer

```
User submits answer
  → SvelteKit stores answer locally (IndexedDB)
  → POST /api/v1/quiz/answer
    → Go validates JWT
    → Persists to user_answers (PostgreSQL)
    → Updates weakness score (Redis sorted set)
    → Updates FSRS card state via srsService.OnAnswer()
    → Returns: { correct: bool, correct_answer, next_question_id }
  → If incorrect:
    → Client opens SSE connection: GET /api/v1/llm/explain?answer_id=X
      → Go builds prompt (question + user_answer + correct_answer)
      → Checks Redis cache (key: llm:explainer:{sha256(prompt)})
      → Cache miss: resolves provider via any-llm-go → streams → caches → SSE to client
      → Cache hit: streams from Redis directly → ~10ms response
  → Client renders streamed explanation word-by-word
```

### 3.3 Request Flow — Adaptive Question Selection

```
Client requests next question
  → GET /api/v1/quiz/next?level=N3&mode=adaptive
    → Go fetches user weakness scores from Redis
      Key: weakness:{user_id}:{level}
      Value: sorted set of {grammar_id|vocab_id|kanji_id → weakness_score}
    → Weighted random selection:
        high_weakness_items (score > 0.6) → 60% probability
        medium_weakness (0.3–0.6)         → 30% probability
        low_weakness / unseen             → 10% probability
    → Fetch question from PostgreSQL for selected item
    → Return question JSON
```

---

## 4. Data Models

### 4.1 PostgreSQL Schema

```sql
-- Users
CREATE TABLE users (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  email       TEXT NOT NULL UNIQUE,
  password_hash TEXT NOT NULL,
  display_name TEXT NOT NULL,
  jlpt_target  SMALLINT NOT NULL CHECK (jlpt_target BETWEEN 1 AND 5), -- 1=N1, 5=N5
  exam_date   DATE,
  created_at  TIMESTAMPTZ DEFAULT NOW(),
  updated_at  TIMESTAMPTZ DEFAULT NOW()
);

-- Vocabulary (from JMDICT)
CREATE TABLE words (
  id          SERIAL PRIMARY KEY,
  jlpt_level  SMALLINT NOT NULL CHECK (jlpt_level BETWEEN 1 AND 5),
  kanji       TEXT,                    -- e.g. 心配
  reading     TEXT NOT NULL,           -- hiragana/katakana reading
  meaning     TEXT[] NOT NULL,         -- array of English meanings
  pos         TEXT[],                  -- part of speech tags
  frequency   INT DEFAULT 0,           -- corpus frequency rank
  created_at  TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX words_level_idx ON words(jlpt_level);

-- Kanji (from KANJIDIC2)
CREATE TABLE kanji (
  id          SERIAL PRIMARY KEY,
  jlpt_level  SMALLINT NOT NULL CHECK (jlpt_level BETWEEN 1 AND 5),
  character   CHAR(1) NOT NULL UNIQUE,
  meanings    TEXT[] NOT NULL,
  onyomi      TEXT[],
  kunyomi     TEXT[],
  stroke_count SMALLINT,
  frequency   INT DEFAULT 0
);

-- Grammar Points (manually curated)
CREATE TABLE grammar_points (
  id          SERIAL PRIMARY KEY,
  jlpt_level  SMALLINT NOT NULL CHECK (jlpt_level BETWEEN 1 AND 5),
  pattern     TEXT NOT NULL,           -- e.g. 〜ても
  meaning_en  TEXT NOT NULL,           -- "even if / even though"
  explanation TEXT NOT NULL,           -- full English explanation
  example_jp  TEXT NOT NULL,           -- 雨が降っても、行きます。
  example_en  TEXT NOT NULL,           -- Even if it rains, I will go.
  notes       TEXT,                    -- common mistakes, nuance
  created_at  TIMESTAMPTZ DEFAULT NOW()
);

-- Questions
CREATE TABLE questions (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  jlpt_level  SMALLINT NOT NULL CHECK (jlpt_level BETWEEN 1 AND 5),
  type        TEXT NOT NULL CHECK (type IN (
                'vocab_meaning',   -- what does this word mean?
                'vocab_reading',   -- how do you read this kanji?
                'kanji_meaning',
                'kanji_reading',
                'grammar_choose',  -- fill in the blank (grammar)
                'grammar_error',   -- find the error
                'listening',       -- listening comprehension
                'reading'          -- reading comprehension
              )),
  stem        TEXT NOT NULL,           -- question text (may contain {{blank}})
  options     JSONB NOT NULL,          -- [{"text": "...", "index": 0}, ...]
  correct_idx SMALLINT NOT NULL,       -- 0-based index into options
  word_id     INT REFERENCES words(id),
  kanji_id    INT REFERENCES kanji(id),
  grammar_id  INT REFERENCES grammar_points(id),
  source      TEXT DEFAULT 'manual',  -- 'manual' | 'llm_generated'
  reviewed    BOOLEAN DEFAULT false,  -- LLM-generated questions need review
  created_at  TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX questions_level_type_idx ON questions(jlpt_level, type);

-- User Answers
CREATE TABLE user_answers (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  question_id     UUID NOT NULL REFERENCES questions(id),
  chosen_idx      SMALLINT NOT NULL,
  is_correct      BOOLEAN NOT NULL,
  time_taken_ms   INT,
  answered_at     TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX user_answers_user_idx ON user_answers(user_id, answered_at DESC);

-- SRS Cards (FSRS — one per user per item)
CREATE TABLE srs_cards (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  item_type       TEXT NOT NULL CHECK (item_type IN ('word', 'kanji', 'grammar')),
  item_id         INT NOT NULL,
  -- FSRS fields (replaces SM-2's interval/easiness/repetitions)
  due_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  stability       FLOAT NOT NULL DEFAULT 0,     -- memory storage strength
  difficulty      FLOAT NOT NULL DEFAULT 0,     -- item inherent difficulty (0-10)
  elapsed_days    INT NOT NULL DEFAULT 0,       -- days since last review
  scheduled_days  INT NOT NULL DEFAULT 0,       -- days until next scheduled review
  reps            INT NOT NULL DEFAULT 0,       -- total successful repetitions
  lapses          INT NOT NULL DEFAULT 0,       -- total times forgotten
  state           SMALLINT NOT NULL DEFAULT 0,  -- 0=New, 1=Learning, 2=Review, 3=Relearning
  last_review     TIMESTAMPTZ,
  UNIQUE(user_id, item_type, item_id)
);
CREATE INDEX srs_due_idx ON srs_cards(user_id, due_at);
CREATE INDEX srs_state_idx ON srs_cards(user_id, state);

-- Listening Exercises
CREATE TABLE listening_exercises (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  jlpt_level      SMALLINT NOT NULL CHECK (jlpt_level BETWEEN 1 AND 5),
  task_type       TEXT NOT NULL CHECK (task_type IN (
                    'topic_comprehension',    -- 課題理解
                    'key_point',              -- ポイント理解
                    'general_comprehension',  -- 概要理解
                    'quick_response'          -- 即時応答
                  )),
  script          JSONB NOT NULL,            -- full dialogue structure from LLM
  question        JSONB NOT NULL,            -- question + options
  audio_url       TEXT,                      -- URL to stitched audio file
  line_audio_urls TEXT[],                    -- URLs to individual line audio files
  duration_ms     INT,                       -- total audio duration
  vocab_targets   TEXT[],                    -- vocabulary items featured
  grammar_targets TEXT[],                    -- grammar patterns featured
  reviewed        BOOLEAN DEFAULT false,     -- quality checked by admin
  created_at      TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX listening_level_type_idx ON listening_exercises(jlpt_level, task_type);

-- Study Plans
CREATE TABLE study_plans (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  content     JSONB NOT NULL,    -- structured weekly plan from LLM
  generated_at TIMESTAMPTZ DEFAULT NOW(),
  valid_until TIMESTAMPTZ        -- recalculate after this date
);

-- Refresh Tokens
CREATE TABLE refresh_tokens (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  token_hash  TEXT NOT NULL UNIQUE,
  expires_at  TIMESTAMPTZ NOT NULL,
  created_at  TIMESTAMPTZ DEFAULT NOW()
);
```

### 4.2 Redis Key Patterns

```
# SRS scheduler (FSRS)
srs:due:{user_id}                              → sorted set: item_key → unix_timestamp_due
srs:item:{user_id}:{type}:{item_id}            → JSON string: full FSRS card state

# Weakness scores (adaptive engine)
weakness:{user_id}:{level}  → sorted set: item_key → float [0.0–1.0]

# LLM response cache (provider-agnostic, keyed by feature + prompt hash)
llm:{feature}:{sha256(prompt)}                 → string (TTL: per-feature config)

# Listening exercises cache
llm:listening:{sha256(level+task_type+targets)} → string (TTL: 30 days)

# Rate limiting
ratelimit:llm:{user_id}    → counter (TTL: 1 hour, max 30 LLM calls/hr free tier)

# Session
session:{jti}              → user_id (TTL: access token lifetime)
```

---

## 5. Backend Specification (Go)

### 5.1 Project Structure

```
jlpt-api/
├── cmd/
│   ├── api/
│   │   └── main.go             # entrypoint, wires deps, initializes any-llm-go providers
│   └── seed/
│       └── main.go             # seed data CLI (JMDICT parser)
├── config/
│   └── llm.json                # per-feature LLM provider/model routing
├── internal/
│   ├── config/
│   │   └── config.go           # env vars, validation
│   ├── db/
│   │   ├── migrations/         # SQL migration files
│   │   ├── queries/            # .sql files for sqlc
│   │   └── generated/          # sqlc output (DO NOT EDIT)
│   ├── domain/
│   │   ├── user.go
│   │   ├── question.go
│   │   ├── srs.go
│   │   └── plan.go
│   ├── handler/
│   │   ├── auth.go
│   │   ├── quiz.go
│   │   ├── srs.go
│   │   ├── llm.go              # SSE streaming handler
│   │   ├── words.go
│   │   ├── listening.go        # listening exercise endpoints
│   │   └── plan.go
│   ├── middleware/
│   │   ├── auth.go             # JWT validation
│   │   ├── ratelimit.go        # Redis-backed rate limiter
│   │   └── cors.go
│   ├── service/
│   │   ├── auth_service.go
│   │   ├── quiz_service.go     # adaptive selection logic
│   │   ├── srs_service.go      # FSRS scheduler (via go-fsrs/v3)
│   │   ├── llm_service.go      # any-llm-go provider registry + cache + SSE
│   │   ├── tts_service.go      # TTS provider abstraction (VOICEVOX / Google)
│   │   ├── listening_service.go # dialogue generation + audio pipeline
│   │   ├── plan_service.go
│   │   └── prompts.go          # all prompt templates
│   └── cache/
│       └── redis.go
├── pkg/
│   ├── jmdict/                 # JMDICT XML parser
│   └── kanjidic/               # KANJIDIC2 XML parser
├── docker-compose.yml
├── Dockerfile
└── sqlc.yaml
```

### 5.2 Core Service: Quiz Service (Adaptive Selection)

```go
// internal/service/quiz_service.go

type WeightedItem struct {
    ItemKey      string  // e.g. "grammar:42"
    WeaknessScore float64 // 0.0 (strong) → 1.0 (very weak)
}

// SelectNextQuestion picks the next question using weakness-weighted
// random selection, then fetches a question for that item.
func (s *QuizService) SelectNextQuestion(ctx context.Context, userID string, level int, mode string) (*db.Question, error) {
    if mode == "adaptive" {
        return s.selectAdaptive(ctx, userID, level)
    }
    return s.selectSequential(ctx, level)
}

func (s *QuizService) selectAdaptive(ctx context.Context, userID string, level int) (*db.Question, error) {
    // 1. Fetch weakness scores from Redis sorted set
    key := fmt.Sprintf("weakness:%s:%d", userID, level)
    items, err := s.redis.ZRangeWithScores(ctx, key, 0, -1).Result()

    // 2. Bucket into high / medium / low
    var high, medium, low []WeightedItem
    for _, item := range items {
        wi := WeightedItem{ItemKey: item.Member.(string), WeaknessScore: item.Score}
        switch {
        case item.Score >= 0.6:
            high = append(high, wi)
        case item.Score >= 0.3:
            medium = append(medium, wi)
        default:
            low = append(low, wi)
        }
    }

    // 3. Weighted bucket selection: 60% high, 30% medium, 10% low
    selected := weightedBucketSelect(high, medium, low)

    // 4. Parse item key and fetch question from DB
    itemType, itemID := parseItemKey(selected.ItemKey)
    return s.db.GetRandomQuestionForItem(ctx, db.GetRandomQuestionForItemParams{
        JlptLevel: int16(level),
        ItemType:  itemType,
        ItemID:    itemID,
    })
}

// RecordAnswer persists the answer, updates weakness score, and triggers FSRS update.
func (s *QuizService) RecordAnswer(ctx context.Context, userID, questionID string, chosenIdx int, timeTakenMs int) (*AnswerResult, error) {
    q, err := s.db.GetQuestion(ctx, questionID)
    isCorrect := int(q.CorrectIdx) == chosenIdx

    // Persist to PostgreSQL
    s.db.CreateUserAnswer(ctx, db.CreateUserAnswerParams{
        UserID:      userID,
        QuestionID:  questionID,
        ChosenIdx:   int16(chosenIdx),
        IsCorrect:   isCorrect,
        TimeTakenMs: int32(timeTakenMs),
    })

    // Update weakness score in Redis
    itemKey := buildItemKey(q)
    s.updateWeaknessScore(ctx, userID, int(q.JlptLevel), itemKey, isCorrect)

    // Update FSRS card state (maps answer speed to Again/Hard/Good/Easy rating)
    s.srsService.OnAnswer(ctx, userID, itemKey, isCorrect, timeTakenMs)

    return &AnswerResult{
        IsCorrect:     isCorrect,
        CorrectAnswer: q.Options[q.CorrectIdx].Text,
        Explanation:   "", // fetched separately via SSE
    }, nil
}

// updateWeaknessScore uses exponential moving average.
// Correct answer → score decreases. Wrong answer → score increases.
func (s *QuizService) updateWeaknessScore(ctx context.Context, userID string, level int, itemKey string, isCorrect bool) {
    key := fmt.Sprintf("weakness:%s:%d", userID, level)
    alpha := 0.3 // smoothing factor

    current, _ := s.redis.ZScore(ctx, key, itemKey).Result()
    var next float64
    if isCorrect {
        next = current * (1 - alpha) // decay toward 0
    } else {
        next = current*(1-alpha) + 1.0*alpha // push toward 1
    }
    s.redis.ZAdd(ctx, key, redis.Z{Score: next, Member: itemKey})
}
```

### 5.3 Core Service: LLM Service (any-llm-go)

The LLM service uses `any-llm-go` (Mozilla AI) for provider-agnostic access to language models. Each feature can route to a different provider+model via runtime configuration, enabling cost/quality optimization without code changes.

**Dependencies:**

```
go get github.com/mozilla-ai/any-llm-go
go get github.com/mozilla-ai/any-llm-go/providers/anthropic
go get github.com/mozilla-ai/any-llm-go/providers/openai
go get github.com/mozilla-ai/any-llm-go/providers/gemini
go get github.com/mozilla-ai/any-llm-go/providers/deepseek
go get github.com/mozilla-ai/any-llm-go/providers/ollama
```

**Provider Registry & Feature Routing:**

```go
// internal/service/llm_service.go

type ProviderName string

const (
    ProviderAnthropic ProviderName = "anthropic"
    ProviderOpenAI    ProviderName = "openai"
    ProviderGemini    ProviderName = "gemini"
    ProviderDeepSeek  ProviderName = "deepseek"
    ProviderOllama    ProviderName = "ollama"
)

// LLMConfig drives per-feature provider and model selection.
// Loaded from config/llm.json or environment variables at startup.
type LLMConfig struct {
    DefaultProvider  ProviderName            `json:"default_provider"`
    FeatureProviders map[string]ProviderName `json:"feature_providers"`
    FeatureModels    map[string]string       `json:"feature_models"`
}

// Example config (config/llm.json):
// {
//   "default_provider": "anthropic",
//   "feature_providers": {
//     "explainer":    "anthropic",
//     "word_dive":    "anthropic",
//     "evaluator":    "anthropic",
//     "question_gen": "gemini",
//     "listening":    "openai"
//   },
//   "feature_models": {
//     "explainer":    "claude-sonnet-4-6-20260320",
//     "question_gen": "gemini-2.5-flash",
//     "listening":    "gpt-4o-mini"
//   }
// }

type LLMService struct {
    providers map[ProviderName]anyllm.Provider
    redis     *redis.Client
    prompts   *PromptTemplates
    config    LLMConfig
}
```

**Initialization (in main.go):**

```go
import (
    anyllm "github.com/mozilla-ai/any-llm-go"
    "github.com/mozilla-ai/any-llm-go/providers/anthropic"
    "github.com/mozilla-ai/any-llm-go/providers/openai"
    "github.com/mozilla-ai/any-llm-go/providers/gemini"
)

func main() {
    // Each provider reads its API key from env vars automatically
    // (ANTHROPIC_API_KEY, OPENAI_API_KEY, GEMINI_API_KEY)
    anthropicProvider, _ := anthropic.New()
    openaiProvider, _ := openai.New()
    geminiProvider, _ := gemini.New()

    llmService := service.NewLLMService(
        map[service.ProviderName]anyllm.Provider{
            service.ProviderAnthropic: anthropicProvider,
            service.ProviderOpenAI:    openaiProvider,
            service.ProviderGemini:    geminiProvider,
        },
        redisClient,
        llmConfig,
    )
}
```

**Non-Streaming Completion (for batch/background tasks):**

```go
func (s *LLMService) Complete(
    ctx context.Context,
    feature LLMFeature,
    systemPrompt, userPrompt string,
) (string, error) {
    // 1. Check Redis cache
    if feature.CacheTTL > 0 {
        cacheKey := buildCacheKey(feature.Name, userPrompt)
        if cached, err := s.redis.Get(ctx, cacheKey).Result(); err == nil {
            return cached, nil
        }
    }

    // 2. Resolve provider + model for this feature
    provider, _ := s.getProviderForFeature(feature)
    model := s.getModelForFeature(feature)

    // 3. Call via any-llm-go unified interface
    resp, err := provider.Completion(ctx, anyllm.CompletionParams{
        Model:       model,
        Messages:    []anyllm.Message{
            {Role: anyllm.RoleSystem, Content: systemPrompt},
            {Role: anyllm.RoleUser, Content: userPrompt},
        },
        MaxTokens:   feature.MaxTokens,
        Temperature: &feature.Temperature,
    })
    if err != nil {
        return "", handleLLMError(err)
    }

    result := resp.Choices[0].Message.Content

    // 4. Cache
    if feature.CacheTTL > 0 {
        s.redis.Set(ctx, buildCacheKey(feature.Name, userPrompt), result, feature.CacheTTL)
    }
    return result, nil
}
```

**Streaming Completion (for SSE to client):**

```go
func (s *LLMService) StreamToSSE(
    ctx context.Context,
    w http.ResponseWriter,
    feature LLMFeature,
    systemPrompt, userPrompt string,
) error {
    // 1. Check cache — stream from cache if hit
    if feature.CacheTTL > 0 {
        cacheKey := buildCacheKey(feature.Name, userPrompt)
        if cached, err := s.redis.Get(ctx, cacheKey).Result(); err == nil {
            return streamCachedResponse(w, cached)
        }
    }

    // 2. Set SSE headers
    w.Header().Set("Content-Type", "text/event-stream")
    w.Header().Set("Cache-Control", "no-cache")
    w.Header().Set("Connection", "keep-alive")

    // 3. Resolve provider + model
    provider, _ := s.getProviderForFeature(feature)
    model := s.getModelForFeature(feature)

    // 4. Stream via any-llm-go channel-based streaming
    chunks, errs := provider.CompletionStream(ctx, anyllm.CompletionParams{
        Model:       model,
        Messages:    []anyllm.Message{
            {Role: anyllm.RoleSystem, Content: systemPrompt},
            {Role: anyllm.RoleUser, Content: userPrompt},
        },
        MaxTokens:   feature.MaxTokens,
        Temperature: &feature.Temperature,
    })

    // 5. Forward chunks as SSE events, accumulate for caching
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

    // 6. Check for stream errors
    if err := <-errs; err != nil {
        fmt.Fprintf(w, "event: error\ndata: %s\n\n", err.Error())
        flusher.Flush()
        return err
    }

    // 7. Send done event and cache
    fmt.Fprintf(w, "event: done\ndata: [DONE]\n\n")
    flusher.Flush()

    if feature.CacheTTL > 0 {
        s.redis.Set(ctx, buildCacheKey(feature.Name, userPrompt), buf.String(), feature.CacheTTL)
    }
    return nil
}
```

**Normalized Error Handling (any-llm-go provides unified error types):**

```go
func handleLLMError(err error) error {
    switch {
    case errors.Is(err, anyllm.ErrRateLimit):
        return fmt.Errorf("llm: rate limited, retry later: %w", err)
    case errors.Is(err, anyllm.ErrAuthentication):
        return fmt.Errorf("llm: auth failed, check API key: %w", err)
    case errors.Is(err, anyllm.ErrContextLength):
        return fmt.Errorf("llm: prompt too long: %w", err)
    case errors.Is(err, anyllm.ErrContentFilter):
        return fmt.Errorf("llm: content filtered: %w", err)
    default:
        return fmt.Errorf("llm: provider error: %w", err)
    }
}
```

### 5.4 Prompt Templates

```go
// internal/service/prompts.go

func (p *PromptTemplates) ExplainerSystemPrompt() string {
    return `You are a concise, expert JLPT tutor. 
When a student gets a question wrong, explain:
1. Why their choice was incorrect (1-2 sentences)
2. Why the correct answer is right, with the grammar/vocab rule (2-3 sentences)  
3. A memory tip or mnemonic if helpful (1 sentence, optional)
Use simple English. Include Japanese examples with furigana in parentheses.
Never exceed 120 words total. Be encouraging but direct.`
}

func (p *PromptTemplates) ExplainAnswer(params ExplainParams) string {
    return fmt.Sprintf(`Question: %s
Student chose: "%s" (option %d)
Correct answer: "%s" (option %d)
Grammar/Vocab reference: %s
JLPT Level: N%d

Explain why the student was wrong and what the correct rule is.`,
        params.Stem,
        params.ChosenText, params.ChosenIdx,
        params.CorrectText, params.CorrectIdx,
        params.GrammarOrVocabContext,
        params.Level,
    )
}

func (p *PromptTemplates) WordDeepDive(word string, level int) string {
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

func (p *PromptTemplates) GenerateStudyPlan(params PlanParams) string {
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
        params.Level, params.ExamDate.Format("2006-01-02"),
        int(time.Until(params.ExamDate).Hours()/24),
        strings.Join(params.WeakAreas, ", "),
        params.DailyMinutes,
    )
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

---

## 6. Frontend Specification (SvelteKit PWA)

### 6.1 Project Structure

```
jlpt-pwa/
├── src/
│   ├── lib/
│   │   ├── components/
│   │   │   ├── quiz/
│   │   │   │   ├── QuestionCard.svelte
│   │   │   │   ├── OptionsGrid.svelte
│   │   │   │   ├── ResultPanel.svelte
│   │   │   │   └── ExplainerStream.svelte   # SSE explanation renderer
│   │   │   ├── srs/
│   │   │   │   ├── ReviewCard.svelte        # 4-button FSRS rating UI
│   │   │   │   └── ReviewSession.svelte
│   │   │   ├── word/
│   │   │   │   └── WordInspector.svelte     # slide-up deep-dive panel
│   │   │   ├── listening/
│   │   │   │   ├── AudioPlayer.svelte       # speed control, line sync
│   │   │   │   ├── SpeedControl.svelte      # 0.75x / 1.0x / 1.25x
│   │   │   │   ├── Transcript.svelte        # synced, tappable lines
│   │   │   │   ├── ComprehensionQuestion.svelte
│   │   │   │   └── ListeningExercise.svelte # orchestrator component
│   │   │   └── ui/
│   │   │       ├── StreakBadge.svelte
│   │   │       ├── ProgressRing.svelte
│   │   │       └── LevelBadge.svelte
│   │   ├── stores/
│   │   │   ├── auth.ts                      # user session store
│   │   │   ├── quiz.ts                      # active quiz session
│   │   │   ├── srs.ts                       # due cards queue
│   │   │   └── progress.ts                  # weakness scores
│   │   ├── db/
│   │   │   └── idb.ts                       # IndexedDB wrapper (idb library)
│   │   └── api/
│   │       ├── client.ts                    # fetch wrapper with JWT refresh
│   │       └── sse.ts                       # SSE connection manager
│   ├── routes/
│   │   ├── +layout.svelte                   # app shell, nav
│   │   ├── +page.svelte                     # dashboard / home
│   │   ├── quiz/
│   │   │   └── [level]/
│   │   │       └── +page.svelte             # quiz screen
│   │   ├── review/
│   │   │   └── +page.svelte                 # SRS daily review (FSRS 4-button)
│   │   ├── words/
│   │   │   └── +page.svelte                 # vocabulary browser
│   │   ├── listening/
│   │   │   └── +page.svelte                 # listening lab
│   │   ├── dojo/
│   │   │   └── +page.svelte                 # sentence writing dojo
│   │   ├── plan/
│   │   │   └── +page.svelte                 # study plan viewer
│   │   └── auth/
│   │       ├── login/+page.svelte
│   │       └── register/+page.svelte
│   ├── service-worker.ts                    # Workbox config
│   └── app.html
├── static/
│   ├── manifest.json
│   └── icons/
├── vite.config.ts                           # includes vite-plugin-pwa
└── tailwind.config.ts
```

### 6.2 Key Component: ExplainerStream

```svelte
<!-- src/lib/components/quiz/ExplainerStream.svelte -->
<script lang="ts">
  import { onMount, onDestroy } from 'svelte';
  import { connectSSE } from '$lib/api/sse';

  export let answerId: string;
  export let visible: boolean = false;

  let text = '';
  let done = false;
  let sseCleanup: (() => void) | null = null;

  $: if (visible && answerId) startStream();

  function startStream() {
    text = '';
    done = false;
    sseCleanup = connectSSE(
      `/api/v1/llm/explain?answer_id=${answerId}`,
      (chunk: string) => { text += chunk; },
      () => { done = true; }
    );
  }

  onDestroy(() => sseCleanup?.());
</script>

{#if visible}
  <div class="explainer-panel" class:done>
    <div class="explainer-label">AI Explanation</div>
    <p class="explainer-text">{text}<span class="cursor" class:hidden={done}>|</span></p>
  </div>
{/if}
```

### 6.3 Key Component: ListeningExercise

```svelte
<!-- src/lib/components/listening/ListeningExercise.svelte -->
<script lang="ts">
  export let exercise: ListeningExercise;
  export let mode: 'practice' | 'exam' | 'shadow' = 'practice';

  let currentLineIndex = -1;
  let showTranscript = false;
  let playbackSpeed = 1.0;
  let playCount = 0;
  let answered = false;

  // In exam mode: auto-play twice, no transcript
  // In practice mode: manual controls, transcript toggle
  // In shadow mode: line-by-line with pauses
</script>

<div class="listening-exercise">
  <!-- Audio player with speed control -->
  <AudioPlayer
    src={exercise.audioUrl}
    speed={playbackSpeed}
    on:linechange={(e) => currentLineIndex = e.detail.index}
    on:ended={() => playCount++}
  />

  <!-- Speed selector (practice mode only) -->
  {#if mode === 'practice'}
    <SpeedControl bind:speed={playbackSpeed} options={[0.75, 1.0, 1.25]} />
  {/if}

  <!-- Transcript (togglable in practice, hidden in exam until done) -->
  {#if showTranscript || (mode === 'exam' && answered)}
    <Transcript
      lines={exercise.lines}
      activeLine={currentLineIndex}
      on:linetap={(e) => replayLine(e.detail.index)}
    />
  {/if}

  <!-- Question + options -->
  {#if mode !== 'shadow'}
    <ComprehensionQuestion
      question={exercise.question}
      disabled={mode === 'exam' && playCount < 2}
      on:answer={(e) => handleAnswer(e.detail)}
    />
  {/if}
</div>
```

### 6.4 Offline Strategy (Service Worker)

```typescript
// src/service-worker.ts (Workbox via vite-plugin-pwa)

// Cache static assets: cache-first
registerRoute(
  ({ request }) => request.destination === 'style' || request.destination === 'script',
  new CacheFirst({ cacheName: 'static-v1', plugins: [new ExpirationPlugin({ maxAgeSeconds: 30 * 24 * 60 * 60 })] })
);

// Cache API: vocab + grammar data: stale-while-revalidate
registerRoute(
  ({ url }) => url.pathname.startsWith('/api/v1/words') || url.pathname.startsWith('/api/v1/grammar'),
  new StaleWhileRevalidate({ cacheName: 'api-data-v1' })
);

// Quiz answer submission: background sync when offline
registerRoute(
  ({ url }) => url.pathname === '/api/v1/quiz/answer',
  new NetworkOnly({
    plugins: [new BackgroundSyncPlugin('answer-queue', { maxRetentionTime: 24 * 60 })]
  }),
  'POST'
);

// LLM calls: network only (no offline fallback)
registerRoute(
  ({ url }) => url.pathname.startsWith('/api/v1/llm'),
  new NetworkOnly()
);
```

### 6.5 IndexedDB Schema

```typescript
// src/lib/db/idb.ts
import { openDB } from 'idb';

const DB_NAME = 'jlpt-pwa';
const DB_VERSION = 1;

export const db = openDB(DB_NAME, DB_VERSION, {
  upgrade(db) {
    // SRS card states (synced with server, available offline)
    const cards = db.createObjectStore('srs_cards', { keyPath: 'id' });
    cards.createIndex('due_at', 'due_at');

    // Pending answer submissions (background sync queue)
    db.createObjectStore('pending_answers', { keyPath: 'localId', autoIncrement: true });

    // Cached vocabulary for offline browsing
    const words = db.createObjectStore('words', { keyPath: 'id' });
    words.createIndex('jlpt_level', 'jlpt_level');

    // Active quiz session (survives page refresh)
    db.createObjectStore('quiz_session', { keyPath: 'id' });
  }
});
```

---

## 7. LLM Integration

### 7.1 Feature Map

| Feature | Endpoint | Streaming | Default Provider | Cache TTL | Free Tier Limit |
|---|---|---|---|---|---|
| Wrong answer explainer | `GET /api/v1/llm/explain` | ✅ SSE | anthropic | 7 days | 30/hr |
| Word deep-dive | `GET /api/v1/llm/word/:word` | ✅ SSE | anthropic | 30 days | 30/hr |
| Sentence evaluator | `POST /api/v1/llm/evaluate` | ✅ SSE | anthropic | No cache | 10/hr |
| Study plan generator | `POST /api/v1/llm/plan` | ✅ SSE | anthropic | 7 days | 3/day |
| Listening script gen | `POST /api/v1/llm/listening` | ❌ Async | configurable | 30 days | 5/day |
| Question generator (internal) | CLI / cron job | ❌ Batch | configurable | N/A | Admin only |

All providers and models are overridable at runtime via `config/llm.json` without code changes.

### 7.2 LLM Provider Configuration (any-llm-go)

Per-feature token limits and temperature settings:

| Feature | Max Tokens | Temperature | Notes |
|---|---|---|---|
| Explainer | 400 | 0.3 | Factual, consistent grammar rules |
| Word deep-dive | 600 | 0.3 | Factual, structured JSON |
| Sentence evaluator | 300 | 0.4 | Slight variation in encouragement |
| Study planner | 2000 | 0.5 | Some creativity in plan variety |
| Listening script | 800 | 0.7 | Varied, natural dialogues |
| Question generator | 500 | 0.6 | Varied question stems |

### 7.3 LLM-Driven Question Generation (Internal Tool)

Used offline by admins to bulk-generate questions from grammar/vocab seeds:

```go
// cmd/generate/main.go
// Usage: ./generate --level 3 --type grammar --count 50 --review

func generateQuestions(level int, questionType string, count int) {
    // 1. Fetch grammar points / vocab for level from DB
    // 2. For each item, call llmService.Complete() with GenerateQuestion prompt
    //    (routes to whichever provider is configured for "question_gen" feature)
    // 3. Parse JSON response
    // 4. Insert into questions table with reviewed=false
    // 5. Operator reviews via admin UI before questions go live
}

// Prompt for question generation:
func (p *PromptTemplates) GenerateQuestion(params GenParams) string {
    return fmt.Sprintf(`Generate a JLPT N%d %s multiple-choice question.
Target: %s (%s)

Rules:
- 4 options (A, B, C, D), exactly one correct
- Wrong options must be plausible, not obviously wrong
- Question stem must be natural Japanese
- Difficulty appropriate for N%d level

Return JSON only:
{
  "stem": "question text with {{blank}} where applicable",
  "options": ["option A", "option B", "option C", "option D"],
  "correct_index": 0,
  "explanation": "why the correct answer is right"
}`,
        params.Level, params.Type,
        params.ItemPattern, params.ItemMeaning,
        params.Level,
    )
}
```

### 7.4 Listening Lab Architecture

#### 7.4.1 JLPT Listening Test Structure

JLPT listening sections test four specific skills. The Listening Lab generates exercises matching each format:

| JLPT Task Type | Japanese Name | What It Tests | Our Exercise Format |
|---|---|---|---|
| Task 1: Topic comprehension | 課題理解 | Listen to a situation, identify what the speaker should do next | Dialogue + "What should X do?" question with 4 text options |
| Task 2: Key point comprehension | ポイント理解 | Listen with a pre-given question, extract the specific answer | Question shown first → dialogue plays → select answer |
| Task 3: General comprehension | 概要理解 | Listen to a monologue, grasp the overall point or speaker's intent | Monologue (30-60s) → "What is the speaker's main point?" |
| Task 4: Quick response | 即時応答 | Hear one sentence, choose the natural reply (N3-N1 only) | Single sentence plays → 3 response options (audio only at first) |

#### 7.4.2 Dialogue Generation Pipeline

```
1. LLM generates structured dialogue script
   → POST /api/v1/llm/listening (internal, not SSE)
   → Returns: JSON with speakers, lines, vocab, comprehension question

2. TTS converts each line to audio
   → Per-speaker voice assignment (VOICEVOX speaker IDs or Google TTS voices)
   → Audio files stored: /audio/{level}/{exercise_id}/{line_number}.mp3

3. Audio stitched with natural pauses
   → Line gap: 300-500ms (natural conversation pace)
   → Speaker change gap: 400-600ms
   → Thinking pause (before key info): 200ms

4. Exercise packaged and cached
   → Full audio file + individual line audio (for replay)
   → Script with timestamps (for transcript sync)
   → Comprehension question + options
   → Vocabulary list with readings
```

#### 7.4.3 Listening Script Prompt Template

```go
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
    {"id": "A", "role": "customer", "gender": "female", "age": "young_adult"},
    {"id": "B", "role": "clerk", "gender": "male", "age": "adult"}
  ],
  "lines": [
    {"speaker": "A", "jp": "Japanese text", "en": "English translation", "notes": "delivery notes"}
  ],
  "question": {
    "jp": "question text in Japanese",
    "en": "question text in English",
    "options": [
      {"text": "option text", "is_correct": false},
      {"text": "option text", "is_correct": true},
      {"text": "option text", "is_correct": false},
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
        strings.Join(params.TargetGrammar, ", "),
        strings.Join(params.TargetVocab, ", "),
        params.LineCount,
    )
}
```

#### 7.4.4 TTS Provider Abstraction

```go
// internal/service/tts_service.go

type TTSProvider interface {
    Synthesize(ctx context.Context, req TTSRequest) (*TTSResult, error)
    AvailableVoices() []Voice
}

type TTSRequest struct {
    Text     string  // Japanese text to speak
    VoiceID  string  // Provider-specific voice identifier
    Speed    float64 // 0.5 (slow) to 2.0 (fast), default 1.0
    Format   string  // "mp3" | "wav" | "ogg"
}

type TTSResult struct {
    Audio    []byte
    Duration time.Duration
}

type Voice struct {
    ID     string
    Name   string
    Gender string // "male" | "female"
    Age    string // "child" | "young_adult" | "adult" | "elderly"
    Style  string // "normal" | "cheerful" | "serious"
}
```

| Provider | Pros | Cons | When to Use |
|---|---|---|---|
| VOICEVOX (self-hosted) | Free, many Japanese voices, good prosody | CPU-intensive, self-hosted only | Development, budget deployment |
| Google Cloud TTS | WaveNet/Journey voices, very natural | Costs per character, network dependent | Production (best quality) |
| OpenAI TTS | Simple API, good quality | Limited Japanese voice variety | Fallback / prototyping |

**Voice assignment strategy:**

```go
var voiceProfiles = map[string]map[string]string{
    "voicevox": {
        "female_young":  "3",  // ずんだもん
        "female_adult":  "1",  // 四国めたん
        "male_young":    "13", // 青山龍星
        "male_adult":    "2",  // 玄野武宏
    },
    "google": {
        "female_young":  "ja-JP-Neural2-B",
        "female_adult":  "ja-JP-Wavenet-B",
        "male_young":    "ja-JP-Neural2-C",
        "male_adult":    "ja-JP-Wavenet-D",
    },
}
```

#### 7.4.5 Listening Exercise Modes

**Practice Mode (default):** Play dialogue at 1.0x speed, replay individual lines by tapping transcript, speed control (0.75x / 1.0x / 1.25x), show/hide transcript toggle, after answering: full transcript + AI explanation of distractors.

**Exam Simulation Mode:** Plays twice (matching real JLPT format), no transcript visible during listening, no replay of individual lines, timer matches JLPT section timing, debrief with full transcript after section completes.

**Shadow Mode (Phase 3+):** Plays one line at a time with pause, user repeats out loud (honor system), transcript shown after each line for self-check, focuses on pronunciation and natural rhythm.

#### 7.4.6 Caching & Storage

- Generated dialogue scripts cached in Redis (TTL: 30 days)
- Synthesized audio stored in object storage (S3/R2) or local filesystem
- Each exercise produces 5-15 individual audio files + 1 stitched file
- Estimated storage per exercise: ~500KB–2MB depending on dialogue length
- Pre-generate a pool of exercises per level during seeding (Phase 3)

---

## 8. Seed Data Pipeline

### 8.1 JMDICT Parser (Go CLI)

```
Source:  http://ftp.edrdg.org/pub/Nihongo/JMdict_e.gz
License: Creative Commons Attribution-ShareAlike 4.0
Format:  XML (gzipped)

Pipeline:
  1. Download JMdict_e.gz
  2. cmd/seed/main.go --source jmdict --file JMdict_e.gz
  3. Parse XML: extract entries with <misc> tag containing "jlpt-n1" through "jlpt-n5"
     NOTE: JMdict JLPT tags are community-maintained via the jmdict-jlpt project.
           Use: https://github.com/mifunetoshiro/kanjium for more complete JLPT tagging.
  4. Normalize and insert into words table
  5. Expected counts:
       N5: ~800 words
       N4: ~1,500 words
       N3: ~3,750 words
       N2: ~6,000 words
       N1: ~10,000 words
```

### 8.2 KANJIDIC2 Parser (Go CLI)

```
Source:  http://ftp.edrdg.org/pub/Nihongo/kanjidic2.xml.gz
License: Creative Commons Attribution-ShareAlike 4.0
Filter:  <misc><jlpt> field (1–4; note: N5 kanji not explicitly tagged, infer from grade)

Pipeline:
  1. Download kanjidic2.xml.gz
  2. cmd/seed/main.go --source kanjidic --file kanjidic2.xml.gz
  3. Insert into kanji table
  4. Expected counts:
       N5:  ~100 kanji
       N4:  ~300 kanji
       N3:  ~650 kanji
       N2:  ~1,000 kanji
       N1:  ~2,000 kanji
```

### 8.3 Grammar Points (Manual CSV)

```
Format: grammar_points.csv
Columns: jlpt_level, pattern, meaning_en, explanation, example_jp, example_en, notes

Source references:
  - Nihongo So-Matome grammar series
  - A Dictionary of Japanese Grammar (Basic / Intermediate / Advanced)
  - Bunpro grammar database (for reference only)

Expected counts:
  N5: ~50 grammar patterns
  N4: ~100 patterns
  N3: ~170 patterns
  N2: ~200 patterns
  N1: ~300 patterns
```

### 8.4 Seed Command

```bash
# Full seed from scratch
go run cmd/seed/main.go \
  --jmdict   ./data/JMdict_e.gz \
  --kanjidic ./data/kanjidic2.xml.gz \
  --grammar  ./data/grammar_points.csv \
  --db-url   $DATABASE_URL

# Generate LLM questions for a level (uses any-llm-go, routes to configured provider)
go run cmd/generate/main.go \
  --level 5 \
  --type vocab_meaning \
  --count 200 \
  --db-url $DATABASE_URL
```

---

## 9. Quiz Engine

### 9.1 Question Types & Format

```typescript
// All question types share this interface on the frontend:
interface Question {
  id: string;
  type: QuestionType;
  jlpt_level: 1 | 2 | 3 | 4 | 5;
  stem: string;          // may contain {{blank}}
  options: { text: string; index: number }[];
  // audio_url only present for listening type
  audio_url?: string;
  // These are NOT sent to client before answering:
  // correct_idx, word_id, grammar_id (revealed after submission)
}

type QuestionType =
  | 'vocab_meaning'
  | 'vocab_reading'
  | 'kanji_meaning'
  | 'kanji_reading'
  | 'grammar_choose'
  | 'grammar_error'
  | 'listening'
  | 'reading';
```

### 9.2 Session Flow

```
1. User selects: Level (N5–N1) + Mode (adaptive | sequential | weak-only | mock)
2. GET /api/v1/quiz/session  → { session_id, first_question }
3. User answers → POST /api/v1/quiz/answer
   → Server returns { is_correct, correct_answer, answer_id, next_question }
4. If incorrect → client opens SSE: GET /api/v1/llm/explain?answer_id={id}
5. Repeat until session end (default: 20 questions) or user exits
6. GET /api/v1/quiz/session/{id}/summary → results, accuracy per type
```

### 9.3 Mock Exam Mode

Full JLPT format simulation with time limits:

| Level | Vocabulary | Grammar | Reading | Listening | Total Time |
|---|---|---|---|---|---|
| N5 | 25 min | — | 50 min | 40 min | ~115 min |
| N4 | 25 min | — | 55 min | 35 min | ~115 min |
| N3 | 30 min | — | 70 min | 40 min | ~140 min |
| N2 | 105 min (combined) | — | — | 50 min | ~155 min |
| N1 | 110 min (combined) | — | — | 60 min | ~170 min |

In mock mode: no AI explanations during exam. Debrief with explanations after completion.

---

## 10. Spaced Repetition System (SRS)

### 10.1 Algorithm: FSRS (Free Spaced Repetition Scheduler)

FSRS is a modern spaced repetition algorithm based on the DSR (Difficulty-Stability-Retrievability) memory model.

**Why FSRS over SM-2 for Japanese learning:**

- SM-2 jumps from 1 day → 6 days after the first correct answer; this is too aggressive for kanji where visual similarity causes interference (e.g. 持/待/特)
- FSRS models memory stability as a continuous variable rather than a discrete interval multiplier, producing smoother scheduling
- FSRS supports four rating grades (Again/Hard/Good/Easy) mapped from answer speed, giving finer signal than SM-2's binary correct/incorrect
- FSRS parameters can be optimized per-user once sufficient review data is collected (~1000 reviews)

**Dependency:**

```
go get github.com/open-spaced-repetition/go-fsrs/v3
```

**FSRS Card State:**

```go
// Each card tracks these FSRS fields
type FSRSCardState struct {
    Due           time.Time // When this card is next due
    Stability     float64   // Memory storage strength (higher = slower forgetting)
    Difficulty    float64   // Item inherent difficulty (0-10 scale)
    ElapsedDays   uint64    // Days since last review
    ScheduledDays uint64    // Days until next review was scheduled
    Reps          uint64    // Total successful repetitions
    Lapses        uint64    // Total times forgotten (rated "Again")
    State         State     // New | Learning | Review | Relearning
    LastReview    time.Time // Timestamp of last review
}
```

**Japanese-Tuned Default Parameters:**

```go
func DefaultJapaneseLearningParams() fsrs.Parameters {
    p := fsrs.DefaultParam()

    // Higher retention target (default 0.90 → 0.92)
    // Japanese has many visually similar kanji; slightly higher retention
    // prevents confusion between similar characters like 持/待/特.
    p.RequestRetention = 0.92

    // Cap maximum interval at 180 days.
    // JLPT exams happen twice per year (July and December).
    // Intervals beyond 6 months risk items becoming due after the exam.
    p.MaximumInterval = 180

    return p
}
```

**Rating Mapping from Quiz Answers:**

```go
// FSRS uses 4 ratings: Again(1), Hard(2), Good(3), Easy(4)
// We map from quiz answer data:
func mapToFSRSRating(isCorrect bool, timeTakenMs int) fsrs.Rating {
    if !isCorrect {
        return fsrs.Again  // Wrong → card re-enters learning phase
    }
    switch {
    case timeTakenMs > 10000:
        return fsrs.Hard   // Correct but hesitant (>10s)
    case timeTakenMs < 3000:
        return fsrs.Easy   // Instant recall (<3s)
    default:
        return fsrs.Good   // Normal speed correct answer
    }
}
```

**Core Review Flow:**

```go
func (s *SRSService) ReviewCard(ctx context.Context, userID, itemKey string, rating fsrs.Rating) error {
    now := time.Now()

    // 1. Load existing card or create new
    card, err := s.loadCard(ctx, userID, itemKey)
    if err != nil {
        card = &SRSCard{FSRSCard: fsrs.NewCard()}
    }

    // 2. FSRS generates scheduling options for all 4 possible ratings
    schedulingInfo := s.params.Repeat(card.FSRSCard, now)

    // 3. Apply the actual rating
    result := schedulingInfo[rating]
    card.FSRSCard = result.Card

    // 4. Persist to Redis (fast lookups) and PostgreSQL (durability)
    s.saveCard(ctx, userID, itemKey, card)
    s.updateDueQueue(ctx, userID, card)

    return nil
}
```

**Preview Schedule (UI hint):**

The frontend can show users what each rating would do before they choose:

```go
// Returns: {"again": "10 min", "hard": "1 day", "good": "3 days", "easy": "7 days"}
func (s *SRSService) PreviewSchedule(ctx context.Context, userID, itemKey string) map[string]time.Time {
    schedulingInfo := s.params.Repeat(card.FSRSCard, time.Now())
    return map[string]time.Time{
        "again": schedulingInfo[fsrs.Again].Card.Due,
        "hard":  schedulingInfo[fsrs.Hard].Card.Due,
        "good":  schedulingInfo[fsrs.Good].Card.Due,
        "easy":  schedulingInfo[fsrs.Easy].Card.Due,
    }
}
```

### 10.2 SRS Integration with Quiz

- Every quiz answer calls `srsService.OnAnswer()` which maps `(isCorrect, timeTakenMs)` to an FSRS rating
- Daily review queue: items where `Due <= NOW()`, ordered by most overdue first
- SRS review screen shows 4-button rating (Again / Hard / Good / Easy) with preview intervals
- Redis sorted set `srs:due:{user_id}` stores `item_key → due_unix_timestamp` for O(log N) queue lookups
- Queue stats endpoint returns `due_now`, `due_today`, `learning`, `review`, `new` counts

### 10.3 Future: Per-User Parameter Optimization

Once a user accumulates ~1000 reviews, FSRS parameters can be optimized from their personal review history using the `fsrs-rs` optimizer (Rust, with Go bindings). This is a Phase 4+ feature.

---

## 11. Authentication & Authorization

### 11.1 Flow

```
Register → POST /api/v1/auth/register
  → Hash password (bcrypt cost=12)
  → Create user in PostgreSQL
  → Return access_token (JWT, 15min) + set refresh_token cookie (httpOnly, 7 days)

Login → POST /api/v1/auth/login
  → Verify password
  → Same response as register

Refresh → POST /api/v1/auth/refresh
  → Read refresh_token from httpOnly cookie
  → Validate against refresh_tokens table
  → Issue new access_token + rotate refresh_token

Logout → POST /api/v1/auth/logout
  → Delete refresh_token from DB
  → Clear cookie
```

### 11.2 JWT Claims

```go
type Claims struct {
    UserID      string `json:"sub"`
    Email       string `json:"email"`
    JLPTLevel   int    `json:"level"`
    Plan        string `json:"plan"` // "free" | "pro"
    jwt.RegisteredClaims
}
// Access token: 15 minutes
// Signed with ES256 (ECDSA) — smaller than RS256, no shared secret risk
```

### 11.3 Rate Limiting (LLM endpoints)

```go
// Middleware: check Redis counter before forwarding to LLM handler
func RateLimitLLM(tier string) func(http.Handler) http.Handler {
    limits := map[string]int{
        "free": 30,  // 30 LLM calls per hour
        "pro":  200,
    }
    // Redis key: ratelimit:llm:{user_id}
    // TTL: 1 hour sliding window
}
```

---

## 12. API Reference

### Auth

| Method | Path | Auth | Description |
|---|---|---|---|
| POST | `/api/v1/auth/register` | — | Create account |
| POST | `/api/v1/auth/login` | — | Login |
| POST | `/api/v1/auth/refresh` | Cookie | Refresh access token |
| POST | `/api/v1/auth/logout` | JWT | Logout |

### Quiz

| Method | Path | Auth | Description |
|---|---|---|---|
| GET | `/api/v1/quiz/next` | JWT | Get next adaptive question |
| POST | `/api/v1/quiz/answer` | JWT | Submit answer |
| GET | `/api/v1/quiz/session/:id/summary` | JWT | Session results |

### SRS

| Method | Path | Auth | Description |
|---|---|---|---|
| GET | `/api/v1/srs/due` | JWT | Get today's due cards (FSRS) |
| POST | `/api/v1/srs/review` | JWT | Submit review rating (Again/Hard/Good/Easy) |
| GET | `/api/v1/srs/stats` | JWT | SRS queue stats |
| GET | `/api/v1/srs/preview/:item_key` | JWT | Preview schedule for all 4 ratings |

### Content

| Method | Path | Auth | Description |
|---|---|---|---|
| GET | `/api/v1/words?level=3` | JWT | List vocabulary by level |
| GET | `/api/v1/words/:id` | JWT | Single word detail |
| GET | `/api/v1/grammar?level=3` | JWT | List grammar points |
| GET | `/api/v1/grammar/:id` | JWT | Single grammar detail |

### Listening

| Method | Path | Auth | Rate Limit | Description |
|---|---|---|---|---|
| POST | `/api/v1/llm/listening` | JWT | 5/day free | Generate new listening exercise |
| GET | `/api/v1/listening/exercises?level=3&task_type=topic` | JWT | — | List cached exercises |
| GET | `/api/v1/listening/exercises/:id` | JWT | — | Get exercise with audio URLs |
| GET | `/api/v1/listening/exercises/:id/audio` | JWT | — | Stream stitched audio file |
| GET | `/api/v1/listening/exercises/:id/lines/:n/audio` | JWT | — | Stream individual line audio |

### LLM (SSE Streaming)

| Method | Path | Auth | Rate limit | Description |
|---|---|---|---|---|
| GET | `/api/v1/llm/explain?answer_id=` | JWT | 30/hr free | Wrong answer explanation |
| GET | `/api/v1/llm/word/:word?level=` | JWT | 30/hr free | Word deep-dive |
| POST | `/api/v1/llm/evaluate` | JWT | 10/hr free | Sentence evaluation |
| POST | `/api/v1/llm/plan` | JWT | 3/day free | Generate study plan |

### Progress

| Method | Path | Auth | Description |
|---|---|---|---|
| GET | `/api/v1/progress/weakness?level=3` | JWT | Weakness scores by item |
| GET | `/api/v1/progress/streak` | JWT | Streak and daily stats |
| GET | `/api/v1/progress/heatmap` | JWT | Activity heatmap data |

---

## 13. Deployment

### 13.1 Docker Compose (Development)

```yaml
# docker-compose.yml
services:
  api:
    build: .
    ports: ["8080:8080"]
    environment:
      DATABASE_URL: postgres://postgres:postgres@db:5432/jlpt?sslmode=disable
      REDIS_URL: redis://redis:6379
      JWT_PRIVATE_KEY: ${JWT_PRIVATE_KEY}
      # LLM providers (set whichever you use)
      ANTHROPIC_API_KEY: ${ANTHROPIC_API_KEY}
      OPENAI_API_KEY: ${OPENAI_API_KEY:-}
      GEMINI_API_KEY: ${GEMINI_API_KEY:-}
      # LLM routing config
      LLM_CONFIG_PATH: /app/config/llm.json
      # TTS config
      TTS_PROVIDER: voicevox
      VOICEVOX_URL: http://voicevox:50021
    depends_on: [db, redis, voicevox]

  db:
    image: postgres:16-alpine
    environment:
      POSTGRES_DB: jlpt
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: postgres
    volumes: ["pgdata:/var/lib/postgresql/data"]

  redis:
    image: redis:7-alpine
    volumes: ["redisdata:/data"]

  voicevox:
    image: voicevox/voicevox_engine:cpu-ubuntu20.04-latest
    ports: ["50021:50021"]

volumes:
  pgdata:
  redisdata:
```

### 13.2 Dockerfile (Go API)

```dockerfile
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o api ./cmd/api

FROM gcr.io/distroless/static-debian12
COPY --from=builder /app/api /api
COPY --from=builder /app/config /config
EXPOSE 8080
ENTRYPOINT ["/api"]
```

### 13.3 Environment Variables

```bash
# Required
DATABASE_URL=postgres://user:pass@host:5432/jlpt?sslmode=require
REDIS_URL=redis://:password@host:6379
JWT_PRIVATE_KEY=...          # ES256 private key (PEM)
JWT_PUBLIC_KEY=...           # ES256 public key (PEM)

# LLM providers (at least one required)
ANTHROPIC_API_KEY=sk-ant-...
OPENAI_API_KEY=sk-...        # optional, for feature routing
GEMINI_API_KEY=...           # optional, for feature routing

# LLM routing
LLM_CONFIG_PATH=./config/llm.json
# Or override individually:
LLM_DEFAULT_PROVIDER=anthropic
LLM_EXPLAINER_PROVIDER=anthropic
LLM_QUESTION_GEN_PROVIDER=gemini
LLM_QUESTION_GEN_MODEL=gemini-2.5-flash

# TTS
TTS_PROVIDER=voicevox        # or "google" or "openai"
VOICEVOX_URL=http://localhost:50021
# GOOGLE_APPLICATION_CREDENTIALS=./secrets/gcp-tts.json

# Optional
PORT=8080
LOG_LEVEL=info
CORS_ORIGIN=https://yourdomain.com
```

---

## 14. Development Phases

### Phase 1 — Foundation (Weeks 1–6)
**Goal:** Working PWA, N5 content, AI Explainer live

- [ ] Go project scaffold (Chi router, sqlc, migrations)
- [ ] PostgreSQL schema + migrations (including FSRS srs_cards table)
- [ ] Auth endpoints (register, login, refresh)
- [ ] any-llm-go provider initialization + LLMConfig loading
- [ ] JMDICT + KANJIDIC2 seed parsers
- [ ] N5 grammar CSV (50 patterns) manually curated
- [ ] Question seed: LLM-generated N5 questions (~200, reviewed)
- [ ] Quiz API: sequential mode
- [ ] Answer submission + weakness score update (Redis)
- [ ] LLM explain endpoint (SSE streaming via any-llm-go + Redis cache)
- [ ] FSRS SRS service (go-fsrs/v3) + review endpoint
- [ ] SvelteKit project scaffold + Tailwind + PWA plugin
- [ ] Auth screens (login/register)
- [ ] Quiz screen (question card, options, result panel)
- [ ] ExplainerStream component (SSE consumer)
- [ ] Service worker: cache static assets, vocab API
- [ ] Dashboard: streak, accuracy, due SRS count

### Phase 2 — Adaptive Engine (Weeks 7–14)
**Goal:** Adaptive quiz, SRS review UI, vocabulary deep-dive, N5–N3 content

- [ ] Adaptive question selection (weakness-weighted)
- [ ] SRS review screen with 4-button FSRS rating + preview intervals
- [ ] Word deep-dive LLM endpoint
- [ ] Study plan generator endpoint
- [ ] Onboarding wizard (level, exam date, weak areas)
- [ ] WordInspector component (slide-up panel)
- [ ] Progress dashboard (weakness heatmap, Chart.js)
- [ ] N4 + N3 seed data (vocab, kanji, grammar, questions)
- [ ] IndexedDB: SRS card sync, quiz session persistence

### Phase 3 — Output & Listening (Weeks 15–22)
**Goal:** Sentence Dojo, Listening Lab, N2 content

- [ ] Sentence evaluator LLM endpoint
- [ ] Listening script generator (LLM prompt + structured JSON output)
- [ ] TTS provider abstraction (VOICEVOX + Google Cloud TTS)
- [ ] Audio stitching pipeline (per-line audio + stitched file)
- [ ] Listening exercises table + CRUD endpoints
- [ ] Timed reading passage API
- [ ] Sentence Dojo screen (write + stream feedback)
- [ ] Listening Lab screen (AudioPlayer, SpeedControl, Transcript, ComprehensionQuestion)
- [ ] Practice mode + Exam simulation mode
- [ ] Reading practice screen (timed, comprehension questions)
- [ ] Push notification service (streak reminders)
- [ ] N2 seed data
- [ ] Pre-generate pool of listening exercises per level

### Phase 4 — Polish & Launch (Weeks 23–30)
**Goal:** N1, monetization, production hardening

- [ ] N1 seed data + mock exam simulator
- [ ] Stripe integration (free / pro tiers)
- [ ] LLM rate limiting per tier
- [ ] Performance audit (Lighthouse PWA score ≥ 95)
- [ ] Leaderboard + progress share card
- [ ] Admin question review UI
- [ ] Shadow mode for listening exercises
- [ ] Per-user FSRS parameter optimization (Phase 4+)
- [ ] Production deployment (Fly.io)
- [ ] Monitoring (structured logs, error alerts)

---

## Prompting Notes for LLM Implementation

When using this spec to prompt an LLM for implementation details, provide the relevant section and ask for:

1. **Full Go handler implementation** — provide the handler struct, all methods, error handling
2. **sqlc query files** — provide the `.sql` query files and the expected generated Go types
3. **Svelte component implementation** — full `.svelte` file with script, template, and styles
4. **Migration SQL** — numbered migration files for golang-migrate
5. **Test cases** — table-driven Go tests or Vitest tests for frontend
6. **any-llm-go provider setup** — initialization code for each provider with config loading
7. **TTS integration** — VOICEVOX or Google Cloud TTS client implementation

Example prompt patterns:

> "Using Section 5.2 (Quiz Service), implement the full `quiz_service.go` file in Go including all imports, the service struct with its dependencies, and all methods shown. Use the PostgreSQL schema from Section 4.1 and assume sqlc has generated types matching that schema. Include error wrapping and context propagation."

> "Using Section 5.3 (LLM Service), implement the full `llm_service.go` with any-llm-go provider registry, config loading from `config/llm.json`, the StreamToSSE method, and Redis caching. Show the main.go initialization code as well."

> "Using Section 10.1 (FSRS), implement `srs_service.go` using `go-fsrs/v3` with the Japanese-tuned parameters, Redis persistence for card states and due queues, and the OnAnswer integration with the quiz service."

> "Using Section 7.4 (Listening Lab), implement the full `listening_service.go` including dialogue generation via the LLM service, TTS synthesis via the TTS provider interface, audio stitching, and the exercise packaging pipeline."
