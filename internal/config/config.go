package config

import (
	"fmt"
	"os"
	"time"
)

type Config struct {
	Port   string
	DBURL  string
	AccessSecret  string
	RefreshSecret string
	AccessTTL     time.Duration
	RefreshTTL    time.Duration
}

func Load() *Config {
	accessTTL := mustParseDuration(getEnv("JWT_ACCESS_TTL", "15m"))
	refreshTTL := mustParseDuration(getEnv("JWT_REFRESH_TTL", "168h"))

	return &Config{
		Port: getEnv("APP_PORT", "8080"),
		DBURL: fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
			getEnv("DB_USER", "postgres"),
			getEnv("DB_PASSWORD", "password"),
			getEnv("DB_HOST", "localhost"),
			getEnv("DB_PORT", "5432"),
			getEnv("DB_NAME", "enterprise_db"),
		),
		AccessSecret:  getEnv("JWT_ACCESS_SECRET", "dev-access-secret-change-in-production"),
		RefreshSecret: getEnv("JWT_REFRESH_SECRET", "dev-refresh-secret-must-differ-from-access"),
		AccessTTL:     accessTTL,
		RefreshTTL:    refreshTTL,
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func mustParseDuration(s string) time.Duration {
	d, err := time.ParseDuration(s)
	if err != nil {
		return 15 * time.Minute
	}
	return d
}
