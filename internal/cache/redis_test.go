package cache

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestRedisKey(t *testing.T) {
	if got := redisKey("abc123"); got != "url:abc123" {
		t.Fatalf("redisKey() = %q, want url:abc123", got)
	}
}

func TestRedisIntegration(t *testing.T) {
	redisURL := os.Getenv("TEST_REDIS_URL")
	if redisURL == "" {
		t.Skip("TEST_REDIS_URL is not set")
	}

	redisCache, err := NewRedis(redisURL, time.Second)
	if err != nil {
		t.Fatalf("NewRedis() error = %v", err)
	}
	defer func() { _ = redisCache.Close() }()
	ctx := context.Background()
	shortKey := fmt.Sprintf("integration-%d", time.Now().UnixNano())
	if _, err := redisCache.GetOriginalURL(ctx, shortKey); !errors.Is(err, ErrMiss) {
		t.Fatalf("GetOriginalURL(missing) error = %v, want ErrMiss", err)
	}

	const ttl = 2 * time.Minute
	if err := redisCache.SetOriginalURL(ctx, shortKey, "https://example.com/target", ttl); err != nil {
		t.Fatalf("SetOriginalURL() error = %v", err)
	}
	value, err := redisCache.GetOriginalURL(ctx, shortKey)
	if err != nil {
		t.Fatalf("GetOriginalURL() error = %v", err)
	}
	if value != "https://example.com/target" {
		t.Fatalf("GetOriginalURL() = %q", value)
	}
	remainingTTL, err := redisCache.client.TTL(ctx, redisKey(shortKey)).Result()
	if err != nil || remainingTTL <= 0 || remainingTTL > ttl {
		t.Fatalf("TTL = %v, error = %v", remainingTTL, err)
	}
}
