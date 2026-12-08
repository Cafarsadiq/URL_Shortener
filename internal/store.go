package internal

import (
	"errors"
	"math/rand/v2"
	"sync"
)

const (
	charset    = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	codeLen    = 6
	maxRetries = 10
)

var (
	ErrNotFound = errors.New("url not found")
	ErrGenerate = errors.New("failed to generate unique code")
)

type Repository interface {
	Save(originalURL string) (string, error)
	Get(code string) (string, error)
}

type MemoryStore struct {
	mu   sync.RWMutex
	urls map[string]string
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		urls: make(map[string]string),
	}
}

func (s *MemoryStore) Save(originalURL string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for range maxRetries {
		code := generateCode(codeLen)
		if _, exists := s.urls[code]; !exists {
			s.urls[code] = originalURL
			return code, nil
		}
	}

	return "", ErrGenerate
}

func (s *MemoryStore) Get(code string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	u, ok := s.urls[code]
	if !ok {
		return "", ErrNotFound
	}

	return u, nil
}

func generateCode(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = charset[rand.IntN(len(charset))]
	}
	return string(b)
}
