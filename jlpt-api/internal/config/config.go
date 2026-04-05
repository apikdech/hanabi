package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port            string
	DatabaseURL     string
	RedisURL        string
	JWTPrivateKey   string
	JWTPublicKey    string
	LogLevel        string
	CORSOrigin      string
	AnthropicAPIKey string
	VoicevoxBaseURL string
	// LLM Configuration
	LLMProvider string
	LLMModel    string
	LLMAPIKey   string
	LLMBaseURL  string
}

func Load() (*Config, error) {
	_ = godotenv.Load() // Error intentionally ignored - env files are optional

	dbURL, err := requireEnv("DATABASE_URL")
	if err != nil {
		return nil, err
	}

	jwtPrivateKey, err := requireEnv("JWT_PRIVATE_KEY")
	if err != nil {
		return nil, err
	}

	jwtPublicKey, err := requireEnv("JWT_PUBLIC_KEY")
	if err != nil {
		return nil, err
	}

	return &Config{
		Port:            getEnv("PORT", "8080"),
		DatabaseURL:     dbURL,
		RedisURL:        getEnv("REDIS_URL", "redis://localhost:6379"),
		JWTPrivateKey:   jwtPrivateKey,
		JWTPublicKey:    jwtPublicKey,
		LogLevel:        getEnv("LOG_LEVEL", "info"),
		CORSOrigin:      getEnv("CORS_ORIGIN", "http://localhost:5173"),
		AnthropicAPIKey: getEnv("ANTHROPIC_API_KEY", ""),
		VoicevoxBaseURL: getEnv("VOICEVOX_BASE_URL", "http://localhost:50021"),
		// LLM Configuration
		LLMProvider: getEnv("LLM_PROVIDER", "anthropic"),
		LLMModel:    getEnv("LLM_MODEL", ""),
		LLMAPIKey:   getEnv("LLM_API_KEY", ""),
		LLMBaseURL:  getEnv("LLM_BASE_URL", ""),
	}, nil
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}

func requireEnv(key string) (string, error) {
	v := os.Getenv(key)
	if v == "" {
		return "", fmt.Errorf("required env var %s not set", key)
	}
	return v, nil
}
