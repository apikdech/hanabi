# JLPT PWA — Detailed Phase Breakdown & Implementation Plans

## Project Overview

A 30-week development plan to build an AI-augmented JLPT (Japanese Language Proficiency Test) PWA covering N5–N1 levels.

**Total Duration:** 30 weeks  
**Tech Stack:** Go 1.22+ (backend), SvelteKit 2.x (frontend), PostgreSQL 16, Redis 7, any-llm-go (multi-provider LLM)

---

## Phase Summary Table

| Phase | Weeks | Primary Goal | Key Deliverables | LLM Features |
|-------|-------|--------------|------------------|--------------|
| **Phase 1** | 1-6 | Foundation | Working PWA, N5 content, basic SRS, AI explainer | Wrong-answer explainer (SSE streaming) |
| **Phase 2** | 7-14 | Adaptive Engine | Adaptive quiz, SRS review UI, word deep-dive, N5-N3 | Word inspector, study planner |
| **Phase 3** | 15-22 | Output & Listening | Sentence Dojo, Listening Lab, TTS, N2 content | Sentence evaluator, listening script gen |
| **Phase 4** | 23-30 | Polish & Launch | N1, monetization, production hardening | All features rate-limited by tier |

---

## Phase 1 — Foundation (Weeks 1-6)

### Goal
Build a working PWA with N5 content, basic quiz functionality, AI-powered wrong-answer explanations, and foundational SRS.

### Detailed Scope

#### Backend (Go)
1. **Project Scaffold**
   - Chi router setup
   - Middleware (CORS, auth, rate limiting)
   - Configuration management
   - Logging and error handling

2. **Database Layer**
   - PostgreSQL schema (users, words, kanji, grammar_points, questions, user_answers, srs_cards)
   - Migrations using golang-migrate
   - sqlc query generation
   - Connection pooling

3. **Authentication**
   - JWT access tokens (15min, ES256)
   - Refresh tokens in httpOnly cookies (7 days)
   - Registration/login/logout endpoints
   - Password hashing with bcrypt (cost=12)

4. **Seed Data Pipeline**
   - JMDICT XML parser for N5 vocabulary (~800 words)
   - KANJIDIC2 XML parser for N5 kanji (~100 characters)
   - Manual CSV for N5 grammar (50 patterns)
   - CLI tool: `cmd/seed/main.go`

5. **Quiz Engine - Sequential Mode**
   - GET `/api/v1/quiz/next` - fetch next question
   - POST `/api/v1/quiz/answer` - submit answer
   - Answer persistence to PostgreSQL
   - Weakness score tracking in Redis

6. **AI Explainer (any-llm-go)**
   - LLM service with provider registry
   - SSE streaming endpoint: `GET /api/v1/llm/explain`
   - Redis caching (7 day TTL)
   - Rate limiting: 30/hr free tier
   - Anthropic as default provider

7. **SRS Service (go-fsrs/v3)**
   - FSRS card creation on first quiz answer
   - Rating mapping: (correct, timeTakenMs) → (Again/Hard/Good/Easy)
   - Due queue management in Redis
   - GET `/api/v1/srs/due` endpoint

#### Frontend (SvelteKit)
1. **Project Scaffold**
   - SvelteKit 2.x setup
   - Tailwind CSS v4 configuration
   - Vite PWA plugin (Workbox)
   - TypeScript configuration

2. **Auth Screens**
   - Registration page with form validation
   - Login page with error handling
   - JWT storage in memory + refresh handling

3. **Quiz Screen**
   - QuestionCard component (stem display)
   - OptionsGrid component (4-option selection)
   - ResultPanel component (correct/incorrect feedback)
   - Sequential mode navigation

4. **AI Explainer UI**
   - ExplainerStream component (SSE consumer)
   - Word-by-word streaming display
   - Error handling and retry logic

5. **Dashboard**
   - Streak display
   - Accuracy statistics
   - Due SRS count
   - Quick start quiz button

6. **Service Worker**
   - Cache static assets (CacheFirst, 30-day expiry)
   - Cache vocabulary API (StaleWhileRevalidate)
   - Background sync for answer submissions

#### Data
- N5 vocabulary: ~800 words (JMDICT)
- N5 kanji: ~100 characters (KANJIDIC2)
- N5 grammar: 50 patterns (manual CSV)
- N5 questions: ~200 LLM-generated (reviewed)

### Key Integrations
- **LLM:** any-llm-go with Anthropic provider
- **Database:** PostgreSQL 16 with sqlc
- **Cache:** Redis 7 for weakness scores and LLM cache
- **TTS:** Not yet (Phase 3)

