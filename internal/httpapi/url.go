package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/Andrew80t7/url_shortener/internal/service"
)

type createURLRequest struct {
	OriginalURL string  `json:"original_url"`
	CustomAlias *string `json:"custom_alias"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func createURL(urls urlService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var request createURLRequest
		if err := decodeJSON(r, &request); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if urls == nil {
			writeError(w, http.StatusInternalServerError, "internal server error")
			return
		}
		created, err := urls.Create(r.Context(), service.CreateURLInput{
			OriginalURL: request.OriginalURL,
			CustomAlias: request.CustomAlias,
		})
		if errors.Is(err, service.ErrInvalidURL) {
			writeError(w, http.StatusBadRequest, "invalid original_url")
			return
		}
		if errors.Is(err, service.ErrInvalidAlias) {
			writeError(w, http.StatusBadRequest, "invalid custom_alias")
			return
		}
		if errors.Is(err, service.ErrAliasConflict) {
			writeError(w, http.StatusConflict, "custom_alias already exists")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal server error")
			return
		}
		writeJSON(w, http.StatusCreated, created)
	}
}

func getURL(urls urlService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || id <= 0 {
			writeError(w, http.StatusBadRequest, "invalid URL id")
			return
		}
		if urls == nil {
			writeError(w, http.StatusInternalServerError, "internal server error")
			return
		}
		result, err := urls.GetByID(r.Context(), id)
		if errors.Is(err, service.ErrNotFound) {
			writeError(w, http.StatusNotFound, "URL not found")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal server error")
			return
		}
		writeJSON(w, http.StatusOK, result)
	}
}

func redirectURL(urls urlService, clicks clickService, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if urls == nil {
			writeError(w, http.StatusInternalServerError, "internal server error")
			return
		}
		originalURL, err := urls.ResolveRedirect(r.Context(), r.PathValue("short_key"))
		if errors.Is(err, service.ErrNotFound) {
			writeError(w, http.StatusNotFound, "URL not found")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal server error")
			return
		}
		if clicks != nil {
			err = clicks.Record(r.Context(), service.RecordClickInput{
				ShortKey: r.PathValue("short_key"), IP: clientIP(r), UserAgent: r.UserAgent(), Referrer: r.Referer(),
			})
			if err != nil {
				logger.Error("record click failed", "short_key", r.PathValue("short_key"), "error", err)
			}
		}
		http.Redirect(w, r, originalURL, http.StatusFound)
	}
}

func decodeJSON(r *http.Request, destination any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("request body must contain one JSON object")
	}
	return nil
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}
