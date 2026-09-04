package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Andrew80t7/url_shortener/internal/model"
	"github.com/Andrew80t7/url_shortener/internal/repository"
)

type ClickRepository interface {
	Create(context.Context, repository.CreateClickParams) (model.Click, error)
	Stats(context.Context, string) (model.ClickStats, error)
}

type RecordClickInput struct{ ShortKey, IP, UserAgent, Referrer string }

type ClickService struct{ repository ClickRepository }

func NewClickService(repository ClickRepository) *ClickService {
	return &ClickService{repository: repository}
}

func (service *ClickService) Record(ctx context.Context, input RecordClickInput) error {
	_, err := service.repository.Create(ctx, repository.CreateClickParams{
		ShortKey: input.ShortKey, IP: nullable(input.IP), UserAgent: nullable(input.UserAgent), Referrer: nullable(input.Referrer),
	})
	if err != nil {
		return fmt.Errorf("record click: %w", err)
	}
	return nil
}

func (service *ClickService) Stats(ctx context.Context, shortKey string) (model.ClickStats, error) {
	stats, err := service.repository.Stats(ctx, shortKey)
	if errors.Is(err, repository.ErrNotFound) {
		return model.ClickStats{}, ErrNotFound
	}
	if err != nil {
		return model.ClickStats{}, fmt.Errorf("get click stats: %w", err)
	}
	return stats, nil
}

func nullable(value string) *string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return &value
}
