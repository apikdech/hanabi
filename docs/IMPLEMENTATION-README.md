# JLPT PWA — Implementation Plans

This directory contains detailed implementation plans for building the JLPT PWA over 30 weeks, broken into 4 phases.

## 📋 Documents Overview

| Document | Phase | Weeks | Focus | Status |
|----------|-------|-------|-------|--------|
| [phase-breakdown.md](./jlpt-pwa-phase-breakdown.md) | All | 1-30 | High-level phase overview and architecture | Reference |
| [phase-1-foundation.md](./superpowers/plans/phase-1-foundation.md) | 1 | 1-6 | Core infrastructure, N5 content, basic quiz, AI explainer, SRS foundation | Ready |
| [phase-2-adaptive-engine.md](./superpowers/plans/phase-2-adaptive-engine.md) | 2 | 7-14 | Adaptive quiz, SRS review UI, word deep-dive, study plans, N5-N3 | Ready |
| [phase-3-output-listening.md](./superpowers/plans/phase-3-output-listening.md) | 3 | 15-22 | Sentence Dojo, Listening Lab, TTS, N2 content | Ready |
| [phase-4-polish-launch.md](./superpowers/plans/phase-4-polish-launch.md) | 4 | 23-30 | N1, mock exams, Stripe billing, production deployment | Ready |

## 🎯 Quick Reference

### Phase Milestones

**Phase 1 (Weeks 1-6): Foundation**
- Backend scaffold (Go + Chi + PostgreSQL + Redis)
- JWT authentication
- N5 seed data (vocab, kanji, grammar)
- Sequential quiz engine
- AI explainer with SSE streaming
- FSRS SRS foundation
- SvelteKit PWA scaffold
- Auth screens (login/register)
- Quiz screen with explainer
- Dashboard with streak display

**Phase 2 (Weeks 7-14): Adaptive Engine**
- Adaptive quiz (weakness-weighted selection)
- SRS review screen with 4-button rating
- Word deep-dive LLM endpoint
- WordInspector component
- Study plan generator
- Onboarding wizard
- Progress dashboard with heatmap
- N4 + N3 content

**Phase 3 (Weeks 15-22): Output & Listening**
- Sentence evaluator LLM endpoint
- Sentence Dojo screen
- TTS provider abstraction (VOICEVOX)
- Audio pipeline and stitching
- Listening script generator
- Listening Lab frontend
- Audio player with speed control
- Practice and exam modes
- N2 content

**Phase 4 (Weeks 23-30): Polish & Launch**
- N1 content
- Mock exam simulator
- Stripe billing integration
- Tier-based rate limiting
- Production deployment (Fly.io)
- Monitoring and alerting
- Performance optimization

## 🚀 How to Use These Plans

### For Developers

Each implementation plan follows the **superpowers:writing-plans** skill format:

1. **Task Structure**: Each task is broken into bite-sized steps (2-5 minutes each)
2. **Exact Code**: Every step includes the actual code to write (no placeholders)
3. **Test Commands**: Commands to run with expected output
4. **Commit Instructions**: When and what to commit

**Recommended approach:**
1. Use `superpowers:subagent-driven-development` to dispatch fresh subagents per task
2. Review between tasks
3. Run verification before marking complete

### Task Example

