package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jlpt-pwa/jlpt-api/internal/config"
	db "github.com/jlpt-pwa/jlpt-api/internal/db/generated"
	"github.com/jlpt-pwa/jlpt-api/internal/handler"
	appmiddleware "github.com/jlpt-pwa/jlpt-api/internal/middleware"
	"github.com/jlpt-pwa/jlpt-api/internal/service"
	"github.com/redis/go-redis/v9"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	dbpool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect to db: %v", err)
	}
	defer dbpool.Close()

	authService := service.NewAuthService(dbpool, cfg.JWTPrivateKey, cfg.JWTPublicKey)
	authHandler := handler.NewAuthHandler(authService)

	redisClient := redis.NewClient(&redis.Options{
		Addr: cfg.RedisURL,
	})

	queries := db.New(dbpool)

	// SRS Service (must be created before QuizService since QuizService depends on it)
	srsService := service.NewSRSService(queries, redisClient)
	srsHandler := handler.NewSRSHandler(srsService)

	quizService := service.NewQuizService(queries, redisClient, srsService)
	quizHandler := handler.NewQuizHandler(quizService)

	// Use legacy ANTHROPIC_API_KEY as fallback for LLM_API_KEY
	llmAPIKey := cfg.LLMAPIKey
	if llmAPIKey == "" {
		llmAPIKey = cfg.AnthropicAPIKey
	}

	llmService, err := service.NewLLMService(service.LLMConfig{
		Provider: cfg.LLMProvider,
		Model:    cfg.LLMModel,
		APIKey:   llmAPIKey,
		BaseURL:  cfg.LLMBaseURL,
	}, redisClient)
	if err != nil {
		log.Fatalf("failed to create LLM service: %v", err)
	}
	llmHandler := handler.NewLLMHandler(llmService)
	wordsHandler := handler.NewWordsHandler(llmService)
	planHandler := handler.NewPlanHandler(llmService)
	progressHandler := handler.NewProgressHandler(redisClient)
	dojoHandler := handler.NewDojoHandler(llmService)

	// TTS Service (for listening exercises)
	ttsService, err := service.NewTTSService("voicevox", cfg.VoicevoxBaseURL)
	if err != nil {
		log.Printf("warning: failed to create TTS service: %v", err)
		ttsService = nil
	}

	// Audio Pipeline and storage
	audioStorageDir := "/tmp/jlpt-audio"
	if err := os.MkdirAll(audioStorageDir, 0755); err != nil {
		log.Printf("warning: failed to create audio storage directory: %v", err)
	}
	var audioPipeline *service.AudioPipeline
	if ttsService != nil {
		audioPipeline = service.NewAudioPipeline(ttsService, audioStorageDir)
	}
	listeningHandler := handler.NewListeningHandler(llmService, ttsService, audioPipeline, queries)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.Timeout(60 * time.Second))
	r.Use(appmiddleware.CORS(cfg.CORSOrigin))

	r.Route("/api/v1", func(r chi.Router) {
		// Auth routes (from Phase 1)
		r.Route("/auth", func(r chi.Router) {
			r.Post("/register", authHandler.Register)
			r.Post("/login", authHandler.Login)
		})

		// Quiz routes (merged - Phase 1 basic + Phase 2 adaptive)
		r.Route("/quiz", func(r chi.Router) {
			r.Use(appmiddleware.JWTAuth(cfg.JWTPrivateKey))
			r.Get("/next", quizHandler.GetNextQuestion)
			r.Post("/answer", quizHandler.SubmitAnswer)
		})

		// SRS routes (merged - Phase 1 basic + Phase 2 full SRS)
		r.Route("/srs", func(r chi.Router) {
			r.Use(appmiddleware.JWTAuth(cfg.JWTPrivateKey))
			r.Get("/due", srsHandler.GetDueCards)
			r.Post("/review", srsHandler.SubmitReview)
			r.Get("/preview/{item_key}", srsHandler.PreviewSchedule)
		})

		// LLM routes (merged)
		r.Route("/llm", func(r chi.Router) {
			r.Use(appmiddleware.JWTAuth(cfg.JWTPrivateKey))
			r.Get("/explain", llmHandler.ExplainAnswer)
			r.Post("/plan", planHandler.GeneratePlan)
		})

		// Word routes (Phase 2)
		r.Route("/words", func(r chi.Router) {
			r.Use(appmiddleware.JWTAuth(cfg.JWTPrivateKey))
			r.Get("/{word}", wordsHandler.GetWordDeepDive)
		})

		// Progress routes (Phase 2)
		handler.RegisterProgressRoutes(r, progressHandler, cfg.JWTPrivateKey)

		// Dojo routes (Phase 3)
		r.Route("/dojo", func(r chi.Router) {
			r.Use(appmiddleware.JWTAuth(cfg.JWTPrivateKey))
			r.Get("/prompts", dojoHandler.GetGrammarPrompts)
			r.Post("/evaluate", dojoHandler.EvaluateSentence)
		})

		// Listening routes (Phase 3)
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
	})

	// Audio serving routes (protected with JWT)
	registerAudioRoutes(r, audioStorageDir, cfg.JWTPrivateKey)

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

// registerAudioRoutes registers the audio serving routes
func registerAudioRoutes(r chi.Router, audioStorageDir string, jwtPrivateKey string) {
	r.Route("/audio", func(r chi.Router) {
		r.Use(appmiddleware.JWTAuth(jwtPrivateKey))
		r.Get("/{filename}", func(w http.ResponseWriter, r *http.Request) {
			filename := chi.URLParam(r, "filename")
			filepath := filepath.Join(audioStorageDir, filename)
			http.ServeFile(w, r, filepath)
		})
	})
}
