package main

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net/url"
	"strings"
	"sync"
)

type URLShortener struct {
	urls map[string]string
	mu   sync.RWMutex
}

func NewURLShortener() *URLShortener {
	return &URLShortener{
		urls: make(map[string]string),
	}
}

// Создает короткий идентификатор для URL
func (us *URLShortener) Shorten(originalURL string) (string, error) {
	if !isValidURL(originalURL) {
		return "", fmt.Errorf("invalid URL format")
	}

	us.mu.Lock()
	defer us.mu.Unlock()

	// Генерируем уникальный ID и проверяем на коллизии
	var shortID string
	for {
		shortID = generateShortID()
		if _, exists := us.urls[shortID]; !exists {
			break
		}
	}

	us.urls[shortID] = originalURL
	return shortID, nil
}

// Возвращает оригинальный URL по короткому ID
func (us *URLShortener) GetOriginal(shortID string) (string, error) {
	us.mu.RLock()
	defer us.mu.RUnlock()

	originalURL, exists := us.urls[shortID]
	if !exists {
		return "", fmt.Errorf("short URL not found")
	}
	return originalURL, nil
}

// Генерирует случайный короткий идентификатор (6-8 символов)
func generateShortID() string {
	b := make([]byte, 5)
	_, err := rand.Read(b)
	if err != nil {
		return "abcdef"
	}

	id := base64.RawURLEncoding.EncodeToString(b)

	// Обрезаем до гарантированных 7 символов (соответствует диапазону 6-8)
	if len(id) > 7 {
		return id[:7]
	}
	return id
}

// Проверяет корректность URL
func isValidURL(str string) bool {
	u, err := url.ParseRequestURI(str)
	if err != nil {
		return false
	}
	// Обязательно проверяем протокол и наличие хоста
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}
	if u.Host == "" || !strings.Contains(u.Host, ".") {
		return false
	}
	return true
}
