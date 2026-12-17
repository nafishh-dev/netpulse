package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort            string
	DBHost             string
	DBPort             string
	DBUser             string
	DBPassword         string
	DBName             string
	JWTSecret          string
	JWTExpiry          time.Duration
	CORSAllowedOrigins []string
}

func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, fmt.Errorf("load .env: %w", err)
	}

	cfg := Config{
		AppPort:    envOrDefault("APP_PORT", "8080"),
		DBHost:     strings.TrimSpace(os.Getenv("DB_HOST")),
		DBPort:     envOrDefault("DB_PORT", "3306"),
		DBUser:     strings.TrimSpace(os.Getenv("DB_USER")),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     strings.TrimSpace(os.Getenv("DB_NAME")),
		JWTSecret:  os.Getenv("JWT_SECRET"),
	}

	for key, value := range map[string]string{
		"DB_HOST": cfg.DBHost,
		"DB_USER": cfg.DBUser,
		"DB_NAME": cfg.DBName,
	} {
		if value == "" {
			return Config{}, fmt.Errorf("%s is required", key)
		}
	}
	if utf8.RuneCountInString(cfg.JWTSecret) < 32 {
		return Config{}, errors.New("JWT_SECRET must be at least 32 characters")
	}

	port, err := strconv.Atoi(cfg.DBPort)
	if err != nil || port < 1 || port > 65535 {
		return Config{}, errors.New("DB_PORT must be a number between 1 and 65535")
	}
	if appPort, err := strconv.Atoi(cfg.AppPort); err != nil || appPort < 1 || appPort > 65535 {
		return Config{}, errors.New("APP_PORT must be a number between 1 and 65535")
	}

	expiryHours := 24
	if raw := strings.TrimSpace(os.Getenv("JWT_EXPIRY_HOURS")); raw != "" {
		expiryHours, err = strconv.Atoi(raw)
		if err != nil || expiryHours < 1 {
			return Config{}, errors.New("JWT_EXPIRY_HOURS must be a positive number")
		}
	}
	cfg.JWTExpiry = time.Duration(expiryHours) * time.Hour
	cfg.CORSAllowedOrigins = parseOrigins(os.Getenv("CORS_ALLOWED_ORIGINS"))
	if len(cfg.CORSAllowedOrigins) == 0 {
		if legacyOrigin := strings.TrimSpace(os.Getenv("CORS_ORIGIN")); legacyOrigin != "" {
			cfg.CORSAllowedOrigins = parseOrigins(legacyOrigin)
		}
	}
	if len(cfg.CORSAllowedOrigins) == 0 {
		cfg.CORSAllowedOrigins = []string{"http://localhost:5173"}
	}
	for _, origin := range cfg.CORSAllowedOrigins {
		if origin == "*" {
			return Config{}, errors.New("CORS_ALLOWED_ORIGINS must not contain wildcard origins")
		}
	}

	return cfg, nil
}

func envOrDefault(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func parseOrigins(raw string) []string {
	parts := strings.Split(raw, ",")
	origins := make([]string, 0, len(parts))
	for _, origin := range parts {
		if value := strings.TrimSpace(origin); value != "" {
			origins = append(origins, value)
		}
	}
	return origins
}
