package main

import (
	"testing"
)

func TestURLShortener_Shorten(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		wantErr bool
	}{
		{"валидный HTTP URL", "http://example.com", false},
		{"валидный HTTPS URL", "https://google.com/search?q=test", false},
		{"невалидный URL", "not-a-url", true},
		{"пустая строка", "", true},
		{"невалидный хост без точки", "https://localhost", true},
		{"невалидная схема FTP", "ftp://files.com", true},
	}

	shortener := NewURLShortener()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shortID, err := shortener.Shorten(tt.url)
			if (err != nil) != tt.wantErr {
				t.Errorf("ошибка = %v, ожидали ошибку = %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && len(shortID) < 6 {
				t.Errorf("короткий ID слишком короткий: %s", shortID)
			}
		})
	}
}

func TestURLShortener_GetOriginal(t *testing.T) {
	shortener := NewURLShortener()
	targetURL := "https://golang.org"

	t.Run("успешное получение оригинального URL", func(t *testing.T) {
		id, err := shortener.Shorten(targetURL)
		if err != nil {
			t.Fatalf("не ожидали ошибку при сокращении: %v", err)
		}

		original, err := shortener.GetOriginal(id)
		if err != nil {
			t.Fatalf("не ожидали ошибку при поиске: %v", err)
		}

		if original != targetURL {
			t.Errorf("ожидали %s, получили %s", targetURL, original)
		}
	})

	t.Run("ошибка при поиске несуществующего ключа", func(t *testing.T) {
		_, err := shortener.GetOriginal("missing")
		if err == nil {
			t.Error("ожидали ошибку, но ее не произошло")
		}
	})
}
