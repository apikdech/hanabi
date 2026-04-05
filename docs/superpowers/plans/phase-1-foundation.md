# Phase 1 — Foundation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build working PWA with N5 content, basic quiz, AI explainer, and foundational SRS (6 weeks)

**Architecture:** Go backend with Chi router, PostgreSQL + sqlc for type-safe queries, Redis for caching/queues, SvelteKit PWA frontend with Workbox. LLM via any-llm-go with Anthropic as default.

**Tech Stack:** Go 1.22+, Chi v5, PostgreSQL 16, Redis 7, sqlc, golang-migrate, SvelteKit 2.x, Tailwind CSS v4, Vite PWA plugin, any-llm-go

---

## Task 1: Go Project Scaffold

**Files:**
- Create: `jlpt-api/go.mod`
- Create: `jlpt-api/cmd/api/main.go`
- Create: `jlpt-api/internal/config/config.go`
- Create: `jlpt-api/internal/middleware/cors.go`

- [ ] **Step 1: Initialize Go module**

```bash
cd jlpt-api
go mod init github.com/jlpt-pwa/jlpt-api
go get github.com/go-chi/chi/v5
go get github.com/go-chi/chi/v5/middleware
go get github.com/redis/go-redis/v9
go get github.com/jackc/pgx/v5
go get github.com/golang-jwt/jwt/v5
go get github.com/joho/godotenv
go get golang.org/x/crypto/bcrypt
```

- [ ] **Step 2: Write config loader**

```go
// internal/config/config.go
package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Port            string
	DatabaseURL     string
	RedisURL        string
	JWTPrivateKey   string
	JWTPublicKey    string
	JWTAccessExpiry time.Duration
	AnthropicAPIKey string
	LogLevel        string
}

func Load() (*Config, error) {
	godotenv.Load()

	jwtExpiry, _ := strconv.Atoi(getEnv("JWT_ACCESS_EXPIRY_MINUTES", "15"))

	return &Config{
		Port:            getEnv("PORT", "8080"),
		DatabaseURL:     requireEnv("DATABASE_URL"),
		RedisURL:        getEnv("REDIS_URL", "redis://localhost:6379"),
		JWTPrivateKey:   requireEnv("JWT_PRIVATE_KEY"),
		JWTPublicKey:    requireEnv("JWT_PUBLIC_KEY"),
		JWTAccessExpiry: time.Duration(jwtExpiry) * time.Minute,
		AnthropicAPIKey: getEnv("ANTHROPIC_API_KEY", ""),
		LogLevel:        getEnv("LOG_LEVEL", "info"),
	}, nil
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}

func requireEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		panic(fmt.Sprintf("required env var %s not set", key))
	}
	return v
}
```

- [ ] **Step 3: Write main.go with Chi router**

```go
// cmd/api/main.go
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jlpt-pwa/jlpt-api/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.Timeout(60 * time.Second))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}

	go func() {
		log.Printf("server starting on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("shutdown error: %v", err)
	}
	log.Println("server stopped")
}
```

- [ ] **Step 4: Write CORS middleware**

```go
// internal/middleware/cors.go
package middleware

import "net/http"

func CORS(origin string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.Header().Set("Access-Control-Allow-Credentials", "true")

			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
```

- [ ] **Step 5: Run server to verify**

```bash
cd jlpt-api
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/jlpt?sslmode=disable"
export JWT_PRIVATE_KEY="test-key-here"
export JWT_PUBLIC_KEY="test-key-here"
go run cmd/api/main.go
```

**Expected:** Server starts on :8080, health endpoint returns "ok"

- [ ] **Step 6: Commit**

```bash
cd jlpt-api
git add -A
git commit -m "feat: Go project scaffold with Chi router and config"
```

---

## Task 2: Database Schema and Migrations

**Files:**
- Create: `jlpt-api/internal/db/migrations/001_initial_schema.sql`
- Create: `jlpt-api/sqlc.yaml`
- Create: `jlpt-api/internal/db/queries/users.sql`
- Modify: `jlpt-api/cmd/api/main.go` (add db connection)

- [ ] **Step 1: Write initial migration**

```sql
-- internal/db/migrations/001_initial_schema.sql

CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE users (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  email       TEXT NOT NULL UNIQUE,
  password_hash TEXT NOT NULL,
  display_name TEXT NOT NULL,
  jlpt_target  SMALLINT NOT NULL CHECK (jlpt_target BETWEEN 1 AND 5),
  exam_date   DATE,
  created_at  TIMESTAMPTZ DEFAULT NOW(),
  updated_at  TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE words (
  id          SERIAL PRIMARY KEY,
  jlpt_level  SMALLINT NOT NULL CHECK (jlpt_level BETWEEN 1 AND 5),
  kanji       TEXT,
  reading     TEXT NOT NULL,
  meaning     TEXT[] NOT NULL,
  pos         TEXT[],
  frequency   INT DEFAULT 0,
  created_at  TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX words_level_idx ON words(jlpt_level);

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

CREATE TABLE grammar_points (
  id          SERIAL PRIMARY KEY,
  jlpt_level  SMALLINT NOT NULL CHECK (jlpt_level BETWEEN 1 AND 5),
  pattern     TEXT NOT NULL,
  meaning_en  TEXT NOT NULL,
  explanation TEXT NOT NULL,
  example_jp  TEXT NOT NULL,
  example_en  TEXT NOT NULL,
  notes       TEXT,
  created_at  TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE questions (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  jlpt_level  SMALLINT NOT NULL CHECK (jlpt_level BETWEEN 1 AND 5),
  type        TEXT NOT NULL CHECK (type IN (
    'vocab_meaning', 'vocab_reading', 'kanji_meaning', 'kanji_reading',
    'grammar_choose', 'grammar_error', 'listening', 'reading'
  )),
  stem        TEXT NOT NULL,
  options     JSONB NOT NULL,
  correct_idx SMALLINT NOT NULL,
  word_id     INT REFERENCES words(id),
  kanji_id    INT REFERENCES kanji(id),
  grammar_id  INT REFERENCES grammar_points(id),
  source      TEXT DEFAULT 'manual',
  reviewed    BOOLEAN DEFAULT false,
  created_at  TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX questions_level_type_idx ON questions(jlpt_level, type);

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

CREATE TABLE srs_cards (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  item_type       TEXT NOT NULL CHECK (item_type IN ('word', 'kanji', 'grammar')),
  item_id         INT NOT NULL,
  due_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  stability       FLOAT NOT NULL DEFAULT 0,
  difficulty      FLOAT NOT NULL DEFAULT 0,
  elapsed_days    INT NOT NULL DEFAULT 0,
  scheduled_days  INT NOT NULL DEFAULT 0,
  reps            INT NOT NULL DEFAULT 0,
  lapses          INT NOT NULL DEFAULT 0,
  state           SMALLINT NOT NULL DEFAULT 0,
  last_review     TIMESTAMPTZ,
  UNIQUE(user_id, item_type, item_id)
);
CREATE INDEX srs_due_idx ON srs_cards(user_id, due_at);
CREATE INDEX srs_state_idx ON srs_cards(user_id, state);

CREATE TABLE refresh_tokens (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  token_hash  TEXT NOT NULL UNIQUE,
  expires_at  TIMESTAMPTZ NOT NULL,
  created_at  TIMESTAMPTZ DEFAULT NOW()
);
```

- [ ] **Step 2: Create sqlc config**

```yaml
# sqlc.yaml
version: "2"
sql:
  - schema: "internal/db/migrations"
    queries: "internal/db/queries"
    engine: "postgresql"
    gen:
      go:
        package: "db"
        out: "internal/db/generated"
        sql_package: "pgx/v5"
```

- [ ] **Step 3: Write user queries**

```sql
-- internal/db/queries/users.sql

-- name: CreateUser :one
INSERT INTO users (email, password_hash, display_name, jlpt_target, exam_date)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1 LIMIT 1;

-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1 LIMIT 1;

-- name: UpdateUser :one
UPDATE users SET display_name = $2, jlpt_target = $3, exam_date = $4, updated_at = NOW()
WHERE id = $1
RETURNING *;
```

- [ ] **Step 4: Install sqlc and generate**

```bash
cd jlpt-api
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
sqlc generate
```

**Expected:** Files created in `internal/db/generated/` (db.go, models.go, users.sql.go)

- [ ] **Step 5: Install golang-migrate**

```bash
go install github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

- [ ] **Step 6: Run migrations locally**

```bash
cd jlpt-api
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/jlpt?sslmode=disable"
migrate -path internal/db/migrations -database "$DATABASE_URL" up
```

**Expected:** Tables created in PostgreSQL

- [ ] **Step 7: Commit**

```bash
cd jlpt-api
git add -A
git commit -m "feat: database schema, migrations, and sqlc queries"
```

---

## Task 3: Authentication System

**Files:**
- Create: `jlpt-api/internal/service/auth_service.go`
- Create: `jlpt-api/internal/handler/auth.go`
- Create: `jlpt-api/internal/middleware/auth.go`
- Modify: `jlpt-api/cmd/api/main.go` (wire auth routes)

- [ ] **Step 1: Write auth service**

```go
// internal/service/auth_service.go
package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jlpt-pwa/jlpt-api/internal/db/generated"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	db      generated.DBTX
	jwtPriv string
	jwtPub  string
}