```markdown
### Task N: Feature Name

**Files:**
- Create: `path/to/new/file.go`
- Modify: `path/to/existing.go:123-145`
- Test: `tests/path/to_test.go`

- [ ] **Step 1: Write the failing test**

```go
code here
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test -v ./...`
Expected: FAIL

- [ ] **Step 3: Write minimal implementation**

```go
code here
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test -v ./...`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add -A
git commit -m "feat: description"
```
```

## 📊 Tech Stack Summary

| Layer | Technology |
|-------|------------|
| Backend | Go 1.22+, Chi v5 |
| Database | PostgreSQL 16 |
| Cache | Redis 7 |
| ORM/Queries | sqlc |
| Migrations | golang-migrate |
| Auth | JWT (access) + httpOnly cookies (refresh) |
| LLM | any-llm-go (multi-provider) |
| TTS | VOICEVOX / Google Cloud TTS |
| Frontend | SvelteKit 2.x |
| Styling | Tailwind CSS v4 |
| PWA | Vite PWA plugin (Workbox) |
| SRS Algorithm | FSRS (go-fsrs/v3) |
| Payment | Stripe |
| Deployment | Fly.io |

## 🔧 Prerequisites

Before starting implementation:

1. **Go 1.22+** installed
2. **PostgreSQL 16** running locally
3. **Redis 7** running locally
4. **Node.js 20+** for frontend
5. API keys for:
   - Anthropic (Claude)
   - Stripe (for Phase 4)

## 📝 Environment Variables

Create `.env` files for each phase:

```bash
# Backend (.env)
DATABASE_URL=postgres://postgres:postgres@localhost:5432/jlpt?sslmode=disable
REDIS_URL=redis://localhost:6379
JWT_PRIVATE_KEY=your-secret-key
JWT_PUBLIC_KEY=your-public-key
ANTHROPIC_API_KEY=sk-ant-...
STRIPE_SECRET_KEY=sk_...
STRIPE_WEBHOOK_SECRET=whsec_...

# Frontend (.env)
PUBLIC_API_URL=http://localhost:8080/api/v1
```

## 🧪 Testing Strategy

- **Backend**: Table-driven Go tests
- **Frontend**: Vitest for Svelte components
- **Integration**: Postman/Newman or curl scripts
- **E2E**: Playwright (optional for Phase 4)

## 📈 Success Criteria Per Phase

### Phase 1
- [ ] User can register, login, take N5 quiz
- [ ] Wrong answers trigger AI explanation
- [ ] SRS cards created automatically
- [ ] Dashboard shows stats
- [ ] PWA installable

### Phase 2
- [ ] Adaptive mode surfaces weak areas 60% of time
- [ ] SRS review shows 4 buttons with preview
- [ ] Word tap opens inspector
- [ ] Study plan generated from onboarding
- [ ] N5-N3 content complete

### Phase 3
- [ ] Sentence evaluation working
- [ ] Listening exercises generate with audio
- [ ] Audio player with speed control
- [ ] Practice and exam modes functional
- [ ] N2 content complete

### Phase 4
- [ ] N1 content complete
- [ ] Mock exam matches JLPT format
- [ ] Stripe billing functional
- [ ] Production deployed
- [ ] Lighthouse PWA score ≥ 95

## 🎓 Learning Outcomes

By completing these phases, you'll gain experience in:

- **Go backend development** with Chi router
- **PostgreSQL** with migrations and sqlc
- **Redis** for caching and rate limiting
- **LLM integration** with streaming and multi-provider routing
- **Spaced repetition algorithms** (FSRS)
- **PWA development** with service workers
- **Audio processing** with TTS
- **Payment integration** with Stripe
- **Production deployment** on Fly.io
- **Monitoring** with structured logging

## 🆘 Troubleshooting

### Common Issues

**Database connection fails**
- Check PostgreSQL is running: `pg_isready`
- Verify DATABASE_URL format
- Ensure database `jlpt` exists

**Redis connection fails**
- Check Redis is running: `redis-cli ping`
- Default port: 6379

**LLM streaming not working**
- Verify ANTHROPIC_API_KEY is set
- Check SSE headers are correct
- Ensure client handles streaming

**PWA not installable**
- Check manifest.json is valid
- Ensure service worker registers
- Verify HTTPS (required for PWA)

## 📚 Additional Resources

- [Chi Router Documentation](https://go-chi.io/#/README)
- [sqlc Documentation](https://docs.sqlc.dev/)
- [SvelteKit Documentation](https://kit.svelte.dev/docs)
- [FSRS Algorithm](https://github.com/open-spaced-repetition/go-fsrs)
- [any-llm-go](https://github.com/mozilla-ai/any-llm-go)
- [VOICEVOX](https://voicevox.hiroshiba.jp/)

## 📞 Support

If you encounter issues while implementing:

1. Check the specific phase's troubleshooting section
2. Verify environment variables are set correctly
3. Review the exact code provided in each task
4. Check commit history for working examples

---

**Ready to start?** Begin with [Phase 1 — Foundation](./superpowers/plans/phase-1-foundation.md)!
