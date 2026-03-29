package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port          string
	DatabaseURL   string
	RedisURL      string
	JWTSecret     string
	JWTExpiry     time.Duration
	RefreshExpiry time.Duration
	// AI provider — change AI_PROVIDER + AI_API_KEY to switch backends.
	// Supported: "anthropic" (default), "openai".
	// AI_MODEL is optional; each provider has a sensible default.
	AIProvider  string
	AIAPIKey    string
	AIModel     string
	Environment string
}

func Load() (*Config, error) {
	// Backwards-compatible: fall back to ANTHROPIC_API_KEY if AI_API_KEY is unset.
	aiKey := getEnv("AI_API_KEY", getEnv("ANTHROPIC_API_KEY", ""))

	cfg := &Config{
		Port:        getEnv("PORT", "8080"),
		DatabaseURL: mustEnv("DATABASE_URL"),
		RedisURL:    getEnv("REDIS_URL", "redis://localhost:6379"),
		JWTSecret:   mustEnv("JWT_SECRET"),
		AIProvider:  getEnv("AI_PROVIDER", "anthropic"),
		AIAPIKey:    aiKey,
		AIModel:     getEnv("AI_MODEL", ""),
		Environment: getEnv("ENVIRONMENT", "development"),
	}

	expiryHours, _ := strconv.Atoi(getEnv("JWT_EXPIRY_HOURS", "24"))
	cfg.JWTExpiry = time.Duration(expiryHours) * time.Hour

	refreshDays, _ := strconv.Atoi(getEnv("JWT_REFRESH_DAYS", "30"))
	cfg.RefreshExpiry = time.Duration(refreshDays) * 24 * time.Hour

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		panic(fmt.Sprintf("required env var %s is not set", key))
	}
	return v
}
