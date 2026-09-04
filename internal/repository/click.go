package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Andrew80t7/url_shortener/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CreateClickParams struct {
	ShortKey  string
	IP        *string
	UserAgent *string
	Referrer  *string
}

type ClickRepository struct{ pool *pgxpool.Pool }

func NewClickRepository(pool *pgxpool.Pool) *ClickRepository { return &ClickRepository{pool: pool} }

func (repository *ClickRepository) Create(ctx context.Context, params CreateClickParams) (model.Click, error) {
	const query = `
		INSERT INTO clicks (url_id, ip, user_agent, referrer)
		SELECT id, $2, $3, $4 FROM urls WHERE short_key = $1
		RETURNING id, url_id, created_at, ip, user_agent, referrer`
	var click model.Click
	err := repository.pool.QueryRow(ctx, query, params.ShortKey, params.IP, params.UserAgent, params.Referrer).Scan(
		&click.ID, &click.URLID, &click.CreatedAt, &click.IP, &click.UserAgent, &click.Referrer,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Click{}, ErrNotFound
	}
	if err != nil {
		return model.Click{}, fmt.Errorf("create click: %w", err)
	}
	return click, nil
}

func (repository *ClickRepository) Stats(ctx context.Context, shortKey string) (model.ClickStats, error) {
	const query = `
		SELECT u.short_key, COUNT(c.id), COUNT(DISTINCT NULLIF(c.ip, '')), MAX(c.created_at)
		FROM urls u LEFT JOIN clicks c ON c.url_id = u.id
		WHERE u.short_key = $1 GROUP BY u.id, u.short_key`
	stats, err := scanClickStats(repository.pool.QueryRow(ctx, query, shortKey))
	if errors.Is(err, pgx.ErrNoRows) {
		return model.ClickStats{}, ErrNotFound
	}
	if err != nil {
		return model.ClickStats{}, fmt.Errorf("get click stats: %w", err)
	}
	return stats, nil
}

func scanClickStats(row rowScanner) (model.ClickStats, error) {
	var stats model.ClickStats
	err := row.Scan(&stats.ShortKey, &stats.TotalClicks, &stats.UniqueVisitors, &stats.LastClickAt)
	return stats, err
}
