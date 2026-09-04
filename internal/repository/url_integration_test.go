package repository

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/Andrew80t7/url_shortener/internal/database"
)

func TestURLRepositoryIntegration(t *testing.T) {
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
	if _, err := pool.Exec(ctx, "TRUNCATE urls RESTART IDENTITY CASCADE"); err != nil {
		t.Fatalf("truncate urls: %v", err)
	}

	repository := NewURLRepository(pool)
	expiresAt := time.Now().UTC().Add(time.Hour).Truncate(time.Microsecond)
	created, err := repository.Create(ctx, CreateURLParams{
		OriginalURL: "https://example.com/path",
		ShortKey:    "integration-key",
		ExpiresAt:   &expiresAt,
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if created.ID != 1 || created.ShortKey != "integration-key" || created.ExpiresAt == nil {
		t.Fatalf("Create() = %#v", created)
	}
	if _, err := repository.Create(ctx, CreateURLParams{
		OriginalURL: "https://example.org/other",
		ShortKey:    created.ShortKey,
	}); !errors.Is(err, ErrShortKeyConflict) {
		t.Fatalf("Create(duplicate short key) error = %v, want ErrShortKeyConflict", err)
	}

	byID, err := repository.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}
	if byID.ShortKey != created.ShortKey {
		t.Fatalf("GetByID() = %#v", byID)
	}

	byKey, err := repository.GetByShortKey(ctx, created.ShortKey)
	if err != nil {
		t.Fatalf("GetByShortKey() error = %v", err)
	}
	if byKey.ID != created.ID {
		t.Fatalf("GetByShortKey() = %#v", byKey)
	}

	if _, err := repository.GetByID(ctx, 999999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("GetByID(missing) error = %v, want ErrNotFound", err)
	}
	if _, err := repository.GetByShortKey(ctx, "missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("GetByShortKey(missing) error = %v, want ErrNotFound", err)
	}
}