### Success Criteria
- [ ] User can register, login, logout
- [ ] User can take sequential N5 quiz (20 questions)
- [ ] Wrong answers trigger AI explanation via SSE
- [ ] SRS cards created automatically from quiz answers
- [ ] Dashboard shows streak, accuracy, due count
- [ ] PWA works offline for quiz (static assets + vocab cached)
- [ ] All API calls authenticated with JWT

---

## Phase 2 — Adaptive Engine (Weeks 7-14)

### Goal
Implement adaptive quiz engine, full SRS review UI, word deep-dive feature, study plan generator, and expand content to N5-N3.

### Detailed Scope

#### Backend Enhancements
1. **Adaptive Quiz Engine**
   - Weakness-weighted question selection
   - Redis sorted set: `weakness:{user_id}:{level}`
   - Bucket selection: 60% high weakness, 30% medium, 10% low/unseen
   - Mode parameter: `adaptive` | `sequential` | `weak-only`

2. **SRS Review API**
   - GET `/api/v1/srs/due` - fetch due cards with full question data
   - POST `/api/v1/srs/review` - submit 4-button rating
   - GET `/api/v1/srs/stats` - queue statistics
   - GET `/api/v1/srs/preview/:item_key` - schedule preview

3. **Word Deep-Dive LLM Endpoint**
   - GET `/api/v1/llm/word/:word` (SSE streaming)
   - Structured JSON output: reading, meaning, nuance, synonyms, antonyms, examples
   - 30-day cache TTL
   - Anthropic provider

4. **Study Plan Generator**
   - POST `/api/v1/llm/plan` (SSE streaming)
   - Onboarding data: level, exam date, weak areas, daily minutes
   - Structured weekly plan output
   - 7-day cache TTL
   - 3/day rate limit free tier

5. **Progress API**
   - GET `/api/v1/progress/weakness?level=3` - weakness scores by item
   - GET `/api/v1/progress/streak` - streak calculation
   - GET `/api/v1/progress/heatmap` - activity data

6. **Content Expansion**
   - N4 seed: ~1,500 words, ~300 kanji, ~100 grammar patterns
   - N3 seed: ~3,750 words, ~650 kanji, ~170 grammar patterns
   - LLM-generated questions for N4-N3 (~500 each)

#### Frontend Enhancements
1. **SRS Review Screen**
   - ReviewCard component with 4-button rating (Again/Hard/Good/Easy)
   - Preview intervals before rating
   - Swipe gesture support (mobile)
   - Progress bar for session

2. **WordInspector Component**
   - Slide-up panel from any word tap
   - SSE streaming for deep-dive content
   - Tabs: Meaning / Nuance / Examples / Common Mistakes
   - Add to SRS button

3. **Progress Dashboard v2**
   - Weakness heatmap by grammar/vocab/kanji
   - Chart.js integration for progress visualization
   - Weekly accuracy trends
   - Study time tracking

4. **Onboarding Wizard**
   - Multi-step form: JLPT level, exam date, weak areas selection
   - Daily study time slider
   - Study plan preview
   - Plan storage and display

5. **IndexedDB Enhancements**
   - SRS card state sync (offline review support)
   - Quiz session persistence (survive refresh)
   - Background sync queue management

#### Data
- N4 vocabulary: ~1,500 words
- N4 kanji: ~300 characters
- N4 grammar: ~100 patterns
- N4 questions: ~500 LLM-generated
- N3 vocabulary: ~3,750 words
- N3 kanji: ~650 characters
- N3 grammar: ~170 patterns
- N3 questions: ~500 LLM-generated

### New LLM Features
| Feature | Endpoint | Streaming | Cache | Rate Limit |
|---------|----------|-----------|-------|------------|
| Word deep-dive | `GET /api/v1/llm/word/:word` | SSE | 30 days | 30/hr |
| Study planner | `POST /api/v1/llm/plan` | SSE | 7 days | 3/day |

### Success Criteria
- [ ] Adaptive mode surfaces weak areas 60% of the time
- [ ] SRS review shows 4 buttons with preview intervals
- [ ] Tapping any word opens deep-dive panel with AI analysis
- [ ] Onboarding generates personalized 60-day study plan
- [ ] Dashboard shows weakness heatmap with Chart.js
- [ ] N5-N3 content fully seeded and reviewable
- [ ] SRS works offline with IndexedDB sync

---

## Phase 3 — Output & Listening (Weeks 15-22)

### Goal
Build Sentence Dojo for output practice, Listening Lab with TTS-generated exercises, and expand to N2 content.

### Detailed Scope

#### Backend - Sentence Dojo
1. **Sentence Evaluator LLM Endpoint**
   - POST `/api/v1/llm/evaluate` (SSE streaming)
   - Input: user sentence, target grammar pattern, JLPT level
   - Output: score (1-5), grammar feedback, naturalness feedback, corrected sentence
   - No caching (each evaluation unique)
   - 10/hr rate limit free tier

