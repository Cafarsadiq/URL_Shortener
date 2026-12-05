package internal

import (
	"crypto/rand"
	"errors"
	"math/big"
	"sync"
)

const (
	alphabet   = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	codeLength = 6
	maxRetries = 10
)

var (
	ErrNotFound = errors.New("url not found")
	ErrGenerate = errors.New("could not generate unique code")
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

	for i := 0; i < maxRetries; i++ {
		code, err := randomString(codeLength)
		if err != nil {
			return "", err
		}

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

	originalURL, ok := s.urls[code]
	if !ok {
		return "", ErrNotFound
	}

	return originalURL, nil
}

func randomString(n int) (string, error) {
	b := make([]byte, n)
	max := big.NewInt(int64(len(alphabet)))

	for i := range b {
		num, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		b[i] = alphabet[num.Int64()]
	}

	return string(b), nil
}
