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

type clickServiceStub struct {
	recordFn func(context.Context, service.RecordClickInput) error
	statsFn  func(context.Context, string) (model.ClickStats, error)
}

func (stub clickServiceStub) Record(ctx context.Context, input service.RecordClickInput) error {
	return stub.recordFn(ctx, input)
}
func (stub clickServiceStub) Stats(ctx context.Context, key string) (model.ClickStats, error) {
	return stub.statsFn(ctx, key)
}

func TestGetStats(t *testing.T) {
	lastClick := time.Date(2026, 9, 3, 12, 30, 0, 0, time.UTC)
	clicks := clickServiceStub{statsFn: func(_ context.Context, key string) (model.ClickStats, error) {
		return model.ClickStats{ShortKey: key, TotalClicks: 152, UniqueVisitors: 87, LastClickAt: &lastClick}, nil
	}}
	recorder := httptest.NewRecorder()
	New(nil, nil, clicks).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/stats/Ab3xK91z", nil))
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), `"total_clicks":152`) || !strings.Contains(recorder.Body.String(), `"unique_visitors":87`) {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
}

func TestGetStatsNotFound(t *testing.T) {
	clicks := clickServiceStub{statsFn: func(context.Context, string) (model.ClickStats, error) {
		return model.ClickStats{}, service.ErrNotFound
	}}
	recorder := httptest.NewRecorder()
	New(nil, nil, clicks).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/stats/missing", nil))
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d", recorder.Code)
	}
}

func TestRedirectRecordsClickAndIgnoresAnalyticsError(t *testing.T) {
	urls := urlServiceStub{resolveRedirectFn: func(context.Context, string) (string, error) { return "https://example.com/target", nil }}
	called := false
	clicks := clickServiceStub{recordFn: func(_ context.Context, input service.RecordClickInput) error {
		called = true
		if input.ShortKey != "key" || input.IP != "203.0.113.10" || input.UserAgent != "test-agent" || input.Referrer != "https://ref.example/" {
			t.Fatalf("input = %#v", input)
		}
		return errors.New("analytics unavailable")
	}}
	request := httptest.NewRequest(http.MethodGet, "/r/key", nil)
	request.Header.Set("X-Forwarded-For", "203.0.113.10, 10.0.0.1")
	request.Header.Set("User-Agent", "test-agent")
	request.Header.Set("Referer", "https://ref.example/")
	recorder := httptest.NewRecorder()
	New(nil, urls, clicks).ServeHTTP(recorder, request)
	if !called || recorder.Code != http.StatusFound {
		t.Fatalf("called = %v, status = %d", called, recorder.Code)
	}
}
