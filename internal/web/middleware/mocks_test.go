package middleware

import (
	"context"
	"net/http"
	"rate-limiter-challenge/internal/infra/storage"
	"time"

	"github.com/stretchr/testify/mock"
)

type MockStorage struct {
	mock.Mock
}

func (m *MockStorage) IsBlocked(ctx context.Context, key string) (bool, error) {
	args := m.Called(ctx, key)
	return args.Bool(0), args.Error(1)
}

func (m *MockStorage) Increment(ctx context.Context, key string, window time.Duration) (int, error) {
	args := m.Called(ctx, key, window)
	return args.Int(0), args.Error(1)
}

func (m *MockStorage) Block(ctx context.Context, key string, blockDuration time.Duration) error {
	args := m.Called(ctx, key, blockDuration)
	return args.Error(0)
}

var _ storage.Storage = (*MockStorage)(nil)

type MockNextHandler struct {
	mock.Mock
}

func (m *MockNextHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	m.Called(w, r)
}