#### Backend - Listening Lab
2. **TTS Provider Abstraction**
   - TTSProvider interface
   - VOICEVOX implementation (self-hosted)
   - Google Cloud TTS implementation (production)
   - Voice assignment by gender/age

3. **Listening Script Generator**
   - POST `/api/v1/llm/listening` (async, not SSE)
   - Structured JSON: speakers, lines, question, vocab highlights
   - Supports 4 JLPT task types: topic_comprehension, key_point, general_comprehension, quick_response
   - 30-day cache TTL
   - 5/day rate limit free tier

4. **Audio Pipeline**
   - Per-line TTS synthesis
   - Audio stitching with natural pauses (300-600ms gaps)
   - Storage: S3/R2 or local filesystem
   - Endpoints: full audio, individual line audio

5. **Listening Exercise API**
   - `POST /api/v1/llm/listening` - generate new exercise
   - `GET /api/v1/listening/exercises?level=3&task_type=topic` - list cached
   - `GET /api/v1/listening/exercises/:id` - get with audio URLs
   - `GET /api/v1/listening/exercises/:id/audio` - stream stitched audio
   - `GET /api/v1/listening/exercises/:id/lines/:n/audio` - stream line audio

6. **Timed Reading API**
   - Reading passage endpoints with time tracking
   - Comprehension questions per passage
   - Time limit enforcement

7. **Content Expansion**
   - N2 seed: ~6,000 words, ~1,000 kanji, ~200 grammar patterns
   - Pre-generate listening exercise pool (50 per level)

#### Frontend - Sentence Dojo
1. **Dojo Screen**
   - Grammar pattern selector
   - Japanese input with IME support
   - Submit button with loading state
   - SSE streaming for evaluation feedback
   - Score display (1-5 stars)
   - Corrected sentence comparison
   - Encouragement message

#### Frontend - Listening Lab
2. **AudioPlayer Component**
   - Play/pause/seek controls
   - Speed control: 0.75x, 1.0x, 1.25x
   - Line synchronization events
   - Exam mode: auto-play twice, no scrubbing

3. **Transcript Component**
   - Tappable lines for replay
   - Active line highlighting
   - Furigana toggle
   - Show/hide toggle (exam mode)

4. **ComprehensionQuestion Component**
   - Question display (shown before or after audio per task type)
   - 4-option selection
   - Disabled state during first play (exam mode)
   - Answer feedback with explanation

5. **ListeningExercise Orchestrator**
   - Practice mode: full controls, transcript toggle
   - Exam simulation: timed, limited plays, no transcript during audio
   - Shadow mode: line-by-line with pauses (Phase 4+)

6. **Reading Practice Screen**
   - Timed passage display
   - Comprehension questions
   - Time remaining indicator
   - Auto-submit on timeout

#### Infrastructure
7. **Push Notifications**
   - Streak reminder service
   - Daily review reminder
   - Exam countdown alerts

### New LLM Features
| Feature | Endpoint | Streaming | Cache | Rate Limit |
|---------|----------|-----------|-------|------------|
| Sentence evaluator | `POST /api/v1/llm/evaluate` | SSE | No cache | 10/hr |
| Listening script gen | `POST /api/v1/llm/listening` | Async | 30 days | 5/day |

### TTS Configuration
| Provider | Use Case | Voices |
|----------|----------|--------|
| VOICEVOX | Dev, budget | ずんだもん, 四国めたん, etc. |
| Google Cloud TTS | Production | WaveNet/Neural2 voices |

### Data
- N2 vocabulary: ~6,000 words
- N2 kanji: ~1,000 characters
- N2 grammar: ~200 patterns
- Listening exercises: 50 pre-generated per level (N5-N2)

### Success Criteria
- [ ] User can write sentences and get AI evaluation with corrections
- [ ] Listening exercises generate via LLM with TTS audio
- [ ] Practice mode: speed control, line replay, transcript toggle
- [ ] Exam mode: auto-play twice, no transcript during audio
- [ ] Reading practice with timed passages
- [ ] Push notifications for streaks and reviews
- [ ] N2 content fully seeded

---

## Phase 4 — Polish & Launch (Weeks 23-30)

### Goal
Complete N1 content, implement monetization (Stripe), production hardening, and launch.

### Detailed Scope

#### Content
1. **N1 Seed**
   - N1 vocabulary: ~10,000 words
   - N1 kanji: ~2,000 characters
   - N1 grammar: ~300 patterns
   - N1 questions: ~1,000 LLM-generated
   - Mock exam simulator with full JLPT timing

2. **Mock Exam Mode**
   - Full exam timing per level
   - Section-based navigation
   - No AI explanations during exam
   - Debrief with full analytics after completion
   - Score prediction algorithm