func NewAuthService(db generated.DBTX, jwtPriv, jwtPub string) *AuthService {
	return &AuthService{db: db, jwtPriv: jwtPriv, jwtPub: jwtPub}
}

func (s *AuthService) HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	return string(bytes), err
}

func (s *AuthService) CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

func (s *AuthService) GenerateTokens(userID, email string, level int) (accessToken, refreshToken string, err error) {
	// Access token (15 min)
	accessClaims := jwt.MapClaims{
		"sub":   userID,
		"email": email,
		"level": level,
		"exp":   time.Now().Add(15 * time.Minute).Unix(),
	}
	access := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessToken, err = access.SignedString([]byte(s.jwtPriv))
	if err != nil {
		return "", "", err
	}

	// Refresh token (7 days)
	refresh := make([]byte, 32)
	// In production, use crypto/rand
	refreshToken = hex.EncodeToString(refresh)

	return accessToken, refreshToken, nil
}

func (s *AuthService) Register(ctx context.Context, email, password, displayName string, level int, examDate *time.Time) (*generated.User, string, string, error) {
	hash, err := s.HashPassword(password)
	if err != nil {
		return nil, "", "", err
	}

	var examDatePg pgtype.Date
	if examDate != nil {
		examDatePg = pgtype.Date{Time: *examDate, Valid: true}
	}

	queries := generated.New(s.db)
	user, err := queries.CreateUser(ctx, generated.CreateUserParams{
		Email:        email,
		PasswordHash: hash,
		DisplayName:  displayName,
		JlptTarget:   int16(level),
		ExamDate:     examDatePg,
	})
	if err != nil {
		return nil, "", "", err
	}

	access, refresh, err := s.GenerateTokens(user.ID.String(), user.Email, level)
	if err != nil {
		return nil, "", "", err
	}

	return &user, access, refresh, nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (*generated.User, string, string, error) {
	queries := generated.New(s.db)
	user, err := queries.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, "", "", fmt.Errorf("invalid credentials")
	}

	if !s.CheckPassword(user.PasswordHash, password) {
		return nil, "", "", fmt.Errorf("invalid credentials")
	}

	access, refresh, err := s.GenerateTokens(user.ID.String(), user.Email, int(user.JlptTarget))
	if err != nil {
		return nil, "", "", err
	}

	return &user, access, refresh, nil
}
```

- [ ] **Step 2: Write auth handler**

```go
// internal/handler/auth.go
package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/jlpt-pwa/jlpt-api/internal/service"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

type registerRequest struct {
	Email       string     `json:"email"`
	Password    string     `json:"password"`
	DisplayName string     `json:"display_name"`
	JlptLevel   int        `json:"jlpt_level"`
	ExamDate    *time.Time `json:"exam_date,omitempty"`
}

type authResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	User         userResponse `json:"user"`
}

type userResponse struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	DisplayName string `json:"display_name"`
	JlptLevel   int    `json:"jlpt_level"`
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	user, access, refresh, err := h.authService.Register(r.Context(), req.Email, req.Password, req.DisplayName, req.JlptLevel, req.ExamDate)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Set refresh token cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    refresh,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
		Path:     "/",
		MaxAge:   7 * 24 * 60 * 60, // 7 days
	})

	resp := authResponse{
		AccessToken:  access,
		RefreshToken: refresh,
		User: userResponse{
			ID:          user.ID.String(),
			Email:       user.Email,
			DisplayName: user.DisplayName,
			JlptLevel:   int(user.JlptTarget),
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	user, access, refresh, err := h.authService.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    refresh,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
		Path:     "/",
		MaxAge:   7 * 24 * 60 * 60,
	})

	resp := authResponse{
		AccessToken:  access,
		RefreshToken: refresh,
		User: userResponse{
			ID:          user.ID.String(),
			Email:       user.Email,
			DisplayName: user.DisplayName,
			JlptLevel:   int(user.JlptTarget),
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
```

- [ ] **Step 3: Write JWT middleware**

```go
// internal/middleware/auth.go
package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type contextKey string
const UserContextKey contextKey = "user"

type UserContext struct {
	UserID    string
	Email     string
	JlptLevel int
}

func JWTAuth(jwtSecret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				http.Error(w, "missing authorization header", http.StatusUnauthorized)
				return
			}

			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				http.Error(w, "invalid authorization header", http.StatusUnauthorized)
				return
			}

			token, err := jwt.Parse(parts[1], func(token *jwt.Token) (interface{}, error) {
				return []byte(jwtSecret), nil
			})
			if err != nil || !token.Valid {
				http.Error(w, "invalid token", http.StatusUnauthorized)
				return
			}

			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				http.Error(w, "invalid token claims", http.StatusUnauthorized)
				return
			}

			userCtx := UserContext{
				UserID:    claims["sub"].(string),
				Email:     claims["email"].(string),
				JlptLevel: int(claims["level"].(float64)),
			}

			ctx := context.WithValue(r.Context(), UserContextKey, userCtx)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func GetUserFromContext(ctx context.Context) (UserContext, bool) {
	user, ok := ctx.Value(UserContextKey).(UserContext)
	return user, ok
}
```

- [ ] **Step 4: Wire routes in main.go**

Add to `cmd/api/main.go` imports and router setup:

```go
// Add to imports
"github.com/jlpt-pwa/jlpt-api/internal/handler"
appmiddleware "github.com/jlpt-pwa/jlpt-api/internal/middleware"
"github.com/jlpt-pwa/jlpt-api/internal/service"
"github.com/jackc/pgx/v5/pgxpool"

// Add before server start
dbpool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
if err != nil {
    log.Fatalf("failed to connect to db: %v", err)
}
defer dbpool.Close()

authService := service.NewAuthService(dbpool, cfg.JWTPrivateKey, cfg.JWTPublicKey)
authHandler := handler.NewAuthHandler(authService)

r.Use(appmiddleware.CORS("http://localhost:5173"))

r.Route("/api/v1", func(r chi.Router) {
    r.Route("/auth", func(r chi.Router) {
        r.Post("/register", authHandler.Register)
        r.Post("/login", authHandler.Login)
    })
})
```

- [ ] **Step 5: Run server and test registration**

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123","display_name":"Test User","jlpt_level":5}'
```

**Expected:** JSON response with access_token, refresh_token, and user object

- [ ] **Step 6: Commit**

```bash
git add -A
git commit -m "feat: JWT authentication with register/login endpoints"
```

---

## Task 4: N5 Seed Data Pipeline

**Files:**
- Create: `jlpt-api/cmd/seed/main.go`
- Create: `jlpt-api/pkg/jmdict/parser.go`
- Create: `jlpt-api/data/grammar_points.csv`

- [ ] **Step 1: Create JMDICT parser**

```go
// pkg/jmdict/parser.go
package jmdict

import (
	"encoding/xml"
	"io"
)

type JMdict struct {
	Entries []Entry `xml:"entry"`
}

type Entry struct {
	EntSeq   string    `xml:"ent_seq"`
	KEle     []KEle    `xml:"k_ele"`
	REle     []REle    `xml:"r_ele"`
	Sense    []Sense   `xml:"sense"`
	Misc     []string  `xml:"misc"`
}

type KEle struct {
	Keb string `xml:"keb"`
}

type REle struct {
	Reb string `xml:"reb"`
}

type Sense struct {
	Gloss []Gloss `xml:"gloss"`
	Pos   []string `xml:"pos"`
	Misc  []string `xml:"misc"`
}

type Gloss struct {
	Content string `xml:",chardata"`
}

func Parse(r io.Reader) (*JMdict, error) {
	var dict JMdict
	decoder := xml.NewDecoder(r)
	if err := decoder.Decode(&dict); err != nil {
		return nil, err
	}
	return &dict, nil
}

func (e *Entry) GetJlptLevel() int {
	for _, sense := range e.Sense {
		for _, misc := range sense.Misc {
			switch misc {
			case "jlpt-n1": return 1
			case "jlpt-n2": return 2
			case "jlpt-n3": return 3
			case "jlpt-n4": return 4
			case "jlpt-n5": return 5
			}
		}
	}
	return 0
}

func (e *Entry) GetKanji() string {
	if len(e.KEle) > 0 {
		return e.KEle[0].Keb
	}
	return ""
}

func (e *Entry) GetReading() string {
	if len(e.REle) > 0 {
		return e.REle[0].Reb
	}
	return ""
}

func (e *Entry) GetMeanings() []string {
	var meanings []string
	for _, sense := range e.Sense {
		for _, gloss := range sense.Gloss {
			meanings = append(meanings, gloss.Content)
		}
	}
	return meanings
}

func (e *Entry) GetPos() []string {
	var pos []string
	for _, sense := range e.Sense {
		pos = append(pos, sense.Pos...)
	}
	return pos
}
```

- [ ] **Step 2: Create seed command**

