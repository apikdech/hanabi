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
