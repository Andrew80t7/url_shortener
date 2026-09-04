package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Andrew80t7/url_shortener/internal/cache"
	"github.com/Andrew80t7/url_shortener/internal/model"
	"github.com/Andrew80t7/url_shortener/internal/repository"
)

type repositoryStub struct {
	createFn        func(context.Context, repository.CreateURLParams) (model.URL, error)
	getByIDFn       func(context.Context, int64) (model.URL, error)
	getByShortKeyFn func(context.Context, string) (model.URL, error)
}

type redirectCacheStub struct {
	getFn func(context.Context, string) (string, error)
	setFn func(context.Context, string, string, time.Duration) error
}

func (stub redirectCacheStub) GetOriginalURL(ctx context.Context, shortKey string) (string, error) {
	return stub.getFn(ctx, shortKey)
}

func (stub redirectCacheStub) SetOriginalURL(ctx context.Context, shortKey, originalURL string, ttl time.Duration) error {
	return stub.setFn(ctx, shortKey, originalURL, ttl)
}

func (stub repositoryStub) Create(ctx context.Context, params repository.CreateURLParams) (model.URL, error) {
	return stub.createFn(ctx, params)
}

func (stub repositoryStub) GetByID(ctx context.Context, id int64) (model.URL, error) {
	return stub.getByIDFn(ctx, id)
}

func (stub repositoryStub) GetByShortKey(ctx context.Context, shortKey string) (model.URL, error) {
	return stub.getByShortKeyFn(ctx, shortKey)
}

type generatorStub struct {
	key string
	err error
}

func (stub generatorStub) Generate() (string, error) { return stub.key, stub.err }

func TestURLServiceCreate(t *testing.T) {
	repository := repositoryStub{createFn: func(_ context.Context, params repository.CreateURLParams) (model.URL, error) {
		if params.OriginalURL != "https://example.com/path" || params.ShortKey != "generated" {
			t.Fatalf("params = %#v", params)
		}
		return model.URL{ID: 1, OriginalURL: params.OriginalURL, ShortKey: params.ShortKey}, nil
	}}
	result, err := NewURLService(repository, generatorStub{key: "generated"}, nil, 0).Create(context.Background(), CreateURLInput{OriginalURL: " https://example.com/path "})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if result.ID != 1 {
		t.Fatalf("Create() result = %#v", result)
	}
}

func TestURLServiceRejectsInvalidURL(t *testing.T) {
	values := []string{"", "example.com", "ftp://example.com", "https:///missing-host"}
	for _, value := range values {
		t.Run(value, func(t *testing.T) {
			_, err := NewURLService(repositoryStub{}, generatorStub{}, nil, 0).Create(context.Background(), CreateURLInput{OriginalURL: value})
			if !errors.Is(err, ErrInvalidURL) {
				t.Fatalf("Create() error = %v, want ErrInvalidURL", err)
			}
		})
	}
}

func TestURLServiceRetriesGeneratedKeyCollision(t *testing.T) {
	generator := &generatorSequence{keys: []string{"collision", "available"}}
	createCalls := 0
	repository := repositoryStub{createFn: func(_ context.Context, params repository.CreateURLParams) (model.URL, error) {
		createCalls++
		if params.ShortKey == "collision" {
			return model.URL{}, repository.ErrShortKeyConflict
		}
		return model.URL{ID: 1, OriginalURL: params.OriginalURL, ShortKey: params.ShortKey}, nil
	}}

	created, err := NewURLService(repository, generator, nil, 0).Create(context.Background(), CreateURLInput{OriginalURL: "https://example.com"})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if created.ShortKey != "available" || createCalls != 2 {
		t.Fatalf("Create() = %#v, create calls = %d", created, createCalls)
	}
}

func TestURLServiceStopsAfterMaximumKeyAttempts(t *testing.T) {
	generator := &generatorSequence{keys: []string{"key00001", "key00002", "key00003", "key00004", "key00005"}}
	createCalls := 0
	repository := repositoryStub{createFn: func(context.Context, repository.CreateURLParams) (model.URL, error) {
		createCalls++
		return model.URL{}, repository.ErrShortKeyConflict
	}}

	_, err := NewURLService(repository, generator, nil, 0).Create(context.Background(), CreateURLInput{OriginalURL: "https://example.com"})
	if !errors.Is(err, ErrKeyGenerationExhausted) {
		t.Fatalf("Create() error = %v, want ErrKeyGenerationExhausted", err)
	}
	if createCalls != maxGenerateAttempts || generator.calls != maxGenerateAttempts {
		t.Fatalf("create calls = %d, generator calls = %d, want %d", createCalls, generator.calls, maxGenerateAttempts)
	}
}

func TestURLServiceCustomAliasConflictDoesNotRetry(t *testing.T) {
	alias := "MyAlias1"
	generator := &generatorSequence{keys: []string{"mustNotBeUsed"}}
	createCalls := 0
	repository := repositoryStub{createFn: func(_ context.Context, params repository.CreateURLParams) (model.URL, error) {
		createCalls++
		if params.ShortKey != alias {
			t.Fatalf("short key = %q, want custom alias", params.ShortKey)
		}
		return model.URL{}, repository.ErrShortKeyConflict
	}}

	_, err := NewURLService(repository, generator, nil, 0).Create(context.Background(), CreateURLInput{
		OriginalURL: "https://example.com",
		CustomAlias: &alias,
	})
	if !errors.Is(err, ErrAliasConflict) {
		t.Fatalf("Create() error = %v, want ErrAliasConflict", err)
	}
	if createCalls != 1 || generator.calls != 0 {
		t.Fatalf("create calls = %d, generator calls = %d", createCalls, generator.calls)
	}
}

