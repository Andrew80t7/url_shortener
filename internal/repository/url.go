package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Andrew80t7/url_shortener/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound         = errors.New("url not found")
	ErrShortKeyConflict = errors.New("short key already exists")
)

const shortKeyUniqueConstraint = "urls_short_key_key"

type CreateURLParams struct {
	OriginalURL string
	ShortKey    string
	ExpiresAt   *time.Time
}

// URLRepository stores URLs in PostgreSQL.
type URLRepository struct {
	pool *pgxpool.Pool
}

func NewURLRepository(pool *pgxpool.Pool) *URLRepository {
	return &URLRepository{pool: pool}
}

func (repository *URLRepository) Create(ctx context.Context, params CreateURLParams) (model.URL, error) {
	const query = `
		INSERT INTO urls (original_url, short_key, expires_at)
		VALUES ($1, $2, $3)
		RETURNING id, original_url, short_key, created_at, expires_at`

	url, err := scanURL(repository.pool.QueryRow(ctx, query, params.OriginalURL, params.ShortKey, params.ExpiresAt))
	if isShortKeyConflict(err) {
		return model.URL{}, ErrShortKeyConflict
	}
	if err != nil {
		return model.URL{}, fmt.Errorf("create URL: %w", err)
	}
	return url, nil
}

func isShortKeyConflict(err error) bool {
	var postgresError *pgconn.PgError
	return errors.As(err, &postgresError) &&
		postgresError.Code == "23505" &&
		postgresError.ConstraintName == shortKeyUniqueConstraint
}

func (repository *URLRepository) GetByID(ctx context.Context, id int64) (model.URL, error) {
	const query = `
		SELECT id, original_url, short_key, created_at, expires_at
		FROM urls
		WHERE id = $1`

	return repository.get(ctx, query, id)
}

func (repository *URLRepository) GetByShortKey(ctx context.Context, shortKey string) (model.URL, error) {
	const query = `
		SELECT id, original_url, short_key, created_at, expires_at
		FROM urls
		WHERE short_key = $1`

	return repository.get(ctx, query, shortKey)
}

func (repository *URLRepository) get(ctx context.Context, query string, argument any) (model.URL, error) {
	url, err := scanURL(repository.pool.QueryRow(ctx, query, argument))
	if errors.Is(err, pgx.ErrNoRows) {
		return model.URL{}, ErrNotFound
	}
	if err != nil {
		return model.URL{}, fmt.Errorf("get URL: %w", err)
	}
	return url, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanURL(row rowScanner) (model.URL, error) {
	var url model.URL
	err := row.Scan(&url.ID, &url.OriginalURL, &url.ShortKey, &url.CreatedAt, &url.ExpiresAt)
	return url, err
}
