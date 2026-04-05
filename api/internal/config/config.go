package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type AIProviderConfig struct {
	Provider string
	APIKey   string
	Model    string
	BaseURL  string
}

type Config struct {
	Port          string
	DatabaseURL   string
	RedisURL      string
	JWTSecret     string
	JWTExpiry     time.Duration
	RefreshExpiry time.Duration
	AIProvider    string
	AIAPIKey      string
	AIModel       string
	AIBaseURL     string
	AIFallbacks   []AIProviderConfig
	CORSOrigins   []string
	AdminEmail    string
	AdminPassword string
	Environment   string
}

func Load() (*Config, error) {
	aiKey := getEnv("AI_API_KEY", getEnv("ANTHROPIC_API_KEY", ""))

	corsRaw := getEnv("CORS_ORIGINS", "http://localhost:3000")
	var origins []string
	for _, o := range strings.Split(corsRaw, ",") {
		if trimmed := strings.TrimSpace(o); trimmed != "" {
			origins = append(origins, trimmed)
		}
	}

	cfg := &Config{
		Port:          getEnv("PORT", "8080"),
		DatabaseURL:   mustEnv("DATABASE_URL"),
		RedisURL:      getEnv("REDIS_URL", "redis://localhost:6379"),
		JWTSecret:     mustEnv("JWT_SECRET"),
		AIProvider:    getEnv("AI_PROVIDER", "anthropic"),
		AIAPIKey:      aiKey,
		AIModel:       getEnv("AI_MODEL", ""),
		AIBaseURL:     getEnv("AI_BASE_URL", ""),
		CORSOrigins:   origins,
		AdminEmail:    getEnv("ADMIN_EMAIL", "admin@invisionu.kz"),
		AdminPassword: getEnv("ADMIN_PASSWORD", "admin123"),
		Environment:   getEnv("ENVIRONMENT", "development"),
	}

	expiryHours, _ := strconv.Atoi(getEnv("JWT_EXPIRY_HOURS", "24"))
	cfg.JWTExpiry = time.Duration(expiryHours) * time.Hour

	refreshDays, _ := strconv.Atoi(getEnv("JWT_REFRESH_DAYS", "30"))
	cfg.RefreshExpiry = time.Duration(refreshDays) * 24 * time.Hour

	// Parse fallback providers
	fallbackRaw := getEnv("AI_FALLBACK_PROVIDERS", "")
	if fallbackRaw != "" {
		for _, p := range strings.Split(fallbackRaw, ",") {
			p = strings.TrimSpace(p)
			if p == "" {
				continue
			}
			prefix := strings.ToUpper(p)
			key := getEnv("AI_"+prefix+"_KEY", "")
			if key == "" {
				continue
			}
			cfg.AIFallbacks = append(cfg.AIFallbacks, AIProviderConfig{
				Provider: p,
				APIKey:   key,
				Model:    getEnv("AI_"+prefix+"_MODEL", ""),
				BaseURL:  getEnv("AI_"+prefix+"_BASE_URL", ""),
			})
		}
	}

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
