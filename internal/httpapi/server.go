package httpapi

import (
	"encoding/json"
	"net/http"
)

type messageResponse struct {
	Message string `json:"message"`
}

// New constructs the HTTP handler for the URL shortener service.
func New() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", root)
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