```go
// cmd/seed/main.go
package main

import (
	"compress/gzip"
	"context"
	"encoding/csv"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jlpt-pwa/jlpt-api/internal/db/generated"
	"github.com/jlpt-pwa/jlpt-api/pkg/jmdict"
)

func main() {
	var (
		jmdictFile   = flag.String("jmdict", "", "Path to JMdict_e.gz")
		kanjidicFile = flag.String("kanjidic", "", "Path to kanjidic2.xml.gz")
		grammarFile  = flag.String("grammar", "", "Path to grammar_points.csv")
		dbURL        = flag.String("db-url", "", "Database URL")
	)
	flag.Parse()

	ctx := context.Background()

	dbpool, err := pgxpool.New(ctx, *dbURL)
	if err != nil {
		log.Fatal(err)
	}
	defer dbpool.Close()

	queries := generated.New(dbpool)

	if *jmdictFile != "" {
		if err := seedJmdict(ctx, queries, *jmdictFile); err != nil {
			log.Fatalf("jmdict seed failed: %v", err)
		}
	}

	if *grammarFile != "" {
		if err := seedGrammar(ctx, queries, *grammarFile); err != nil {
			log.Fatalf("grammar seed failed: %v", err)
		}
	}

	fmt.Println("seed completed")
}

func seedJmdict(ctx context.Context, queries *generated.Queries, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer gz.Close()

	dict, err := jmdict.Parse(gz)
	if err != nil {
		return err
	}

	count := 0
	for _, entry := range dict.Entries {
		level := entry.GetJlptLevel()
		if level == 0 {
			continue
		}

		// Only seed N5 for Phase 1
		if level != 5 {
			continue
		}

		_, err := queries.CreateWord(ctx, generated.CreateWordParams{
			JlptLevel: int16(level),
			Kanji:     entry.GetKanji(),
			Reading:   entry.GetReading(),
			Meaning:   entry.GetMeanings(),
			Pos:       entry.GetPos(),
		})
		if err != nil {
			log.Printf("failed to insert word %s: %v", entry.GetKanji(), err)
			continue
		}
		count++
	}

	fmt.Printf("seeded %d N5 words\n", count)
	return nil
}

func seedGrammar(ctx context.Context, queries *generated.Queries, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	reader := csv.NewReader(f)
	records, err := reader.ReadAll()
	if err != nil {
		return err
	}

	// Skip header
	for i, record := range records {
		if i == 0 {
			continue
		}
		if len(record) < 7 {
			continue
		}

		level := 5 // Phase 1: only N5

		_, err := queries.CreateGrammarPoint(ctx, generated.CreateGrammarPointParams{
			JlptLevel: int16(level),
			Pattern:   record[1],
			MeaningEn: record[2],
			Explanation: record[3],
			ExampleJp: record[4],
			ExampleEn: record[5],
			Notes:     record[6],
		})
		if err != nil {
			log.Printf("failed to insert grammar %s: %v", record[1], err)
			continue
		}
	}

	fmt.Println("seeded grammar points")
	return nil
}
```

- [ ] **Step 3: Create N5 grammar CSV**

```csv
# data/grammar_points.csv
jlpt_level,pattern,meaning_en,explanation,example_jp,example_en,notes
5,です,polite copula (is/am/are),Attaches to nouns and adjectives to make polite sentences,私は学生です。,I am a student.,Also contracted to 'っす in casual speech
5,ます,polite verb ending,Added to verb stems to make polite present/future tense,行きます。,I will go.,Negative is ません
5,は,topic marker,Marks the topic of a sentence (read as 'wa'),私は日本語を勉強します。,As for me I study Japanese.,Contrasts with が (subject marker)
5,が,subject marker,Marks the grammatical subject of a sentence,雨が降っています。,Rain is falling.,Required with certain predicates like ほしい
5,を,direct object marker,Marks the direct object of a verb,本を読みます。,I read a book.,Particle pronounced 'o'
5,に,time/location marker,Marks specific time or target of movement,3時に会いましょう。,Let's meet at 3 o'clock.,Also marks indirect objects
5,で,location of action,Marks where an action takes place,図書館で勉強します。,I study at the library.,Not used with existence verbs
5,へ,direction marker,Marks direction of movement (read as 'e'),日本へ行きます。,I go to Japan.,Similar to に but emphasizes direction
5,から,from/since,Marks starting point in time or space,9時から始まります。,It starts from 9 o'clock.,Also used for 'because' at sentence end
5,まで,to/until,Marks ending point in time or space,5時まで働きます。,I work until 5 o'clock.,Often paired with から
5,と,and/with,Connects nouns in a complete list,りんごとバナナを買いました。,I bought apples and bananas.,Only for complete lists
5,や,and/etc.,Connects nouns as examples,本や雑誌を読みます。,I read books and magazines (among other things).,Implies other items exist
5,の,possessive/modifier,Shows possession or noun modification,私の本,My book,Also nominalizes verbs/adjectives
5,も,also/too,Replaces は/が/を to mean 'also',私も行きます。,I will also go.,Can be used multiple times in a sentence
5,これ,this one,Demonstrative pronoun for things near speaker,これは本です。,This is a book.,ko- group = near speaker
5,それ,that one,Demonstrative for things near listener,それはペンですか。,Is that a pen?,so- group = near listener
5,あれ,that one over there,Demonstrative for things far from both,あれは山です。,That over there is a mountain.,a- group = far from both
5,この,this,Modifies a noun (followed by noun),この本は面白いです。,This book is interesting.,ko- + の
5,その,that,Modifies noun near listener,その人は誰ですか。,Who is that person?,so- + の
5,あの,that over there,Modifies noun far from both,あの建物は病院です。,That building over there is a hospital.,a- + の
5,ここ,here,Location near speaker,ここは図書館です。,This place is a library.,Location ko-so-a-do pattern
5,そこ,there,Location near listener,そこに座ってください。,Please sit there.
5,あそこ,over there,Location far from both,あそこにあります。,It's over there.
5,どこ,where,Question word for location,図書館はどこですか。,Where is the library?
5,だれ,who,Question word for people,あの人はだれですか。,Who is that person?,Also written 誰
5,なに/なん,what,Question word for things,これはなんですか。,What is this?,なに/なん depends on what follows
5,いつ,when,Question word for time,いつ行きますか。,When will you go?,Cannot take particle に
5,いくら,how much,Question word for price,これはいくらですか。,How much is this?,Also used for 'how many'
5,たい,want to (verb),Expresses desire to do an action,日本に行きたいです。,I want to go to Japan.,Only for first person
5,ませんか,won't you?,Polite invitation/suggestion,一緒に食べませんか。,Won't you eat with me?,Polite negative question
5,ましょう,let's,Polite suggestion or offer to do together,行きましょう。,Let's go.,Includes speaker
5,たいですね,I wish (empathy),Expresses empathy with someone's desire,休みたいですね。,You want to rest don't you.,Used with third person
5,がほしい,want (noun),Expresses desire for a noun,車がほしいです。,I want a car.,Only for first person
5,をください,please give me,Requests something politely,これをください。,Please give me this.,Polite request
5,があります,there is (animate),Exists/has animate things,犬がいます。,There is a dog.,For living/moving things
5,があります,there is (inanimate),Exists/has inanimate things,本があります。,There is a book.,For non-living things
5,に/へ行きます,go to,Movement toward a location,学校に行きます。,I go to school.,に focuses on destination
5,に/へ来ます,come to,Movement toward speaker's location,ここに来てください。,Please come here.,Perspective matters
5,をします,do,General action verb,掃除をします。,I do cleaning.,Many compound verbs use this
5,を買います,buy,Purchase something,本を買いました。,I bought a book.,Particle を required
5,を食べます,eat,Consume food,ご飯を食べます。,I eat rice/meal.,Polite: 食べます
5,を飲みます,drink,Consume beverages,水を飲みます。,I drink water.,Also used for things like soup
5,を見ます,see/watch,Visual perception,テレビを見ます。,I watch TV.,見る→見ます
5,を聞きます,hear/listen,Auditory perception,音楽を聞きます。,I listen to music.,聞く→聞きます
5,を読みます,read,Read written material,新聞を読みます。,I read the newspaper.,読む→読みます
5,を書きます,write,Write text,手紙を書きます。,I write a letter.,書く→書きます
5,を話します,speak/talk,Speak a language or converse,日本語を話します。,I speak Japanese.,話す→話します
5,を使います,use,Use something,コンピューターを使います。,I use a computer.,使う→使います
5,を作ります,make,Create/make something,料理を作ります。,I cook/make food.,作る→作ります
5,わかります,understand,Comprehension,日本語がわかります。,I understand Japanese.,Intransitive
```

- [ ] **Step 4: Add sqlc queries for seeding**

```sql
-- Add to internal/db/queries/users.sql (or create words.sql)

-- name: CreateWord :one
INSERT INTO words (jlpt_level, kanji, reading, meaning, pos)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetWordsByLevel :many
SELECT * FROM words WHERE jlpt_level = $1 ORDER BY frequency DESC;

-- name: CreateGrammarPoint :one
INSERT INTO grammar_points (jlpt_level, pattern, meaning_en, explanation, example_jp, example_en, notes)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: GetGrammarByLevel :many
SELECT * FROM grammar_points WHERE jlpt_level = $1 ORDER BY id;
```

- [ ] **Step 5: Regenerate sqlc**

```bash
cd jlpt-api
sqlc generate
```

- [ ] **Step 6: Download JMDICT and test seeding**

