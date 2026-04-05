# JLPT API Backend

A Go-based REST API for the JLPT Learning Platform, providing quiz management, spaced repetition system (SRS), AI-powered tutoring, and listening exercises.

## Features

- **Authentication** - JWT-based auth with signup/login
- **Quiz System** - Adaptive quiz with difficulty levels (N5-N1)
- **Spaced Repetition System (SRS)** - FSRS-based scheduling
- **AI Tutoring** - Claude/Anthropic integration for explanations, study plans, and sentence evaluation
- **Listening Lab** - TTS-generated listening exercises with comprehension questions
- **Sentence Dojo** - AI-powered sentence writing practice
- **Database** - PostgreSQL with sqlc for type-safe queries
- **Caching** - Redis for quiz caching and LLM response caching

## Tech Stack

- **Language:** Go 1.25
- **Framework:** Chi Router
- **Database:** PostgreSQL 15+ with pgx
- **Cache:** Redis
- **AI:** Anthropic Claude API
- **TTS:** VOICEVOX (local) / Google Cloud TTS (future)
- **ORM:** sqlc (code generation from SQL)
- **Migrations:** golang-migrate

## Project Structure

```
jlpt-api/
├── cmd/
│   ├── api/           # Main API server
│   └── seed/          # Database seeding tool
├── internal/
│   ├── config/        # Configuration management
│   ├── db/
│   │   ├── generated/ # sqlc generated code
│   │   ├── migrations/# Database migrations
│   │   └── queries/   # SQL queries for sqlc
│   ├── handler/       # HTTP handlers
│   ├── middleware/    # Auth, CORS middleware
│   └── service/       # Business logic
├── pkg/
│   ├── anyllm/        # LLM provider abstraction
│   └── jmdict/        # JMdict parser
└── data/              # Grammar CSV files
```

## Quick Start

You can run dependencies either with Docker (recommended) or locally.

### Option 1: Docker Setup (Recommended)

#### Prerequisites
- Go 1.25+
- Docker & Docker Compose
- Anthropic API key (for AI features)

#### 1. Start Dependencies

```bash
# Start PostgreSQL and Redis
docker-compose up -d

# To also start VOICEVOX (for TTS features), uncomment in docker-compose.yml first
docker-compose up -d voicevox
```

#### 2. Setup Environment

```bash
cp .env.example .env
# Edit .env - the default values work with Docker
```

#### 3. Database Setup

```bash
# Run migrations
export DATABASE_URL="postgres://jlpt:jlpt_password@localhost:5432/jlpt_api?sslmode=disable"
migrate -path internal/db/migrations -database "$DATABASE_URL" up

# Seed data
go run cmd/seed/main.go \
  --jmdict ./data/JMdict_e.gz \
  --grammar ./data/grammar_n4.csv \
  --levels 4 \
  --db-url "$DATABASE_URL"
```

#### 4. Run the Server

```bash
go run cmd/api/main.go
```

### Option 2: Local Setup

#### Prerequisites

- Go 1.25+
- PostgreSQL 15+
- Redis 7+
- VOICEVOX (for TTS, optional)
- Anthropic API key (for AI features)

#### 1. Setup Environment

```bash
cp .env.example .env
# Edit .env with your local database configuration
```

#### 2. Database Setup

```bash
# Create database
createdb jlpt_api

# Run migrations
export DATABASE_URL="postgres://user:password@localhost:5432/jlpt_api?sslmode=disable"
migrate -path internal/db/migrations -database "$DATABASE_URL" up

# Seed data
go run cmd/seed/main.go \
  --jmdict ./data/JMdict_e.gz \
  --grammar ./data/grammar_n4.csv \
  --levels 4 \
  --db-url "$DATABASE_URL"
```

#### 3. Run the Server

```bash
go run cmd/api/main.go
```

The server will start on `http://localhost:8080`

## API Endpoints

### Authentication
- `POST /api/v1/auth/register` - Register new user
- `POST /api/v1/auth/login` - Login

### Quiz
- `GET /api/v1/quiz/next` - Get next question
- `POST /api/v1/quiz/answer` - Submit answer

### SRS
- `GET /api/v1/srs/due` - Get due cards
- `POST /api/v1/srs/review` - Submit review
- `GET /api/v1/srs/preview/{item_key}` - Preview schedule

### LLM (AI Tutor)
- `GET /api/v1/llm/explain` - Explain answer
- `POST /api/v1/llm/plan` - Generate study plan

### Words
- `GET /api/v1/words/{word}` - Deep dive on word

### Dojo (Phase 3)
- `GET /api/v1/dojo/prompts` - Get grammar prompts
- `POST /api/v1/dojo/evaluate` - Evaluate sentence

### Listening (Phase 3)
- `GET /api/v1/listening/exercises` - List exercises
- `GET /api/v1/listening/exercises/{id}` - Get exercise
- `POST /api/v1/llm/listening` - Generate exercise
- `GET /audio/{filename}` - Get audio file (JWT protected)

## Development

### Docker Commands

```bash
# Start all services
docker-compose up -d

# View logs
docker-compose logs -f

# Stop services
docker-compose down

# Reset database (⚠️ destroys data)
docker-compose down -v
docker-compose up -d

# Restart specific service
docker-compose restart postgres
```

### Generate Database Code

```bash
# After modifying SQL queries
sqlc generate
```

### Add Migration

```bash
# Create new migration
migrate create -ext sql -dir internal/db/migrations -seq migration_name

# Run migrations
migrate -path internal/db/migrations -database "$DATABASE_URL" up
```

### Run Tests

```bash
go test ./...
```

## Environment Variables

See `.env.example` for all available configuration options.

### Required
- `DATABASE_URL` - PostgreSQL connection string
- `JWT_PRIVATE_KEY` - RSA private key for JWT signing
- `JWT_PUBLIC_KEY` - RSA public key for JWT verification

### Optional
- `PORT` - Server port (default: 8080)
- `REDIS_URL` - Redis connection (default: redis://localhost:6379)
- `ANTHROPIC_API_KEY` - For AI features
- `VOICEVOX_BASE_URL` - For TTS (default: http://localhost:50021)
- `LOG_LEVEL` - Logging level (default: info)
- `CORS_ORIGIN` - CORS origin (default: http://localhost:5173)

## Architecture

### Request Flow
1. HTTP request → Chi Router
2. Middleware (CORS, Auth, Logging)
3. Handler (input validation, response formatting)
4. Service (business logic)
5. Database (sqlc queries)

### Key Patterns
- **Handler Layer** - HTTP-specific logic, JSON encoding
- **Service Layer** - Business logic, external API calls
- **Database Layer** - sqlc-generated type-safe queries
- **Caching** - Redis for expensive operations
- **Streaming** - SSE for LLM responses

## License

MIT
