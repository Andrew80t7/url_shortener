package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

const (
	defaultPort            = "8000"
	defaultDatabaseURL     = "postgres://url_shortener:url_shortener@localhost:5432/url_shortener?sslmode=disable"
	defaultRedisURL        = "redis://localhost:6379/0"
	defaultConnectTimeout  = 5 * time.Second
	defaultShutdownTimeout = 10 * time.Second
	defaultCacheTTL        = 20 * time.Minute
	defaultRedisTimeout    = 500 * time.Millisecond
)

// Config contains settings supplied through environment variables.
type Config struct {
	Port                   string
	DatabaseURL            string
	DatabaseConnectTimeout time.Duration
	ShutdownTimeout        time.Duration
	RedisURL               string
	RedirectCacheTTL       time.Duration
	RedisTimeout           time.Duration
}

// Load reads and validates application configuration.
func Load() (Config, error) {
	port := envOrDefault("PORT", defaultPort)
	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 {
		return Config{}, fmt.Errorf("PORT must be a number between 1 and 65535")
	}

	connectTimeout, err := duration("DATABASE_CONNECT_TIMEOUT", defaultConnectTimeout)
	if err != nil {
		return Config{}, err
	}
	shutdownTimeout, err := duration("SHUTDOWN_TIMEOUT", defaultShutdownTimeout)
	if err != nil {
		return Config{}, err
	}
	cacheTTL, err := duration("REDIRECT_CACHE_TTL", defaultCacheTTL)
	if err != nil {
		return Config{}, err
	}
	redisTimeout, err := duration("REDIS_TIMEOUT", defaultRedisTimeout)
	if err != nil {
		return Config{}, err
	}

	return Config{
		Port:                   port,
		DatabaseURL:            envOrDefault("DATABASE_URL", defaultDatabaseURL),
		DatabaseConnectTimeout: connectTimeout,
		ShutdownTimeout:        shutdownTimeout,
		RedisURL:               envOrDefault("REDIS_URL", defaultRedisURL),
		RedirectCacheTTL:       cacheTTL,
		RedisTimeout:           redisTimeout,
	}, nil
}

func envOrDefault(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func duration(name string, fallback time.Duration) (time.Duration, error) {
	value := os.Getenv(name)
	if value == "" {
		return fallback, nil
	}
	parsed, err := time.ParseDuration(value)
	if err != nil || parsed <= 0 {
		return 0, fmt.Errorf("%s must be a positive duration", name)
	}
	return parsed, nil
}
