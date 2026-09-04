package cache

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

var ErrMiss = errors.New("cache miss")

// Redis stores redirect targets independently from PostgreSQL persistence.
type Redis struct {
	client *redis.Client
}

func NewRedis(redisURL string, timeout time.Duration) (*Redis, error) {
	options, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("parse Redis URL: %w", err)
	}
	options.DialTimeout = timeout
	options.ReadTimeout = timeout
	options.WriteTimeout = timeout
	options.PoolTimeout = timeout
	options.MaxRetries = 1
	return &Redis{client: redis.NewClient(options)}, nil
}

func (cache *Redis) GetOriginalURL(ctx context.Context, shortKey string) (string, error) {
	value, err := cache.client.Get(ctx, redisKey(shortKey)).Result()
	if errors.Is(err, redis.Nil) {
		return "", ErrMiss
	}
	if err != nil {
		return "", fmt.Errorf("get redirect from Redis: %w", err)
	}
	return value, nil
}

func (cache *Redis) SetOriginalURL(ctx context.Context, shortKey, originalURL string, ttl time.Duration) error {
	if err := cache.client.Set(ctx, redisKey(shortKey), originalURL, ttl).Err(); err != nil {
		return fmt.Errorf("set redirect in Redis: %w", err)
	}
	return nil
}

func (cache *Redis) Ping(ctx context.Context) error {
	if err := cache.client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("ping Redis: %w", err)
	}
	return nil
}

func (cache *Redis) Close() error {
	return cache.client.Close()
}

func redisKey(shortKey string) string {
	return "url:" + shortKey
}