```bash
cd jlpt-api
curl -o data/JMdict_e.gz http://ftp.edrdg.org/pub/Nihongo/JMdict_e.gz

go run cmd/seed/main.go \
  --jmdict ./data/JMdict_e.gz \
  --grammar ./data/grammar_points.csv \
  --db-url "postgres://postgres:postgres@localhost:5432/jlpt?sslmode=disable"
```

**Expected:** "seeded X N5 words" and "seeded grammar points"

- [ ] **Step 7: Commit**

```bash
git add -A
git commit -m "feat: N5 seed data pipeline with JMDICT parser and grammar CSV"
```

---

## Task 5: Quiz Engine - Sequential Mode

**Files:**
- Create: `jlpt-api/internal/service/quiz_service.go`
- Create: `jlpt-api/internal/handler/quiz.go`
- Create: `jlpt-api/internal/db/queries/questions.sql`
- Modify: `jlpt-api/cmd/api/main.go` (wire quiz routes)

- [ ] **Step 1: Write question queries**

```sql
-- internal/db/queries/questions.sql

-- name: CreateQuestion :one
INSERT INTO questions (jlpt_level, type, stem, options, correct_idx, word_id, grammar_id, source)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: GetQuestion :one
SELECT * FROM questions WHERE id = $1;

-- name: GetQuestionsByLevelType :many
SELECT * FROM questions 
WHERE jlpt_level = $1 AND type = $2 
ORDER BY created_at
LIMIT $3 OFFSET $4;

-- name: GetRandomQuestionByLevel :one
SELECT * FROM questions 
WHERE jlpt_level = $1 
ORDER BY RANDOM() 
LIMIT 1;

-- name: CreateUserAnswer :one
INSERT INTO user_answers (user_id, question_id, chosen_idx, is_correct, time_taken_ms)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetUserAnswersByUser :many
SELECT * FROM user_answers 
WHERE user_id = $1 
ORDER BY answered_at DESC
LIMIT $2;
```

- [ ] **Step 2: Regenerate sqlc**

```bash
cd jlpt-api
sqlc generate
```

- [ ] **Step 3: Write quiz service**

```go
// internal/service/quiz_service.go
package service

import (
	"context"
	"fmt"

	"github.com/jlpt-pwa/jlpt-api/internal/db/generated"
	"github.com/redis/go-redis/v9"
)

type QuizService struct {
	db    *generated.Queries
	redis *redis.Client
}

func NewQuizService(db *generated.Queries, redis *redis.Client) *QuizService {
	return &QuizService{db: db, redis: redis}
}

func (s *QuizService) GetNextQuestion(ctx context.Context, userID string, level int, mode string) (*generated.Question, error) {
	// Phase 1: Sequential mode only
	return s.db.GetRandomQuestionByLevel(ctx, int16(level))
}

type AnswerResult struct {
	IsCorrect     bool   `json:"is_correct"`
	CorrectAnswer string `json:"correct_answer"`
	AnswerID      string `json:"answer_id"`
}

func (s *QuizService) SubmitAnswer(ctx context.Context, userID string, questionID string, chosenIdx int, timeTakenMs int) (*AnswerResult, error) {
	// Get question
	question, err := s.db.GetQuestion(ctx, questionID)
	if err != nil {
		return nil, fmt.Errorf("question not found: %w", err)
	}

	isCorrect := int(question.CorrectIdx) == chosenIdx

	// Persist answer
	answer, err := s.db.CreateUserAnswer(ctx, generated.CreateUserAnswerParams{
		UserID:      userID,
		QuestionID:  questionID,
		ChosenIdx:   int16(chosenIdx),
		IsCorrect:   isCorrect,
		TimeTakenMs: int32(timeTakenMs),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to save answer: %w", err)
	}

	// Update weakness score in Redis
	s.updateWeaknessScore(ctx, userID, int(question.JlptLevel), questionID, isCorrect)

	// Get correct answer text from options
	var correctAnswer string
	// Options is JSONB - in real implementation, parse it
	correctAnswer = fmt.Sprintf("Option %d", question.CorrectIdx)

	return &AnswerResult{
		IsCorrect:     isCorrect,
		CorrectAnswer: correctAnswer,
		AnswerID:      answer.ID.String(),
	}, nil
}

func (s *QuizService) updateWeaknessScore(ctx context.Context, userID string, level int, questionID string, isCorrect bool) {
	key := fmt.Sprintf("weakness:%s:%d", userID, level)
	alpha := 0.3

	current, _ := s.redis.ZScore(ctx, key, questionID).Result()
	var next float64
	if isCorrect {
		next = current * (1 - alpha)
	} else {
		next = current*(1-alpha) + 1.0*alpha
	}
	s.redis.ZAdd(ctx, key, redis.Z{Score: next, Member: questionID})
}
```

- [ ] **Step 4: Write quiz handler**

```go
// internal/handler/quiz.go
package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/jlpt-pwa/jlpt-api/internal/service"
	appmiddleware "github.com/jlpt-pwa/jlpt-api/internal/middleware"
)

type QuizHandler struct {
	quizService *service.QuizService
}

func NewQuizHandler(quizService *service.QuizService) *QuizHandler {
	return &QuizHandler{quizService: quizService}
}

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
		mode = "sequential"
	}

	question, err := h.quizService.GetNextQuestion(r.Context(), user.UserID, level, mode)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(question)
}

type submitAnswerRequest struct {
	QuestionID  string `json:"question_id"`
	ChosenIdx   int    `json:"chosen_idx"`
	TimeTakenMs int    `json:"time_taken_ms"`
}

func (h *QuizHandler) SubmitAnswer(w http.ResponseWriter, r *http.Request) {
	user, ok := appmiddleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req submitAnswerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := h.quizService.SubmitAnswer(r.Context(), user.UserID, req.QuestionID, req.ChosenIdx, req.TimeTakenMs)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}
```

- [ ] **Step 5: Wire quiz routes in main.go**

Add to `cmd/api/main.go`:

```go
// Add to imports
"github.com/redis/go-redis/v9"

// Add before route setup
redisClient := redis.NewClient(&redis.Options{
    Addr: cfg.RedisURL,
})

queries := generated.New(dbpool)
quizService := service.NewQuizService(queries, redisClient)
quizHandler := handler.NewQuizHandler(quizService)

// Add inside /api/v1 route
r.Route("/quiz", func(r chi.Router) {
    r.Use(appmiddleware.JWTAuth(cfg.JWTPrivateKey))
    r.Get("/next", quizHandler.GetNextQuestion)
    r.Post("/answer", quizHandler.SubmitAnswer)
})
```

- [ ] **Step 6: Seed sample N5 questions for testing**

```sql
-- internal/db/migrations/002_sample_n5_questions.sql

INSERT INTO questions (jlpt_level, type, stem, options, correct_idx, source) VALUES
(5, 'vocab_meaning', 'What does 「りんご」 mean?', '[{"text":"Apple","index":0},{"text":"Orange","index":1},{"text":"Banana","index":2},{"text":"Grape","index":3}]'::jsonb, 0, 'manual'),
(5, 'vocab_meaning', 'What does 「本」 mean?', '[{"text":"Book","index":0},{"text":"Pen","index":1},{"text":"Desk","index":2},{"text":"Chair","index":3}]'::jsonb, 0, 'manual'),
(5, 'grammar_choose', '私＿＿学生です。', '[{"text":"は","index":0},{"text":"が","index":1},{"text":"を","index":2},{"text":"に","index":3}]'::jsonb, 0, 'manual');
```

- [ ] **Step 7: Test quiz endpoints**

```bash
# Get a token first
token=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123"}' | jq -r '.access_token')

# Get next question
curl -H "Authorization: Bearer $token" \
  "http://localhost:8080/api/v1/quiz/next?level=5&mode=sequential"

# Submit answer (replace question_id with actual UUID)
curl -X POST -H "Authorization: Bearer $token" \
  -H "Content-Type: application/json" \
  -d '{"question_id":"...","chosen_idx":0,"time_taken_ms":3000}' \
  http://localhost:8080/api/v1/quiz/answer
```

- [ ] **Step 8: Commit**

```bash
git add -A
git commit -m "feat: sequential quiz engine with answer submission"
```

---

## Task 6: LLM Service and AI Explainer

**Files:**
- Create: `jlpt-api/internal/service/llm_service.go`
- Create: `jlpt-api/internal/service/prompts.go`
- Create: `jlpt-api/internal/handler/llm.go`
- Modify: `jlpt-api/cmd/api/main.go` (wire LLM)

- [ ] **Step 1: Install any-llm-go**

```bash
cd jlpt-api
go get github.com/mozilla-ai/any-llm-go
go get github.com/mozilla-ai/any-llm-go/providers/anthropic
```

- [ ] **Step 2: Write prompt templates**

```go
// internal/service/prompts.go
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
	Stem                    string
	ChosenText              string
	ChosenIdx               int
	CorrectText             string
	CorrectIdx              int
	GrammarOrVocabContext   string
	Level                   int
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
```

- [ ] **Step 3: Write LLM service**

