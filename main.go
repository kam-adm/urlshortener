package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

type ShortenRequest struct {
	URL string `json:"url"`
}

type ShortenResponse struct {
	ShortURL    string `json:"short_url"`
	OriginalURL string `json:"original_url"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

// Конфигурирует маршруты вокруг инстанса URLShortener
func setupRoutes(us *URLShortener) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/shorten", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		var req ShortenRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(ErrorResponse{Error: "Invalid JSON"})
			return
		}

		shortID, err := us.Shorten(req.URL)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(ShortenResponse{
			ShortURL:    shortID,
			OriginalURL: req.URL,
		})
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		shortID := strings.TrimPrefix(r.URL.Path, "/")
		if shortID == "" || strings.Contains(shortID, "/") {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		originalURL, err := us.GetOriginal(shortID)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		http.Redirect(w, r, originalURL, http.StatusFound)
	})

	return mux
}

func main() {
	shortener := NewURLShortener()
	mux := setupRoutes(shortener)
	println("Сервер успешно запущен на порту :8080")
	http.ListenAndServe(":8080", mux)
}