func TestURLServiceRejectsInvalidCustomAlias(t *testing.T) {
	aliases := []string{"", "ab", "has-dash", "contains space", "abcdefghijklmnopqrstuvwxyzABCDEFG"}
	for _, alias := range aliases {
		t.Run(alias, func(t *testing.T) {
			_, err := NewURLService(repositoryStub{}, generatorStub{}, nil, 0).Create(context.Background(), CreateURLInput{
				OriginalURL: "https://example.com",
				CustomAlias: &alias,
			})
			if !errors.Is(err, ErrInvalidAlias) {
				t.Fatalf("Create() error = %v, want ErrInvalidAlias", err)
			}
		})
	}
}

type generatorSequence struct {
	keys  []string
	calls int
}

func (generator *generatorSequence) Generate() (string, error) {
	key := generator.keys[generator.calls]
	generator.calls++
	return key, nil
}

func TestURLServiceMapsNotFound(t *testing.T) {
	repository := repositoryStub{getByIDFn: func(context.Context, int64) (model.URL, error) {
		return model.URL{}, repository.ErrNotFound
	}}
	_, err := NewURLService(repository, generatorStub{}, nil, 0).GetByID(context.Background(), 1)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("GetByID() error = %v, want ErrNotFound", err)
	}
}

func TestResolveRedirectCacheHit(t *testing.T) {
	repositoryCalls := 0
	repository := repositoryStub{getByShortKeyFn: func(context.Context, string) (model.URL, error) {
		repositoryCalls++
		return model.URL{}, errors.New("repository must not be called")
	}}
	redirectCache := redirectCacheStub{
		getFn: func(_ context.Context, shortKey string) (string, error) {
			if shortKey != "cached" {
				t.Fatalf("short key = %q", shortKey)
			}
			return "https://cached.example.com", nil
		},
		setFn: func(context.Context, string, string, time.Duration) error {
			t.Fatal("SetOriginalURL must not be called on hit")
			return nil
		},
	}

	result, err := NewURLService(repository, generatorStub{}, redirectCache, 20*time.Minute).ResolveRedirect(context.Background(), "cached")
	if err != nil || result != "https://cached.example.com" || repositoryCalls != 0 {
		t.Fatalf("ResolveRedirect() = %q, %v; repository calls = %d", result, err, repositoryCalls)
	}
}

func TestResolveRedirectCacheMiss(t *testing.T) {
	const ttl = 20 * time.Minute
	repository := repositoryStub{getByShortKeyFn: func(_ context.Context, shortKey string) (model.URL, error) {
		return model.URL{ShortKey: shortKey, OriginalURL: "https://database.example.com"}, nil
	}}
	setCalls := 0
	redirectCache := redirectCacheStub{
		getFn: func(context.Context, string) (string, error) { return "", cache.ErrMiss },
		setFn: func(_ context.Context, shortKey, originalURL string, gotTTL time.Duration) error {
			setCalls++
			if shortKey != "missing" || originalURL != "https://database.example.com" || gotTTL != ttl {
				t.Fatalf("SetOriginalURL(%q, %q, %v)", shortKey, originalURL, gotTTL)
			}
			return nil
		},
	}

	result, err := NewURLService(repository, generatorStub{}, redirectCache, ttl).ResolveRedirect(context.Background(), "missing")
	if err != nil || result != "https://database.example.com" || setCalls != 1 {
		t.Fatalf("ResolveRedirect() = %q, %v; set calls = %d", result, err, setCalls)
	}
}

func TestResolveRedirectRedisErrorFallsBackToPostgreSQL(t *testing.T) {
	repositoryCalls := 0
	repository := repositoryStub{getByShortKeyFn: func(context.Context, string) (model.URL, error) {
		repositoryCalls++
		return model.URL{OriginalURL: "https://database.example.com"}, nil
	}}
	redirectCache := redirectCacheStub{
		getFn: func(context.Context, string) (string, error) { return "", errors.New("redis unavailable") },
		setFn: func(context.Context, string, string, time.Duration) error { return errors.New("redis unavailable") },
	}

	result, err := NewURLService(repository, generatorStub{}, redirectCache, time.Minute).ResolveRedirect(context.Background(), "key")
	if err != nil || result != "https://database.example.com" || repositoryCalls != 1 {
		t.Fatalf("ResolveRedirect() = %q, %v; repository calls = %d", result, err, repositoryCalls)
	}
}

func TestResolveRedirectPostgreSQLNotFound(t *testing.T) {
	repository := repositoryStub{getByShortKeyFn: func(context.Context, string) (model.URL, error) {
		return model.URL{}, repository.ErrNotFound
	}}
	setCalls := 0
	redirectCache := redirectCacheStub{
		getFn: func(context.Context, string) (string, error) { return "", cache.ErrMiss },
		setFn: func(context.Context, string, string, time.Duration) error {
			setCalls++
			return nil
		},
	}

	_, err := NewURLService(repository, generatorStub{}, redirectCache, time.Minute).ResolveRedirect(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) || setCalls != 0 {
		t.Fatalf("ResolveRedirect() error = %v, set calls = %d", err, setCalls)
	}
}