```go
// internal/service/llm_service.go
package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"
	"time"

	anyllm "github.com/mozilla-ai/any-llm-go"
	"github.com/mozilla-ai/any-llm-go/providers/anthropic"
	"github.com/redis/go-redis/v9"
)

type LLMService struct {
	provider  anyllm.Provider
	redis     *redis.Client
	prompts   *PromptTemplates
	cacheTTL  time.Duration
}

func NewLLMService(redis *redis.Client, apiKey string) (*LLMService, error) {
	provider, err := anthropic.New()
	if err != nil {
		return nil, err
	}

	return &LLMService{
		provider: provider,
		redis:    redis,
		prompts:  NewPrompts(),
		cacheTTL: 7 * 24 * time.Hour, // 7 days
	}, nil
}

func (s *LLMService) buildCacheKey(feature, prompt string) string {
	hash := sha256.Sum256([]byte(prompt))
	return fmt.Sprintf("llm:%s:%s", feature, hex.EncodeToString(hash[:]))
}

func (s *LLMService) StreamExplanation(
	ctx context.Context,
	w http.ResponseWriter,
	params ExplainParams,
) error {
	systemPrompt := s.prompts.ExplainerSystemPrompt()
	userPrompt := s.prompts.ExplainAnswer(params)

	cacheKey := s.buildCacheKey("explainer", userPrompt)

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
		MaxTokens:   400,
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

	// Cache result
	s.redis.Set(ctx, cacheKey, buf.String(), s.cacheTTL)
	return nil
}

func (s *LLMService) streamCachedResponse(w http.ResponseWriter, cached string) error {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher := w.(http.Flusher)
	fmt.Fprintf(w, "data: %s\n\n", cached)
	flusher.Flush()
	fmt.Fprintf(w, "event: done\ndata: [DONE]\n\n")
	flusher.Flush()
	return nil
}

func ptr[T any](v T) *T { return &v }
```

- [ ] **Step 4: Write LLM handler**

```go
// internal/handler/llm.go
package handler

import (
	"net/http"

	"github.com/jlpt-pwa/jlpt-api/internal/service"
	appmiddleware "github.com/jlpt-pwa/jlpt-api/internal/middleware"
)

type LLMHandler struct {
	llmService *service.LLMService
	quizService *service.QuizService
}

func NewLLMHandler(llmService *service.LLMService, quizService *service.QuizService) *LLMHandler {
	return &LLMHandler{
		llmService: llmService,
		quizService: quizService,
	}
}

func (h *LLMHandler) ExplainAnswer(w http.ResponseWriter, r *http.Request) {
	user, ok := appmiddleware.GetUserFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	_ = user // Used for rate limiting in future

	answerID := r.URL.Query().Get("answer_id")
	if answerID == "" {
		http.Error(w, "answer_id required", http.StatusBadRequest)
		return
	}

	// In real implementation, fetch answer details from DB
	// For now, use mock params
	params := service.ExplainParams{
		Stem:                  "What does 「りんご」 mean?",
		ChosenText:            "Orange",
		ChosenIdx:             1,
		CorrectText:           "Apple",
		CorrectIdx:            0,
		GrammarOrVocabContext: "Basic N5 vocabulary",
		Level:                 5,
	}

	if err := h.llmService.StreamExplanation(r.Context(), w, params); err != nil {
		// Error already sent as SSE event
		return
	}
}
```

- [ ] **Step 5: Wire LLM routes**

Add to `cmd/api/main.go`:

```go
// Add inside /api/v1 route
llmService, err := service.NewLLMService(redisClient, cfg.AnthropicAPIKey)
if err != nil {
    log.Fatalf("failed to create LLM service: %v", err)
}
llmHandler := handler.NewLLMHandler(llmService, quizService)

r.Route("/llm", func(r chi.Router) {
    r.Use(appmiddleware.JWTAuth(cfg.JWTPrivateKey))
    r.Get("/explain", llmHandler.ExplainAnswer)
})
```

- [ ] **Step 6: Test SSE endpoint**

```bash
curl -N -H "Authorization: Bearer $token" \
  "http://localhost:8080/api/v1/llm/explain?answer_id=test"
```

**Expected:** SSE stream with data events followed by "event: done"

- [ ] **Step 7: Commit**

```bash
git add -A
git commit -m "feat: LLM explainer with SSE streaming and Redis caching"
```

---

## Task 7: FSRS SRS Service

**Files:**
- Create: `jlpt-api/internal/service/srs_service.go`
- Create: `jlpt-api/internal/handler/srs.go`
- Modify: `jlpt-api/cmd/api/main.go` (wire SRS)

- [ ] **Step 1: Install go-fsrs**

```bash
cd jlpt-api
go get github.com/open-spaced-repetition/go-fsrs/v3
```

- [ ] **Step 2: Write SRS service**

```go
// internal/service/srs_service.go
package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jlpt-pwa/jlpt-api/internal/db/generated"
	"github.com/open-spaced-repetition/go-fsrs/v3"
	"github.com/redis/go-redis/v9"
)

type SRSService struct {
	db     *generated.Queries
	redis  *redis.Client
	params fsrs.Parameters
}

func NewSRSService(db *generated.Queries, redis *redis.Client) *SRSService {
	p := fsrs.DefaultParam()
	p.RequestRetention = 0.92 // Japanese-tuned
	p.MaximumInterval = 180   // 6 months max

	return &SRSService{
		db:     db,
		redis:  redis,
		params: p,
	}
}

type CardState struct {
	fsrs.Card
}

func (s *SRSService) OnAnswer(ctx context.Context, userID, itemKey string, isCorrect bool, timeTakenMs int) error {
	// Load or create card
	card, err := s.loadCard(ctx, userID, itemKey)
	if err != nil {
		card = &CardState{Card: fsrs.NewCard()}
	}

	// Map to FSRS rating
	rating := s.mapToRating(isCorrect, timeTakenMs)
	now := time.Now()

	// Apply review
	schedulingInfo := s.params.Repeat(card.Card, now)
	result := schedulingInfo[rating]
	card.Card = result.Card

	// Save to Redis and DB
	if err := s.saveCard(ctx, userID, itemKey, card); err != nil {
		return err
	}

	// Update due queue
	dueKey := fmt.Sprintf("srs:due:%s", userID)
	s.redis.ZAdd(ctx, dueKey, redis.Z{
		Score:  float64(card.Due.Unix()),
		Member: itemKey,
	})

	return nil
}

func (s *SRSService) mapToRating(isCorrect bool, timeTakenMs int) fsrs.Rating {
	if !isCorrect {
		return fsrs.Again
	}
	switch {
	case timeTakenMs > 10000:
		return fsrs.Hard
	case timeTakenMs < 3000:
		return fsrs.Easy
	default:
		return fsrs.Good
	}
}

func (s *SRSService) loadCard(ctx context.Context, userID, itemKey string) (*CardState, error) {
	key := fmt.Sprintf("srs:item:%s:%s", userID, itemKey)
	data, err := s.redis.Get(ctx, key).Result()
	if err != nil {
		return nil, err
	}

	var card CardState
	if err := json.Unmarshal([]byte(data), &card); err != nil {
		return nil, err
	}
	return &card, nil
}

func (s *SRSService) saveCard(ctx context.Context, userID, itemKey string, card *CardState) error {
	key := fmt.Sprintf("srs:item:%s:%s", userID, itemKey)
	data, _ := json.Marshal(card)
	return s.redis.Set(ctx, key, data, 0).Err()
}

func (s *SRSService) GetDueCards(ctx context.Context, userID string, limit int) ([]string, error) {
	key := fmt.Sprintf("srs:due:%s", userID)
	now := float64(time.Now().Unix())

	items, err := s.redis.ZRangeByScore(ctx, key, &redis.ZRangeBy{
		Min: "0",
		Max: fmt.Sprintf("%f", now),
	}).Result()

	if err != nil {
		return nil, err
	}

	if len(items) > limit {
		items = items[:limit]
	}
	return items, nil
}
```

- [ ] **Step 3: Write SRS handler**

```go
// internal/handler/srs.go
package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/jlpt-pwa/jlpt-api/internal/service"
	appmiddleware "github.com/jlpt-pwa/jlpt-api/internal/middleware"
)

type SRSHandler struct {
	srsService *service.SRSService
}

func NewSRSHandler(srsService *service.SRSService) *SRSHandler {
	return &SRSHandler{srsService: srsService}
}

func (h *SRSHandler) GetDueCards(w http.ResponseWriter, r *http.Request) {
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

	cards, err := h.srsService.GetDueCards(r.Context(), user.UserID, limit)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"due_cards": cards,
		"count":     len(cards),
	})
}
```

- [ ] **Step 4: Wire SRS routes**

Add to `cmd/api/main.go`:

```go
srsService := service.NewSRSService(queries, redisClient)
srsHandler := handler.NewSRSHandler(srsService)

// Modify quiz service to include SRS
quizService := service.NewQuizServiceWithSRS(queries, redisClient, srsService)

// Add inside /api/v1 route
r.Route("/srs", func(r chi.Router) {
    r.Use(appmiddleware.JWTAuth(cfg.JWTPrivateKey))
    r.Get("/due", srsHandler.GetDueCards)
})
```

- [ ] **Step 5: Modify quiz service to call SRS**

Update `quiz_service.go` SubmitAnswer:

