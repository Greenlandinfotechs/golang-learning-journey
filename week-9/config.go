package main

import (
	"fmt"
	"os"
)

// ─────────────────────────────────────────────────────────────────────────────
// CONFIG
// All runtime configuration comes from environment variables.
// Never hard-code secrets in source code — they end up in git history.
// ─────────────────────────────────────────────────────────────────────────────

// Config holds every value the application needs at runtime.
type Config struct {
	// Server
	Port string // HTTP listen port, default 8080

	// MySQL
	MySQLDSN string // e.g. "user:pass@tcp(localhost:3306)/newsdb?parseTime=true"

	// NewsAPI
	NewsAPIKey     string // from https://newsapi.org — required
	NewsAPIBaseURL string // default https://newsapi.org/v2

	// Auth
	JWTSecret string // secret key for signing HMAC-SHA256 JWT tokens
}

// LoadConfig reads configuration from environment variables.
// It returns an error listing any required variables that are missing.
func LoadConfig() (Config, error) {
	cfg := Config{
		Port:           getEnv("PORT", "8080"),
		MySQLDSN:       getEnv("MYSQL_DSN", "root:password@tcp(localhost:3306)/newsdb?parseTime=true"),
		NewsAPIKey:     os.Getenv("NEWS_API_KEY"),
		NewsAPIBaseURL: getEnv("NEWS_API_BASE_URL", "https://newsapi.org/v2"),
		JWTSecret:      getEnv("JWT_SECRET", "change-me-in-production"),
	}

	// Warn about insecure defaults in production
	var missing []string
	if cfg.NewsAPIKey == "" {
		missing = append(missing, "NEWS_API_KEY")
	}
	if len(missing) > 0 {
		return cfg, fmt.Errorf("missing required environment variables: %v", missing)
	}
	return cfg, nil
}

// getEnv returns the value of key, or fallback if key is not set.
func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
