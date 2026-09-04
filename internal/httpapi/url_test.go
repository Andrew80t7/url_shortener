package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Andrew80t7/url_shortener/internal/model"
	"github.com/Andrew80t7/url_shortener/internal/service"
)

type urlServiceStub struct {
	createFn          func(context.Context, service.CreateURLInput) (model.URL, error)
	getByIDFn         func(context.Context, int64) (model.URL, error)
	resolveRedirectFn func(context.Context, string) (string, error)
}

func (stub urlServiceStub) Create(ctx context.Context, input service.CreateURLInput) (model.URL, error) {
	return stub.createFn(ctx, input)
}

func (stub urlServiceStub) GetByID(ctx context.Context, id int64) (model.URL, error) {
	return stub.getByIDFn(ctx, id)
}

func (stub urlServiceStub) ResolveRedirect(ctx context.Context, shortKey string) (string, error) {
	return stub.resolveRedirectFn(ctx, shortKey)
}

func TestCreateURL(t *testing.T) {
	createdAt := time.Date(2026, time.September, 3, 10, 0, 0, 0, time.UTC)
	type contextKey string
	const requestID contextKey = "request-id"
	stub := urlServiceStub{createFn: func(ctx context.Context, input service.CreateURLInput) (model.URL, error) {
		if got := ctx.Value(requestID); got != "test" {
			t.Fatalf("request context value = %v, want test", got)
		}
		if input.OriginalURL != "https://example.com/page" || input.CustomAlias != nil {
			t.Fatalf("input = %#v", input)
		}
		return model.URL{ID: 1, OriginalURL: input.OriginalURL, ShortKey: "abc12345", CreatedAt: createdAt}, nil
	}}
	request := httptest.NewRequest(http.MethodPost, "/api/v1/urls", strings.NewReader(`{"original_url":"https://example.com/page"}`))
	request = request.WithContext(context.WithValue(request.Context(), requestID, "test"))
	recorder := httptest.NewRecorder()

	New(nil, stub).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body = %s", recorder.Code, http.StatusCreated, recorder.Body.String())
	}
	if !strings.Contains(recorder.Body.String(), `"short_key":"abc12345"`) {
		t.Fatalf("body = %s", recorder.Body.String())
	}
}

func TestCreateURLBadRequest(t *testing.T) {
	tests := []struct {
		name string
		body string
		stub urlService
	}{
		{name: "invalid JSON", body: `{`, stub: nil},
		{name: "unknown field", body: `{"original_url":"https://example.com","alias":"x"}`, stub: nil},
		{name: "invalid URL", body: `{"original_url":"not-a-url"}`, stub: urlServiceStub{createFn: func(context.Context, service.CreateURLInput) (model.URL, error) {
			return model.URL{}, service.ErrInvalidURL
		}}},
		{name: "invalid alias", body: `{"original_url":"https://example.com","custom_alias":"bad-alias"}`, stub: urlServiceStub{createFn: func(context.Context, service.CreateURLInput) (model.URL, error) {
			return model.URL{}, service.ErrInvalidAlias
		}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			New(nil, tt.stub).ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/v1/urls", strings.NewReader(tt.body)))
			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
			}
		})
	}
}

func TestCreateURLCustomAliasConflict(t *testing.T) {
	stub := urlServiceStub{createFn: func(_ context.Context, input service.CreateURLInput) (model.URL, error) {
		if input.CustomAlias == nil || *input.CustomAlias != "MyAlias1" {
			t.Fatalf("input = %#v", input)
		}
		return model.URL{}, service.ErrAliasConflict
	}}
	recorder := httptest.NewRecorder()
	body := `{"original_url":"https://example.com","custom_alias":"MyAlias1"}`
	New(nil, stub).ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/v1/urls", strings.NewReader(body)))
	if recorder.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d; body = %s", recorder.Code, http.StatusConflict, recorder.Body.String())
	}
}

func TestGetURL(t *testing.T) {
	stub := urlServiceStub{getByIDFn: func(_ context.Context, id int64) (model.URL, error) {
		if id != 42 {
			t.Fatalf("id = %d, want 42", id)
		}
		return model.URL{ID: id, OriginalURL: "https://example.com", ShortKey: "shortkey"}, nil
	}}
	recorder := httptest.NewRecorder()
	New(nil, stub).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/urls/42", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
}

func TestGetURLFailures(t *testing.T) {
	tests := []struct {
		name string
		path string
		stub urlService
		want int
	}{
		{name: "invalid id", path: "/api/v1/urls/nope", want: http.StatusBadRequest},
		{name: "not found", path: "/api/v1/urls/7", stub: urlServiceStub{getByIDFn: func(context.Context, int64) (model.URL, error) {
			return model.URL{}, service.ErrNotFound
		}}, want: http.StatusNotFound},
		{name: "internal", path: "/api/v1/urls/7", stub: urlServiceStub{getByIDFn: func(context.Context, int64) (model.URL, error) {
			return model.URL{}, errors.New("secret database error")
		}}, want: http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			New(nil, tt.stub).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, tt.path, nil))
			if recorder.Code != tt.want {
				t.Fatalf("status = %d, want %d", recorder.Code, tt.want)
			}
			if strings.Contains(recorder.Body.String(), "secret database error") {
				t.Fatalf("internal error leaked in body: %s", recorder.Body.String())
			}
		})
	}
}

func TestRedirectURL(t *testing.T) {
	stub := urlServiceStub{resolveRedirectFn: func(_ context.Context, shortKey string) (string, error) {
		if shortKey != "abc12345" {
			t.Fatalf("shortKey = %q", shortKey)
		}
		return "https://example.com/target", nil
	}}
	recorder := httptest.NewRecorder()
	New(nil, stub).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/r/abc12345", nil))
	if recorder.Code != http.StatusFound {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusFound)
	}
	if location := recorder.Header().Get("Location"); location != "https://example.com/target" {
		t.Fatalf("Location = %q", location)
	}
}

func TestRedirectURLNotFound(t *testing.T) {
	stub := urlServiceStub{resolveRedirectFn: func(context.Context, string) (string, error) {
		return "", service.ErrNotFound
	}}
	recorder := httptest.NewRecorder()
	New(nil, stub).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/r/missing", nil))
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusNotFound)
	}
}