```go
// Add to QuizService struct
srsService *service.SRSService

// Modify SubmitAnswer to include:
func (s *QuizService) SubmitAnswer(...) {
    // ... existing code ...
    
    // Update SRS
    if s.srsService != nil {
        s.srsService.OnAnswer(ctx, userID, questionID, isCorrect, timeTakenMs)
    }
    
    // ... rest of method
}
```

- [ ] **Step 6: Test SRS endpoints**

```bash
curl -H "Authorization: Bearer $token" \
  "http://localhost:8080/api/v1/srs/due?limit=20"
```

**Expected:** JSON with due_cards array and count

- [ ] **Step 7: Commit**

```bash
git add -A
git commit -m "feat: FSRS SRS service with Redis persistence"
```

---

## Task 8: SvelteKit Frontend Scaffold

**Files:**
- Create: `jlpt-pwa/package.json`
- Create: `jlpt-pwa/vite.config.ts`
- Create: `jlpt-pwa/src/app.html`
- Create: `jlpt-pwa/src/routes/+layout.svelte`

- [ ] **Step 1: Initialize SvelteKit project**

```bash
cd /home/ricky-setiawan/Other/ok/hanabi
npx sv create jlpt-pwa --template minimal --types ts
```

- [ ] **Step 2: Install dependencies**

```bash
cd jlpt-pwa
npm install -D tailwindcss @tailwindcss/vite
npm install -D vite-plugin-pwa
npm install idb
npm install chart.js
```

- [ ] **Step 3: Configure Vite with PWA**

```typescript
// vite.config.ts
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vite';
import { SvelteKitPWA } from 'vite-plugin-pwa';
import tailwindcss from '@tailwindcss/vite';

export default defineConfig({
	plugins: [
		tailwindcss(),
		sveltekit(),
		SvelteKitPWA({
			registerType: 'autoUpdate',
			manifest: {
				name: 'JLPT PWA',
				short_name: 'JLPT',
				description: 'AI-powered JLPT study app',
				theme_color: '#3b82f6',
				background_color: '#ffffff',
				display: 'standalone',
				start_url: '/',
				icons: [
					{
						src: '/icon-192x192.png',
						sizes: '192x192',
						type: 'image/png'
					},
					{
						src: '/icon-512x512.png',
						sizes: '512x512',
						type: 'image/png'
					}
				]
			}
		})
	]
});
```

- [ ] **Step 4: Create app.html**

```html
<!-- src/app.html -->
<!DOCTYPE html>
<html lang="en">
	<head>
		<meta charset="utf-8" />
		<link rel="icon" href="%sveltekit.assets%/favicon.png" />
		<meta name="viewport" content="width=device-width, initial-scale=1" />
		%sveltekit.head%
	</head>
	<body data-sveltekit-preload-data="hover">
		<div style="display: contents">%sveltekit.body%</div>
	</body>
</html>
```

- [ ] **Step 5: Create layout with Tailwind**

```svelte
<!-- src/routes/+layout.svelte -->
<script lang="ts">
	import '../app.css';
</script>

<div class="min-h-screen bg-gray-50">
	<nav class="bg-blue-600 text-white p-4">
		<div class="container mx-auto flex justify-between items-center">
			<a href="/" class="text-xl font-bold">JLPT PWA</a>
			<div class="space-x-4">
				<a href="/quiz/N5" class="hover:underline">Quiz</a>
				<a href="/review" class="hover:underline">Review</a>
			</div>
		</div>
	</nav>
	
	<main class="container mx-auto p-4">
		<slot />
	</main>
</div>
```

- [ ] **Step 6: Create Tailwind CSS entry**

```css
/* src/app.css */
@import "tailwindcss";

@theme {
	--color-primary: #3b82f6;
	--color-secondary: #64748b;
}
```

- [ ] **Step 7: Verify dev server starts**

```bash
cd jlpt-pwa
npm run dev
```

**Expected:** Dev server starts on http://localhost:5173

- [ ] **Step 8: Commit**

```bash
git add -A
git commit -m "feat: SvelteKit scaffold with Tailwind and PWA plugin"
```

---

## Task 9: Auth Screens

**Files:**
- Create: `jlpt-pwa/src/lib/stores/auth.ts`
- Create: `jlpt-pwa/src/lib/api/client.ts`
- Create: `jlpt-pwa/src/routes/auth/login/+page.svelte`
- Create: `jlpt-pwa/src/routes/auth/register/+page.svelte`

- [ ] **Step 1: Write auth store**

```typescript
// src/lib/stores/auth.ts
import { writable } from 'svelte/store';
import { browser } from '$app/environment';

interface User {
	id: string;
	email: string;
	display_name: string;
	jlpt_level: number;
}

interface AuthState {
	user: User | null;
	accessToken: string | null;
	isAuthenticated: boolean;
}

function createAuthStore() {
	const { subscribe, set, update } = writable<AuthState>({
		user: null,
		accessToken: null,
		isAuthenticated: false
	});

	return {
		subscribe,
		login: (user: User, accessToken: string) => {
			if (browser) {
				localStorage.setItem('access_token', accessToken);
			}
			set({ user, accessToken, isAuthenticated: true });
		},
		logout: () => {
			if (browser) {
				localStorage.removeItem('access_token');
			}
			set({ user: null, accessToken: null, isAuthenticated: false });
		},
		init: () => {
			if (browser) {
				const token = localStorage.getItem('access_token');
				if (token) {
					// TODO: Validate token and fetch user
					set({ user: null, accessToken: token, isAuthenticated: true });
				}
			}
		}
	};
}

export const auth = createAuthStore();
```

- [ ] **Step 2: Write API client**

```typescript
// src/lib/api/client.ts
import { browser } from '$app/environment';

const API_BASE = 'http://localhost:8080/api/v1';

function getToken(): string | null {
	if (!browser) return null;
	return localStorage.getItem('access_token');
}

export async function apiFetch(path: string, options: RequestInit = {}) {
	const token = getToken();
	const headers: Record<string, string> = {
		'Content-Type': 'application/json',
		...options.headers as Record<string, string>
	};
	
	if (token) {
		headers['Authorization'] = `Bearer ${token}`;
	}

	const response = await fetch(`${API_BASE}${path}`, {
		...options,
		headers,
		credentials: 'include'
	});

	if (!response.ok) {
		const error = await response.text();
		throw new Error(error);
	}

	return response.json();
}
```

- [ ] **Step 3: Write login page**

```svelte
<!-- src/routes/auth/login/+page.svelte -->
<script lang="ts">
	import { goto } from '$app/navigation';
	import { auth } from '$lib/stores/auth';
	import { apiFetch } from '$lib/api/client';

	let email = '';
	let password = '';
	let error = '';
	let loading = false;

	async function handleSubmit() {
		loading = true;
		error = '';
		
		try {
			const data = await apiFetch('/auth/login', {
				method: 'POST',
				body: JSON.stringify({ email, password })
			});
			
			auth.login(data.user, data.access_token);
			goto('/');
		} catch (e) {
			error = 'Invalid credentials';
		} finally {
			loading = false;
		}
	}
</script>

<div class="max-w-md mx-auto mt-10">
	<h1 class="text-2xl font-bold mb-6">Login</h1>
	
	{#if error}
		<div class="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded mb-4">
			{error}
		</div>
	{/if}
	
	<form on:submit|preventDefault={handleSubmit} class="space-y-4">
		<div>
			<label class="block text-sm font-medium mb-1">Email</label>
			<input
				type="email"
				bind:value={email}
				required
				class="w-full px-3 py-2 border rounded"
			/>
		</div>
		
		<div>
			<label class="block text-sm font-medium mb-1">Password</label>
			<input
				type="password"
				bind:value={password}
				required
				class="w-full px-3 py-2 border rounded"
			/>
		</div>
		
		<button
			type="submit"
			disabled={loading}
			class="w-full bg-blue-600 text-white py-2 rounded hover:bg-blue-700 disabled:opacity-50"
		>
			{loading ? 'Loading...' : 'Login'}
		</button>
	</form>
	
	<p class="mt-4 text-center">
		Don't have an account? <a href="/auth/register" class="text-blue-600">Register</a>
	</p>
</div>
```

- [ ] **Step 4: Write register page**

