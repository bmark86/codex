package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds runtime configuration.
type Config struct {
	Port            string
	FrontendOrigin  string
	UserAgent       string
	CacheTTL        time.Duration
	RequestTimeout  time.Duration
	RateLimitWindow time.Duration
	SourceURL       string
}

// Load reads configuration from environment variables with sensible defaults.
func Load() Config {
	cfg := Config{
		Port:            getEnv("BACKEND_PORT", "8080"),
		FrontendOrigin:  getEnv("FRONTEND_ORIGIN", "http://localhost:5173"),
		UserAgent:       getEnv("USER_AGENT", "LottoViewer/1.0"),
		CacheTTL:        getDuration("CACHE_TTL", 6*time.Hour),
		RequestTimeout:  getDuration("HTTP_TIMEOUT", 15*time.Second),
		RateLimitWindow: getDuration("RATE_LIMIT_WINDOW", time.Second),
		SourceURL:       getEnv("LOTTO_SOURCE_URL", "https://www.lottozahlenonline.de/statistik/beide-spieltage/lottozahlen-archiv.php"),
	}
	return cfg
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func getDuration(key string, fallback time.Duration) time.Duration {
	if val := os.Getenv(key); val != "" {
		if parsed, err := time.ParseDuration(val); err == nil {
			return parsed
		}
		if seconds, err := strconv.Atoi(val); err == nil {
			return time.Duration(seconds) * time.Second
		}
	}
	return fallback
}
