package service

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/Andrew80t7/url_shortener/internal/model"
	"github.com/Andrew80t7/url_shortener/internal/repository"
	"github.com/Andrew80t7/url_shortener/internal/shortkey"
)

var (
	ErrInvalidURL             = errors.New("invalid URL")
	ErrInvalidAlias           = errors.New("invalid custom alias")
	ErrAliasConflict          = errors.New("custom alias already exists")
	ErrKeyGenerationExhausted = errors.New("short key generation attempts exhausted")
	ErrNotFound               = errors.New("url not found")
)

const (
	maxGenerateAttempts = 5
	minAliasLength      = 3
	maxAliasLength      = 32
)

type URLRepository interface {
	Create(context.Context, repository.CreateURLParams) (model.URL, error)
	GetByID(context.Context, int64) (model.URL, error)
	GetByShortKey(context.Context, string) (model.URL, error)
}

type CreateURLInput struct {
	OriginalURL string
	CustomAlias *string
}

type RedirectCache interface {
	GetOriginalURL(context.Context, string) (string, error)
	SetOriginalURL(context.Context, string, string, time.Duration) error
}

type URLService struct {
	repository       URLRepository
	generator        shortkey.Generator
	redirectCache    RedirectCache
	redirectCacheTTL time.Duration
}

func NewURLService(repository URLRepository, generator shortkey.Generator, redirectCache RedirectCache, redirectCacheTTL time.Duration) *URLService {
	return &URLService{
		repository:       repository,
		generator:        generator,
		redirectCache:    redirectCache,
		redirectCacheTTL: redirectCacheTTL,
	}
}

func (service *URLService) Create(ctx context.Context, input CreateURLInput) (model.URL, error) {
	originalURL := strings.TrimSpace(input.OriginalURL)
	if !validURL(originalURL) {
		return model.URL{}, ErrInvalidURL
	}

	if input.CustomAlias != nil {
		if !validAlias(*input.CustomAlias) {
			return model.URL{}, ErrInvalidAlias
		}
		created, err := service.createWithKey(ctx, originalURL, *input.CustomAlias)
		if errors.Is(err, repository.ErrShortKeyConflict) {
			return model.URL{}, ErrAliasConflict
		}
		if err != nil {
			return model.URL{}, fmt.Errorf("create URL with custom alias: %w", err)
		}
		return created, nil
	}

	for range maxGenerateAttempts {
		shortKey, err := service.generator.Generate()
		if err != nil {
			return model.URL{}, fmt.Errorf("generate short key: %w", err)
		}
		created, err := service.createWithKey(ctx, originalURL, shortKey)
		if errors.Is(err, repository.ErrShortKeyConflict) {
			continue
		}
		if err != nil {
			return model.URL{}, fmt.Errorf("create URL: %w", err)
		}
		return created, nil
	}
	return model.URL{}, ErrKeyGenerationExhausted
}

func (service *URLService) createWithKey(ctx context.Context, originalURL, shortKey string) (model.URL, error) {
	return service.repository.Create(ctx, repository.CreateURLParams{
		OriginalURL: originalURL,
		ShortKey:    shortKey,
	})
}

func (service *URLService) GetByID(ctx context.Context, id int64) (model.URL, error) {
	result, err := service.repository.GetByID(ctx, id)
	return mapRepositoryError(result, err)
}

func (service *URLService) GetByShortKey(ctx context.Context, shortKey string) (model.URL, error) {
	result, err := service.repository.GetByShortKey(ctx, shortKey)
	return mapRepositoryError(result, err)
}

// ResolveRedirect uses Redis as a best-effort cache and PostgreSQL as source of truth.
func (service *URLService) ResolveRedirect(ctx context.Context, shortKey string) (string, error) {
	if service.redirectCache != nil {
		if originalURL, err := service.redirectCache.GetOriginalURL(ctx, shortKey); err == nil {
			return originalURL, nil
		}
	}

	result, err := service.GetByShortKey(ctx, shortKey)
	if err != nil {
		return "", err
	}
	if service.redirectCache != nil {
		_ = service.redirectCache.SetOriginalURL(ctx, shortKey, result.OriginalURL, service.redirectCacheTTL)
	}
	return result.OriginalURL, nil
}

func validURL(value string) bool {
	parsed, err := url.ParseRequestURI(value)
	if err != nil || parsed.Hostname() == "" {
		return false
	}
	return strings.EqualFold(parsed.Scheme, "http") || strings.EqualFold(parsed.Scheme, "https")
}

func validAlias(alias string) bool {
	if len(alias) < minAliasLength || len(alias) > maxAliasLength {
		return false
	}
	for _, character := range alias {
		if !((character >= 'a' && character <= 'z') ||
			(character >= 'A' && character <= 'Z') ||
			(character >= '0' && character <= '9')) {
			return false
		}
	}
	return true
}

func mapRepositoryError(result model.URL, err error) (model.URL, error) {
	if errors.Is(err, repository.ErrNotFound) {
		return model.URL{}, ErrNotFound
	}
	if err != nil {
		return model.URL{}, fmt.Errorf("get URL: %w", err)
	}
	return result, nil
}
