package repository

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/Andrew80t7/url_shortener/internal/database"
)

func TestClickRepositoryIntegration(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pool, err := database.Open(ctx, databaseURL)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	defer pool.Close()
	if _, err := pool.Exec(ctx, "TRUNCATE clicks, urls RESTART IDENTITY CASCADE"); err != nil {
		t.Fatalf("truncate tables: %v", err)
	}
	url, err := NewURLRepository(pool).Create(ctx, CreateURLParams{OriginalURL: "https://example.com", ShortKey: "stats-key"})
	if err != nil {
		t.Fatalf("create URL: %v", err)
	}
	repository := NewClickRepository(pool)
	for _, ip := range []string{"192.0.2.1", "192.0.2.1", "198.51.100.2"} {
		created, err := repository.Create(ctx, CreateClickParams{ShortKey: url.ShortKey, IP: &ip})
		if err != nil || created.URLID != url.ID {
			t.Fatalf("Create() = %#v, %v", created, err)
		}
	}
	if _, err := repository.Create(ctx, CreateClickParams{ShortKey: url.ShortKey}); err != nil {
		t.Fatalf("Create(empty IP) error = %v", err)
	}
	stats, err := repository.Stats(ctx, url.ShortKey)
	if err != nil {
		t.Fatalf("Stats() error = %v", err)
	}
	if stats.TotalClicks != 4 || stats.UniqueVisitors != 2 || stats.LastClickAt == nil {
		t.Fatalf("Stats() = %#v", stats)
	}
}
