package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Andrew80t7/url_shortener/internal/cache"
	"github.com/Andrew80t7/url_shortener/internal/config"
	"github.com/Andrew80t7/url_shortener/internal/database"
	"github.com/Andrew80t7/url_shortener/internal/httpapi"
	"github.com/Andrew80t7/url_shortener/internal/repository"
	"github.com/Andrew80t7/url_shortener/internal/service"
	"github.com/Andrew80t7/url_shortener/internal/shortkey"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("application stopped", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	connectCtx, cancelConnect := context.WithTimeout(ctx, cfg.DatabaseConnectTimeout)
	pool, err := database.Open(connectCtx, cfg.DatabaseURL)
	cancelConnect()
	if err != nil {
		return err
	}
	defer pool.Close()
	logger.Info("connected to PostgreSQL")
	urlRepository := repository.NewURLRepository(pool)
	clickRepository := repository.NewClickRepository(pool)
	redirectCache, err := cache.NewRedis(cfg.RedisURL, cfg.RedisTimeout)

	if err != nil {
		return fmt.Errorf("create Redis cache: %w", err)
	}
	defer func() {
		if err := redirectCache.Close(); err != nil {
			logger.Warn("close Redis cache failed", "error", err)
		}
	}()

	redisPingCtx, cancelRedisPing := context.WithTimeout(ctx, cfg.RedisTimeout)
	if err := redirectCache.Ping(redisPingCtx); err != nil {
		logger.Warn("Redis unavailable; redirects will use PostgreSQL", "error", err)
	} else {
		logger.Info("connected to Redis")
	}
	cancelRedisPing()

	keyGenerator, err := shortkey.NewRandomGenerator(shortkey.DefaultLength)
	if err != nil {
		return fmt.Errorf("create short key generator: %w", err)
	}
	urlService := service.NewURLService(urlRepository, keyGenerator, redirectCache, cfg.RedirectCacheTTL)
	clickService := service.NewClickService(clickRepository)

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           httpapi.New(pool, urlService, clickService),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			logger.Error("server shutdown failed", "error", err)
		}
	}()

	logger.Info("server started", "address", server.Addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve HTTP: %w", err)
	}
	return nil
}
