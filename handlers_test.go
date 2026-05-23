package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHTTPHandlers(t *testing.T) {
	shortener := NewURLShortener()
	mux := setupRoutes(shortener)

	t.Run("POST /shorten - Успех", func(t *testing.T) {
		reqBody, _ := json.Marshal(ShortenRequest{URL: "https://github.com"})
		req := httptest.NewRequest("POST", "/shorten", bytes.NewBuffer(reqBody))
		rec := httptest.NewRecorder()

		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("Ожидали 200 OK, получили %d", rec.Code)
		}

		var resp ShortenResponse
		json.NewDecoder(rec.Body).Decode(&resp)

		if resp.OriginalURL != "https://github.com" {
			t.Errorf("Неверный исходный URL в ответе: %s", resp.OriginalURL)
		}
		if len(resp.ShortURL) < 6 {
			t.Errorf("Слишком короткий ID: %s", resp.ShortURL)
		}
	})

	t.Run("POST /shorten - Невалидный URL", func(t *testing.T) {
		reqBody, _ := json.Marshal(ShortenRequest{URL: "bad-string"})
		req := httptest.NewRequest("POST", "/shorten", bytes.NewBuffer(reqBody))
		rec := httptest.NewRecorder()

		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("Ожидали 400 Bad Request, получили %d", rec.Code)
		}
	})

	t.Run("POST /shorten - Неверный JSON", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/shorten", bytes.NewBufferString("{broken..."))
		rec := httptest.NewRecorder()

		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("Ожидали 400, получили %d", rec.Code)
		}
	})

	t.Run("POST /shorten - Метод не поддерживается", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/shorten", nil)
		rec := httptest.NewRecorder()

		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("Ожидали 405, получили %d", rec.Code)
		}
	})

	t.Run("GET /{short_url} - Успешный редирект", func(t *testing.T) {
		target := "https://yandex.ru"
		id, _ := shortener.Shorten(target)

		req := httptest.NewRequest("GET", "/"+id, nil)
		rec := httptest.NewRecorder()

		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusFound {
			t.Errorf("Ожидали 302 Found, получили %d", rec.Code)
		}

		location := rec.Header().Get("Location")
		if location != target {
			t.Errorf("Ожидали редирект на %s, ушли на %s", target, location)
		}
	})

	t.Run("GET /{short_url} - Не найден", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/nonexistent", nil)
		rec := httptest.NewRecorder()

		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Errorf("Ожидали 404 Not Found, получили %d", rec.Code)
		}
	})

	t.Run("GET / - Пустой путь", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/", nil)
		rec := httptest.NewRecorder()

		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Errorf("Ожидали 404, получили %d", rec.Code)
		}
	})

	t.Run("GET /{short_url} - Неверный метод", func(t *testing.T) {
		req := httptest.NewRequest("PUT", "/someid", nil)
		rec := httptest.NewRecorder()

		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("Ожидали 405, получили %d", rec.Code)
		}
	})
}
