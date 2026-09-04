package httpapi

import (
	"errors"
	"net"
	"net/http"
	"strings"

	"github.com/Andrew80t7/url_shortener/internal/service"
)

func getStats(clicks clickService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if clicks == nil {
			writeError(w, http.StatusInternalServerError, "internal server error")
			return
		}
		stats, err := clicks.Stats(r.Context(), r.PathValue("short_key"))
		if errors.Is(err, service.ErrNotFound) {
			writeError(w, http.StatusNotFound, "URL not found")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal server error")
			return
		}
		writeJSON(w, http.StatusOK, stats)
	}
}

func clientIP(r *http.Request) string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		if first, _, ok := strings.Cut(forwarded, ","); ok {
			return strings.TrimSpace(first)
		}
		return strings.TrimSpace(forwarded)
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}
