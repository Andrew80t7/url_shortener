package httpapi

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/Andrew80t7/url_shortener/internal/model"
	"github.com/Andrew80t7/url_shortener/internal/service"
)

type messageResponse struct {
	Message string `json:"message"`
}

type statusResponse struct {
	Status string `json:"status"`
}

type readinessChecker interface {
	Ping(context.Context) error
}

type urlService interface {
	Create(context.Context, service.CreateURLInput) (model.URL, error)
	GetByID(context.Context, int64) (model.URL, error)
	ResolveRedirect(context.Context, string) (string, error)
}

type clickService interface {
	Record(context.Context, service.RecordClickInput) error
	Stats(context.Context, string) (model.ClickStats, error)
}

// New constructs the HTTP handler for the URL shortener service.
func New(database readinessChecker, urls urlService, analytics ...clickService) http.Handler {
	var clicks clickService
	if len(analytics) > 0 {
		clicks = analytics[0]
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", root)
	mux.HandleFunc("GET /health", health)
	mux.HandleFunc("GET /ready", readiness(database))
	mux.HandleFunc("POST /api/v1/urls", createURL(urls))
	mux.HandleFunc("GET /api/v1/urls/{id}", getURL(urls))
	mux.HandleFunc("GET /r/{short_key}", redirectURL(urls, clicks, slog.Default()))
	mux.HandleFunc("GET /api/v1/stats/{short_key}", getStats(clicks))
	return mux
}

func root(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(messageResponse{Message: "Hello World"})
}

func health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, statusResponse{Status: "ok"})
}

func readiness(database readinessChecker) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if database == nil {
			writeJSON(w, http.StatusServiceUnavailable, statusResponse{Status: "unavailable"})
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := database.Ping(ctx); err != nil {
			writeJSON(w, http.StatusServiceUnavailable, statusResponse{Status: "unavailable"})
			return
		}
		writeJSON(w, http.StatusOK, statusResponse{Status: "ok"})
	}
}

func writeJSON(w http.ResponseWriter, status int, response any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(response)
}
