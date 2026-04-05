package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"jlpt-api/internal/db/generated"
	"jlpt-api/internal/handler"
	appmiddleware "jlpt-api/internal/middleware"
	"jlpt-api/internal/service"
	"jlpt-api/redis"
)

// Config holds the application configuration
type Config struct {
	Port          string
	JWTPrivateKey string
	CORSOrigin    string
}

// Load loads the configuration from environment variables
func LoadConfig() *Config {
	return &Config{
		Port:          getEnv("PORT", "8080"),
		JWTPrivateKey: getEnv("JWT_PRIVATE_KEY", "your-secret-key"),
		CORSOrigin:    getEnv("CORS_ORIGIN", "*"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func main() {
	cfg := LoadConfig()

	// Initialize Redis client (stub for now)
	redisClient := &redis.Client{}

	// Initialize database queries (stub for now)
	queries := &generated.Queries{}

	// Initialize services
	srsService := service.NewSRSService(queries, redisClient)
	quizService := service.NewQuizService(queries, redisClient)
	llmService := service.NewLLMService(redisClient, nil) // Provider is nil for now

	// Initialize handlers
	srsHandler := handler.NewSRSHandler(srsService)
	quizHandler := handler.NewQuizHandler(quizService)
	wordsHandler := handler.NewWordsHandler(llmService)
	planHandler := handler.NewPlanHandler(llmService)
	progressHandler := handler.NewProgressHandler(redisClient)

	// Setup router
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.Timeout(60 * time.Second))
	r.Use(appmiddleware.CORS(cfg.CORSOrigin))

	// API routes
	r.Route("/api/v1", func(r chi.Router) {
		// SRS routes
		r.Route("/srs", func(r chi.Router) {
			r.Use(appmiddleware.JWTAuth(cfg.JWTPrivateKey))
			r.Get("/due", srsHandler.GetDueItems)
			r.Post("/review", srsHandler.SubmitReview)
			r.Get("/preview/{item_key}", srsHandler.PreviewSchedule)
		})

		// Quiz routes
		r.Route("/quiz", func(r chi.Router) {
			r.Use(appmiddleware.JWTAuth(cfg.JWTPrivateKey))
			r.Get("/next", quizHandler.GetNextQuestion)
		})

		// Word routes
		r.Route("/words", func(r chi.Router) {
			r.Use(appmiddleware.JWTAuth(cfg.JWTPrivateKey))
			r.Get("/{word}", wordsHandler.GetWordDeepDive)
		})

		// LLM routes
		r.Route("/llm", func(r chi.Router) {
			r.Use(appmiddleware.JWTAuth(cfg.JWTPrivateKey))
			r.Post("/plan", planHandler.GeneratePlan)
		})

		// Progress routes
		handler.RegisterProgressRoutes(r, progressHandler, cfg.JWTPrivateKey)
	})

	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	// Create server
	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}

	// Start server
	go func() {
		log.Printf("server starting on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down server...")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("shutdown error: %v", err)
	}

	log.Println("server stopped")
}
