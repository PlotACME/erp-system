package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Environment   string
	Port          string
	DatabasePath  string
	JWTSecret     string
	TokenTTL      time.Duration
	AdminEmail    string
	AdminName     string
	AdminPassword string
}

func Load() Config {
	return Config{
		Environment:   env("APP_ENV", "development"),
		Port:          env("PORT", "3000"),
		DatabasePath:  env("DATABASE_PATH", "data/acme-erp.db"),
		JWTSecret:     env("JWT_SECRET", "acme-erp-development-secret-change-me"),
		TokenTTL:      time.Duration(envInt("TOKEN_TTL_HOURS", 24)) * time.Hour,
		AdminEmail:    env("ADMIN_EMAIL", "admin@acme.test"),
		AdminName:     env("ADMIN_NAME", "ACME Administrator"),
		AdminPassword: env("ADMIN_PASSWORD", "acme-admin"),
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func envInt(key string, fallback int) int {
	value, err := strconv.Atoi(os.Getenv(key))
	if err != nil {
		return fallback
	}
	return value
}