#### Monetization
3. **Stripe Integration**
   - Free tier: 30 LLM calls/hr, 3 study plans/day
   - Pro tier: $9.99/mo - 200 LLM calls/hr, unlimited plans, unlimited listening
   - Subscription management endpoints
   - Webhook handling for payment events

4. **Rate Limiting by Tier**
   - Middleware enhancement for tier-based limits
   - Usage tracking per user
   - Upgrade prompts at limits

#### Production Hardening
5. **Performance**
   - Lighthouse PWA audit ≥ 95 score
   - Bundle optimization
   - Image/audio lazy loading
   - Database query optimization

6. **Social Features**
   - Leaderboard (weekly XP)
   - Progress share card (image generation)
   - Social sharing integration

7. **Admin Tools**
   - Question review UI for LLM-generated content
   - Bulk approve/reject questions
   - Content quality metrics

8. **Advanced SRS**
   - Shadow mode for listening (line-by-line repeat)
   - Per-user FSRS parameter optimization (after ~1000 reviews)

9. **Deployment**
   - Fly.io production deployment
   - Domain configuration
   - SSL/TLS setup
   - CDN for static assets and audio

10. **Monitoring**
    - Structured logging (JSON)
    - Error alerting (Sentry/PagerDuty)
    - LLM cost tracking per provider
    - Usage analytics dashboard

### Success Criteria
- [ ] N1 content complete with mock exam simulator
- [ ] Stripe billing working (free/pro tiers)
- [ ] Lighthouse PWA score ≥ 95
- [ ] Leaderboard and social sharing functional
- [ ] Admin can review and approve LLM-generated questions
- [ ] Production deployed on Fly.io
- [ ] Monitoring and alerting operational

---

## Technical Architecture Decisions

### Database per Phase

| Phase | PostgreSQL Tables | Redis Usage |
|-------|-------------------|-------------|
| Phase 1 | users, words, kanji, grammar_points, questions, user_answers, srs_cards | weakness scores, LLM cache, sessions |
| Phase 2 | + study_plans | SRS due queue, listening cache |
| Phase 3 | + listening_exercises | Rate limiting counters |
| Phase 4 | + subscriptions (Stripe) | Usage tracking |

### LLM Provider Routing

All phases use **any-llm-go** for provider abstraction. Per-feature routing configurable via `config/llm.json`:

```json
{
  "default_provider": "anthropic",
  "feature_providers": {
    "explainer": "anthropic",
    "word_dive": "anthropic",
    "evaluator": "anthropic",
    "question_gen": "gemini",
    "listening": "openai"
  }
}
```

### Offline Strategy Evolution

| Phase | Offline Capability |
|-------|-------------------|
| Phase 1 | Static assets, vocab data, quiz session persistence |
| Phase 2 | + SRS card sync, background answer sync |
| Phase 3 | + Pre-downloaded listening exercises |
| Phase 4 | Full offline mode with sync queue management |

---

## Implementation Plan Documents

Each phase has a detailed implementation plan with bite-sized tasks:

1. **Phase 1 Implementation Plan** → `docs/superpowers/plans/phase-1-foundation.md`
2. **Phase 2 Implementation Plan** → `docs/superpowers/plans/phase-2-adaptive-engine.md`
3. **Phase 3 Implementation Plan** → `docs/superpowers/plans/phase-3-output-listening.md`
4. **Phase 4 Implementation Plan** → `docs/superpowers/plans/phase-4-polish-launch.md`

Each plan contains:
- Exact file paths for every change
- Complete code for every task (no placeholders)
- Test commands with expected output
- Commit instructions after each task
- DRY, YAGNI, TDD principles applied

---

## Risk Mitigation

| Risk | Mitigation Strategy |
|------|---------------------|
| LLM costs too high | Configurable provider routing; cache aggressively; rate limit |
| TTS too slow/expensive | VOICEVOX for dev; pre-generate listening pool; cache 30 days |
| FSRS tuning issues | Start with Japanese-tuned defaults; optimization deferred to Phase 4 |
| Content quality | All LLM-generated questions marked `reviewed=false` until admin approval |
| Offline sync conflicts | Last-write-wins with server timestamp; conflict UI for edge cases |

---

## Appendix: Data Volume Estimates

| Data Type | N5 | N4 | N3 | N2 | N1 | Total |
|-----------|-----|------|------|-------|-------|--------|
| Words | 800 | 1,500 | 3,750 | 6,000 | 10,000 | ~22K |
| Kanji | 100 | 300 | 650 | 1,000 | 2,000 | ~4K |
| Grammar | 50 | 100 | 170 | 200 | 300 | ~820 |
| Questions | 200 | 500 | 500 | 750 | 1,000 | ~3K |
| Listening Exercises | 50 | 50 | 50 | 50 | 50 | 250 |

*Note: Listening exercises are pre-generated pool, not per-level count.*
