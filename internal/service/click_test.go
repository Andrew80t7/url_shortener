package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Andrew80t7/url_shortener/internal/model"
	"github.com/Andrew80t7/url_shortener/internal/repository"
)

type clickRepositoryStub struct {
	createFn func(context.Context, repository.CreateClickParams) (model.Click, error)
	statsFn  func(context.Context, string) (model.ClickStats, error)
}

func (stub clickRepositoryStub) Create(ctx context.Context, params repository.CreateClickParams) (model.Click, error) {
	return stub.createFn(ctx, params)
}
func (stub clickRepositoryStub) Stats(ctx context.Context, key string) (model.ClickStats, error) {
	return stub.statsFn(ctx, key)
}

func TestClickServiceRecord(t *testing.T) {
	repositoryStub := clickRepositoryStub{createFn: func(_ context.Context, params repository.CreateClickParams) (model.Click, error) {
		if params.ShortKey != "key" || params.IP == nil || *params.IP != "192.0.2.1" || params.UserAgent != nil || params.Referrer != nil {
			t.Fatalf("params = %#v", params)
		}
		return model.Click{}, nil
	}}
	if err := NewClickService(repositoryStub).Record(context.Background(), RecordClickInput{ShortKey: "key", IP: " 192.0.2.1 "}); err != nil {
		t.Fatalf("Record() error = %v", err)
	}
}

func TestClickServiceStats(t *testing.T) {
	lastClick := time.Now()
	repositoryStub := clickRepositoryStub{statsFn: func(_ context.Context, key string) (model.ClickStats, error) {
		return model.ClickStats{ShortKey: key, TotalClicks: 2, LastClickAt: &lastClick}, nil
	}}
	stats, err := NewClickService(repositoryStub).Stats(context.Background(), "key")
	if err != nil || stats.TotalClicks != 2 {
		t.Fatalf("Stats() = %#v, %v", stats, err)
	}
}

func TestClickServiceStatsMapsNotFound(t *testing.T) {
	repositoryStub := clickRepositoryStub{statsFn: func(context.Context, string) (model.ClickStats, error) {
		return model.ClickStats{}, repository.ErrNotFound
	}}
	_, err := NewClickService(repositoryStub).Stats(context.Background(), "missing")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("Stats() error = %v, want ErrNotFound", err)
	}
}