```svelte
<!-- src/routes/auth/register/+page.svelte -->
<script lang="ts">
	import { goto } from '$app/navigation';
	import { auth } from '$lib/stores/auth';
	import { apiFetch } from '$lib/api/client';

	let email = '';
	let password = '';
	let displayName = '';
	let jlptLevel = 5;
	let error = '';
	let loading = false;

	async function handleSubmit() {
		loading = true;
		error = '';
		
		try {
			const data = await apiFetch('/auth/register', {
				method: 'POST',
				body: JSON.stringify({
					email,
					password,
					display_name: displayName,
					jlpt_level: jlptLevel
				})
			});
			
			auth.login(data.user, data.access_token);
			goto('/');
		} catch (e) {
			error = 'Registration failed';
		} finally {
			loading = false;
		}
	}
</script>

<div class="max-w-md mx-auto mt-10">
	<h1 class="text-2xl font-bold mb-6">Register</h1>
	
	{#if error}
		<div class="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded mb-4">
			{error}
		</div>
	{/if}
	
	<form on:submit|preventDefault={handleSubmit} class="space-y-4">
		<div>
			<label class="block text-sm font-medium mb-1">Display Name</label>
			<input
				type="text"
				bind:value={displayName}
				required
				class="w-full px-3 py-2 border rounded"
			/>
		</div>
		
		<div>
			<label class="block text-sm font-medium mb-1">Email</label>
			<input
				type="email"
				bind:value={email}
				required
				class="w-full px-3 py-2 border rounded"
			/>
		</div>
		
		<div>
			<label class="block text-sm font-medium mb-1">Password</label>
			<input
				type="password"
				bind:value={password}
				required
				class="w-full px-3 py-2 border rounded"
			/>
		</div>
		
		<div>
			<label class="block text-sm font-medium mb-1">Target JLPT Level</label>
			<select bind:value={jlptLevel} class="w-full px-3 py-2 border rounded">
				<option value={5}>N5 (Beginner)</option>
				<option value={4}>N4 (Basic)</option>
				<option value={3}>N3 (Intermediate)</option>
				<option value={2}>N2 (Advanced)</option>
				<option value={1}>N1 (Expert)</option>
			</select>
		</div>
		
		<button
			type="submit"
			disabled={loading}
			class="w-full bg-blue-600 text-white py-2 rounded hover:bg-blue-700 disabled:opacity-50"
		>
			{loading ? 'Loading...' : 'Register'}
		</button>
	</form>
	
	<p class="mt-4 text-center">
		Already have an account? <a href="/auth/login" class="text-blue-600">Login</a>
	</p>
</div>
```

- [ ] **Step 5: Test auth flow**

```bash
cd jlpt-pwa
npm run dev
```

Navigate to http://localhost:5173/auth/register and test registration.

- [ ] **Step 6: Commit**

```bash
git add -A
git commit -m "feat: auth screens with login/register and JWT storage"
```

---

## Task 10: Quiz Screen with AI Explainer

**Files:**
- Create: `jlpt-pwa/src/lib/stores/quiz.ts`
- Create: `jlpt-pwa/src/lib/api/sse.ts`
- Create: `jlpt-pwa/src/routes/quiz/[level]/+page.svelte`
- Create: `jlpt-pwa/src/lib/components/quiz/ExplainerStream.svelte`

- [ ] **Step 1: Write quiz store**

```typescript
// src/lib/stores/quiz.ts
import { writable } from 'svelte/store';

interface Question {
	id: string;
	stem: string;
	options: { text: string; index: number }[];
	type: string;
	jlpt_level: number;
}

interface QuizSession {
	currentQuestion: Question | null;
	answerResult: {
		is_correct: boolean;
		correct_answer: string;
		answer_id: string;
	} | null;
	isLoading: boolean;
}

function createQuizStore() {
	const { subscribe, set, update } = writable<QuizSession>({
		currentQuestion: null,
		answerResult: null,
		isLoading: false
	});

	return {
		subscribe,
		setQuestion: (question: Question) => {
			update(s => ({ ...s, currentQuestion: question, answerResult: null }));
		},
		setResult: (result: QuizSession['answerResult']) => {
			update(s => ({ ...s, answerResult: result }));
		},
		setLoading: (loading: boolean) => {
			update(s => ({ ...s, isLoading: loading }));
		},
		reset: () => {
			set({ currentQuestion: null, answerResult: null, isLoading: false });
		}
	};
}

export const quizSession = createQuizStore();
```

- [ ] **Step 2: Write SSE client**

```typescript
// src/lib/api/sse.ts
export function connectSSE(
	url: string,
	onMessage: (chunk: string) => void,
	onDone: () => void,
	onError?: (error: string) => void
): () => void {
	const eventSource = new EventSource(url, { withCredentials: true });

	eventSource.onmessage = (event) => {
		onMessage(event.data);
	};

	eventSource.addEventListener('done', () => {
		onDone();
		eventSource.close();
	});

	eventSource.addEventListener('error', (event: Event) => {
		const msgEvent = event as MessageEvent;
		if (onError) {
			onError(msgEvent.data || 'Unknown error');
		}
		eventSource.close();
	});

	eventSource.onerror = () => {
		if (onError) {
			onError('Connection error');
		}
		eventSource.close();
	};

	return () => {
		eventSource.close();
	};
}
```

- [ ] **Step 3: Write ExplainerStream component**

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

	$: if (visible && answerId && !sseCleanup) {
		startStream();
	}

	function startStream() {
		text = '';
		done = false;
		sseCleanup = connectSSE(
			`http://localhost:8080/api/v1/llm/explain?answer_id=${answerId}`,
			(chunk: string) => { text += chunk; },
			() => { done = true; },
			(err) => { text += `\n[Error: ${err}]`; done = true; }
		);
	}

	onDestroy(() => {
		sseCleanup?.();
	});
</script>

