package config

import (
	"testing"
	"time"
)

func TestLoadDefaults(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("DATABASE_CONNECT_TIMEOUT", "")
	t.Setenv("SHUTDOWN_TIMEOUT", "")
	t.Setenv("REDIS_URL", "")
	t.Setenv("REDIRECT_CACHE_TTL", "")
	t.Setenv("REDIS_TIMEOUT", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Port != "8000" {
		t.Fatalf("Port = %q, want 8000", cfg.Port)
	}
	if cfg.DatabaseConnectTimeout != 5*time.Second {
		t.Fatalf("DatabaseConnectTimeout = %v, want 5s", cfg.DatabaseConnectTimeout)
	}
	if cfg.RedirectCacheTTL != 20*time.Minute || cfg.RedisTimeout != 500*time.Millisecond {
		t.Fatalf("Redis durations = %#v", cfg)
	}
}

func TestLoadEnvironment(t *testing.T) {
	t.Setenv("PORT", "9000")
	t.Setenv("DATABASE_URL", "postgres://example")
	t.Setenv("DATABASE_CONNECT_TIMEOUT", "3s")
	t.Setenv("SHUTDOWN_TIMEOUT", "7s")
	t.Setenv("REDIS_URL", "redis://cache:6379/1")
	t.Setenv("REDIRECT_CACHE_TTL", "15m")
	t.Setenv("REDIS_TIMEOUT", "250ms")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Port != "9000" || cfg.DatabaseURL != "postgres://example" {
		t.Fatalf("Load() = %#v", cfg)
	}
	if cfg.DatabaseConnectTimeout != 3*time.Second || cfg.ShutdownTimeout != 7*time.Second {
		t.Fatalf("Load() durations = %#v", cfg)
	}
	if cfg.RedisURL != "redis://cache:6379/1" || cfg.RedirectCacheTTL != 15*time.Minute || cfg.RedisTimeout != 250*time.Millisecond {
		t.Fatalf("Redis config = %#v", cfg)
	}
}

func TestLoadRejectsInvalidValues(t *testing.T) {
	t.Setenv("PORT", "70000")
	if _, err := Load(); err == nil {
		t.Fatal("Load() error = nil, want invalid port error")
	}
}
