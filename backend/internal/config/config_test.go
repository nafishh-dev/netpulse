package config

import (
	"testing"
)

func setRequiredEnv(t *testing.T) {
	t.Helper()
	t.Setenv("APP_PORT", "")
	t.Setenv("DB_HOST", "127.0.0.1")
	t.Setenv("DB_PORT", "")
	t.Setenv("DB_USER", "root")
	t.Setenv("DB_PASSWORD", "")
	t.Setenv("DB_NAME", "netpulse_db")
	t.Setenv("JWT_SECRET", "01234567890123456789012345678901")
	t.Setenv("JWT_EXPIRY_HOURS", "")
	t.Setenv("CORS_ALLOWED_ORIGINS", "")
	t.Setenv("CORS_ORIGIN", "")
}

func TestLoadAllowsEmptyDatabasePasswordAndAppliesDefaults(t *testing.T) {
	setRequiredEnv(t)
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DBPassword != "" {
		t.Fatalf("DB_PASSWORD = %q, want empty", cfg.DBPassword)
	}
	if cfg.DBPort != "3306" || cfg.AppPort != "8080" {
		t.Fatalf("default ports = DB:%s app:%s", cfg.DBPort, cfg.AppPort)
	}
	if len(cfg.CORSAllowedOrigins) != 1 || cfg.CORSAllowedOrigins[0] != "http://localhost:5173" {
		t.Fatalf("default CORS origins = %#v", cfg.CORSAllowedOrigins)
	}
}

func TestLoadRequiresLongJWTSecret(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("JWT_SECRET", "🔒🔒🔒🔒🔒🔒🔒🔒🔒🔒🔒🔒🔒🔒🔒🔒")
	if _, err := Load(); err == nil {
		t.Fatal("Load() accepted a JWT secret shorter than 32 characters")
	}
}

func TestLoadRejectsWildcardCORSOrigin(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("CORS_ALLOWED_ORIGINS", "*")
	if _, err := Load(); err == nil {
		t.Fatal("Load() accepted a wildcard CORS origin")
	}
}