{#if visible}
	<div class="mt-4 p-4 bg-blue-50 rounded-lg border border-blue-200" class:opacity-75={!done}>
		<div class="text-sm font-semibold text-blue-800 mb-2">AI Explanation</div>
		<p class="text-gray-700 whitespace-pre-wrap">{text}{#if !done}<span class="animate-pulse">|</span>{/if}</p>
	</div>
{/if}
```

- [ ] **Step 4: Write quiz page**

```svelte
<!-- src/routes/quiz/[level]/+page.svelte -->
<script lang="ts">
	import { page } from '$app/stores';
	import { onMount } from 'svelte';
	import { apiFetch } from '$lib/api/client';
	import { quizSession } from '$lib/stores/quiz';
	import { auth } from '$lib/stores/auth';
	import ExplainerStream from '$lib/components/quiz/ExplainerStream.svelte';
	import { goto } from '$app/navigation';

	const level = parseInt($page.params.level.replace('N', ''));

	onMount(() => {
		if (!$auth.isAuthenticated) {
			goto('/auth/login');
			return;
		}
		loadQuestion();
	});

	async function loadQuestion() {
		quizSession.setLoading(true);
		try {
			const question = await apiFetch(`/quiz/next?level=${level}&mode=sequential`);
			quizSession.setQuestion(question);
		} catch (e) {
			console.error('Failed to load question:', e);
		} finally {
			quizSession.setLoading(false);
		}
	}

	async function submitAnswer(chosenIdx: number) {
		if (!$quizSession.currentQuestion) return;
		
		quizSession.setLoading(true);
		const startTime = Date.now();
		
		try {
			const result = await apiFetch('/quiz/answer', {
				method: 'POST',
				body: JSON.stringify({
					question_id: $quizSession.currentQuestion.id,
					chosen_idx: chosenIdx,
					time_taken_ms: Date.now() - startTime
				})
			});
			quizSession.setResult(result);
		} catch (e) {
			console.error('Failed to submit answer:', e);
		} finally {
			quizSession.setLoading(false);
		}
	}

	function nextQuestion() {
		quizSession.setResult(null);
		loadQuestion();
	}
</script>

<div class="max-w-2xl mx-auto">
	<h1 class="text-2xl font-bold mb-6">N{level} Quiz</h1>

	{#if $quizSession.isLoading && !$quizSession.currentQuestion}
		<div class="text-center py-10">
			<div class="animate-spin h-8 w-8 border-4 border-blue-600 border-t-transparent rounded-full mx-auto"></div>
			<p class="mt-4 text-gray-600">Loading question...</p>
		</div>
	{:else if $quizSession.currentQuestion}
		<div class="bg-white rounded-lg shadow-md p-6">
			<div class="mb-4">
				<span class="text-sm text-gray-500">{$quizSession.currentQuestion.type}</span>
			</div>
			
			<h2 class="text-xl font-semibold mb-6">{$quizSession.currentQuestion.stem}</h2>
			
			{#if !$quizSession.answerResult}
				<div class="space-y-3">
					{#each $quizSession.currentQuestion.options as option}
						<button
							on:click={() => submitAnswer(option.index)}
							disabled={$quizSession.isLoading}
							class="w-full p-4 text-left border rounded-lg hover:bg-gray-50 disabled:opacity-50 transition"
						>
							{option.text}
						</button>
					{/each}
				</div>
			{:else}
				<div class="space-y-3">
					{#each $quizSession.currentQuestion.options as option}
						<div
							class="w-full p-4 border rounded-lg {option.index === $quizSession.answerResult.correct_idx 
								? 'bg-green-100 border-green-500' 
								: ''}"
						>
							{option.text}
							{#if option.index === $quizSession.answerResult.correct_idx}
								<span class="ml-2 text-green-700 font-semibold">Correct</span>
							{/if}
						</div>
					{/each}
				</div>
				
				{#if !$quizSession.answerResult.is_correct}
					<ExplainerStream 
						answerId={$quizSession.answerResult.answer_id} 
						visible={true} 
					/>
				{/if}
				
				<button
					on:click={nextQuestion}
					class="mt-6 w-full bg-blue-600 text-white py-3 rounded-lg hover:bg-blue-700"
				>
					Next Question
				</button>
			{/if}
		</div>
	{/if}
</div>
```

- [ ] **Step 5: Test quiz flow**

Navigate to http://localhost:5173/quiz/N5 and verify:
- Questions load
- Answers can be submitted
- Wrong answers trigger SSE explainer

- [ ] **Step 6: Commit**

```bash
git add -A
git commit -m "feat: quiz screen with AI explainer SSE streaming"
```

---

## Task 11: Dashboard and Service Worker

**Files:**
- Create: `jlpt-pwa/src/routes/+page.svelte`
- Create: `jlpt-pwa/src/service-worker.ts`
- Create: `jlpt-pwa/static/manifest.json`
- Modify: `jlpt-pwa/src/routes/+layout.svelte` (add auth guard)

- [ ] **Step 1: Write dashboard page**

```svelte
<!-- src/routes/+page.svelte -->
<script lang="ts">
	import { onMount } from 'svelte';
	import { auth } from '$lib/stores/auth';
	import { apiFetch } from '$lib/api/client';
	import { goto } from '$app/navigation';

	let stats = {
		streak: 0,
		accuracy: 0,
		due_count: 0,
		questions_answered: 0
	};
	let loading = true;

	onMount(async () => {
		if (!$auth.isAuthenticated) {
			goto('/auth/login');
			return;
		}

		try {
			const [progress, srs] = await Promise.all([
				apiFetch('/progress/streak'),
				apiFetch('/srs/due?limit=1')
			]);
			stats.due_count = srs.count;
			// TODO: Add streak and accuracy endpoints
		} catch (e) {
			console.error('Failed to load stats:', e);
		} finally {
			loading = false;
		}
	});

	function startQuiz(level: number) {
		goto(`/quiz/N${level}`);
	}
</script>

<div class="max-w-4xl mx-auto">
	<h1 class="text-3xl font-bold mb-6">Welcome, {$auth.user?.display_name || 'Student'}!</h1>
	
	{#if loading}
		<div class="text-center py-10">Loading...</div>
	{:else}
		<!-- Stats Cards -->
		<div class="grid grid-cols-1 md:grid-cols-3 gap-4 mb-8">
			<div class="bg-white rounded-lg shadow p-6">
				<div class="text-sm text-gray-500">Current Streak</div>
				<div class="text-3xl font-bold text-orange-500">{stats.streak} days</div>
			</div>
			
			<div class="bg-white rounded-lg shadow p-6">
				<div class="text-sm text-gray-500">Accuracy</div>
				<div class="text-3xl font-bold text-green-500">{stats.accuracy}%</div>
			</div>
			
			<div class="bg-white rounded-lg shadow p-6">
				<div class="text-sm text-gray-500">Due for Review</div>
				<div class="text-3xl font-bold text-blue-500">{stats.due_count}</div>
			</div>
		</div>

		<!-- Quick Actions -->
		<div class="grid grid-cols-1 md:grid-cols-2 gap-4 mb-8">
			{#if stats.due_count > 0}
				<a 
					href="/review" 
					class="bg-blue-600 text-white p-6 rounded-lg hover:bg-blue-700 transition"
				>
					<h3 class="text-xl font-semibold">Review Due Cards</h3>
					<p class="text-blue-100">{stats.due_count} cards waiting</p>
				</a>
			{/if}
			
			<button 
				on:click={() => startQuiz($auth.user?.jlpt_level || 5)}
				class="bg-green-600 text-white p-6 rounded-lg hover:bg-green-700 transition text-left"
			>
				<h3 class="text-xl font-semibold">Start Quiz</h3>
				<p class="text-green-100">Practice N{$auth.user?.jlpt_level || 5} questions</p>
			</button>
		</div>

		<!-- Level Selection -->
		<h2 class="text-xl font-semibold mb-4">Practice by Level</h2>
		<div class="grid grid-cols-2 md:grid-cols-5 gap-3">
			{#each [5, 4, 3, 2, 1] as level}
				<button
					on:click={() => startQuiz(level)}
					class="p-4 border rounded-lg hover:bg-gray-50 transition {level === $auth.user?.jlpt_level ? 'border-blue-500 bg-blue-50' : ''}"
				>
					<div class="font-semibold">N{level}</div>
					<div class="text-sm text-gray-500">
						{#if level === 5}Beginner
						{:else if level === 4}Basic
						{:else if level === 3}Intermediate
						{:else if level === 2}Advanced
						{:else}Expert{/if}
					</div>
				</button>
			{/each}
		</div>
	{/if}
</div>
```

- [ ] **Step 2: Write service worker**

```typescript
// src/service-worker.ts
import { build, files, version } from '$service-worker';
import { precacheAndRoute, cleanupOutdatedCaches } from 'workbox-precaching';
import { registerRoute, NavigationRoute } from 'workbox-routing';
import { CacheFirst, StaleWhileRevalidate, NetworkOnly } from 'workbox-strategies';
import { ExpirationPlugin } from 'workbox-expiration';
import { BackgroundSyncPlugin } from 'workbox-background-sync';

// Precache all static assets
cleanupOutdatedCaches();
precacheAndRoute([
	...build.map(f => ({ url: f, revision: version })),
	...files.map(f => ({ url: f, revision: version }))
]);

// Cache static assets
registerRoute(
	({ request }) => request.destination === 'style' || request.destination === 'script',
	new CacheFirst({
		cacheName: 'static-v1',
		plugins: [
			new ExpirationPlugin({ maxAgeSeconds: 30 * 24 * 60 * 60 }) // 30 days
		]
	})
);

// Cache images
registerRoute(
	({ request }) => request.destination === 'image',
	new CacheFirst({
		cacheName: 'images-v1',
		plugins: [
			new ExpirationPlugin({ maxEntries: 100, maxAgeSeconds: 30 * 24 * 60 * 60 })
		]
	})
);

// Cache API: words and grammar data
registerRoute(
	({ url }) => url.pathname.startsWith('/api/v1/words') || url.pathname.startsWith('/api/v1/grammar'),
	new StaleWhileRevalidate({
		cacheName: 'api-data-v1'
	})
);

// Quiz answers: background sync
registerRoute(
	({ url }) => url.pathname === '/api/v1/quiz/answer',
	new NetworkOnly({
		plugins: [
			new BackgroundSyncPlugin('answer-queue', {
				maxRetentionTime: 24 * 60 // 24 hours
			})
		]
	}),
	'POST'
);

// LLM calls: network only
registerRoute(
	({ url }) => url.pathname.startsWith('/api/v1/llm'),
	new NetworkOnly()
);

// Default: network first for other API
registerRoute(
	({ url }) => url.pathname.startsWith('/api/'),
	new StaleWhileRevalidate({
		cacheName: 'api-v1'
	})
);
```

- [ ] **Step 3: Create manifest**

```json
{
	"name": "JLPT PWA",
	"short_name": "JLPT",
	"description": "AI-powered JLPT study application with adaptive quizzes and spaced repetition",
	"start_url": "/",
	"display": "standalone",
	"background_color": "#ffffff",
	"theme_color": "#3b82f6",
	"orientation": "portrait",
	"scope": "/",
	"icons": [
		{
			"src": "/icon-192x192.png",
			"sizes": "192x192",
			"type": "image/png",
			"purpose": "any maskable"
		},
		{
			"src": "/icon-512x512.png",
			"sizes": "512x512",
			"type": "image/png",
			"purpose": "any maskable"
		}
	]
}
```

- [ ] **Step 4: Add auth guard to layout**

```svelte
<!-- Update src/routes/+layout.svelte -->
<script lang="ts">
	import '../app.css';
	import { onMount } from 'svelte';
	import { auth } from '$lib/stores/auth';
	import { page } from '$app/stores';
	import { goto } from '$app/navigation';

	onMount(() => {
		auth.init();
	});

	// Protect routes
	$: if ($auth.isAuthenticated === false && !$page.url.pathname.startsWith('/auth')) {
		goto('/auth/login');
	}
</script>

<!-- Rest of layout... -->
```

- [ ] **Step 5: Build and test PWA**

```bash
cd jlpt-pwa
npm run build
npm run preview
```

**Expected:** Build succeeds, PWA manifest detected, service worker registered

- [ ] **Step 6: Commit**

```bash
git add -A
git commit -m "feat: dashboard and service worker with offline support"
```

---

## Phase 1 Completion Checklist

- [ ] Go project scaffold with Chi router
- [ ] Database schema with migrations
- [ ] JWT authentication (register/login)
- [ ] N5 seed data (vocab, kanji, grammar)
- [ ] Sequential quiz engine
- [ ] Answer submission with weakness tracking
- [ ] LLM explainer with SSE streaming
- [ ] Redis caching for LLM responses
- [ ] FSRS SRS service with card creation
- [ ] SvelteKit scaffold with Tailwind
- [ ] Auth screens (login/register)
- [ ] Quiz screen with options and result panel
- [ ] ExplainerStream component
- [ ] Dashboard with streak/due count
- [ ] Service worker with offline support

**Success Criteria Met:**
- [ ] User can register, login, logout
- [ ] User can take N5 sequential quiz
- [ ] Wrong answers trigger AI explanation via SSE
- [ ] SRS cards created from quiz answers
- [ ] Dashboard displays stats
- [ ] PWA installable with offline support

---

## Next Phase

After completing Phase 1, move to **Phase 2 Implementation Plan**:
- Adaptive quiz engine with weakness-weighted selection
- SRS review screen with 4-button rating
- Word deep-dive LLM endpoint
- Study plan generator
- N4+N3 content expansion
- Progress dashboard with heatmap
