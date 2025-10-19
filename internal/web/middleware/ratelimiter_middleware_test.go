package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"rate-limiter-challenge/internal/config"
	"rate-limiter-challenge/internal/limiter"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type MiddlewareSuite struct {
	suite.Suite
	mockStorage *MockStorage
	mockNext    *MockNextHandler
	limiter     *limiter.RateLimiter
	middleware  *LimiterMiddleware
	testConfig  *config.Config
}

func (s *MiddlewareSuite) SetupTest() {
	s.mockStorage = new(MockStorage)
	s.mockNext = new(MockNextHandler)
	s.limiter = limiter.NewRateLimiter(s.mockStorage)

	s.testConfig = &config.Config{
		RateLimitWindow:    1 * time.Second,
		IPMaxReqs:          5,
		IPBlockDuration:    10 * time.Second,
		TokenMaxReqs:       100,
		TokenBlockDuration: 20 * time.Second,
	}

	s.middleware = NewLimiterMiddleware(s.limiter, s.testConfig)
}

func TestMiddlewareSuite(t *testing.T) {
	suite.Run(t, new(MiddlewareSuite))
}

func (s *MiddlewareSuite) TestIP_Allowed() {
	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = "1.1.1.1:12345"
	rr := httptest.NewRecorder()

	s.mockStorage.On("IsBlocked", mock.Anything, "ip:1.1.1.1").Return(false, nil).Once()
	s.mockStorage.On("Increment", mock.Anything, "ip:1.1.1.1", s.testConfig.RateLimitWindow).Return(1, nil).Once()
	s.mockNext.On("ServeHTTP", rr, req).Return().Once()

	handler := s.middleware.Handle(s.mockNext)
	handler.ServeHTTP(rr, req)

	s.Equal(http.StatusOK, rr.Code)
	s.mockStorage.AssertExpectations(s.T())
	s.mockNext.AssertExpectations(s.T())
}

func (s *MiddlewareSuite) TestIP_Blocked_LimitExceeded() {
	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = "1.1.1.1:12345"
	rr := httptest.NewRecorder()

	s.mockStorage.On("IsBlocked", mock.Anything, "ip:1.1.1.1").Return(false, nil).Once()
	s.mockStorage.On("Increment", mock.Anything, "ip:1.1.1.1", s.testConfig.RateLimitWindow).Return(6, nil).Once()
	s.mockStorage.On("Block", mock.Anything, "ip:1.1.1.1", s.testConfig.IPBlockDuration).Return(nil).Once()

	handler := s.middleware.Handle(s.mockNext)
	handler.ServeHTTP(rr, req)

	s.Equal(http.StatusTooManyRequests, rr.Code)
	s.Contains(rr.Body.String(), "you have reached the maximum number of requests")
	s.mockStorage.AssertExpectations(s.T())
	s.mockNext.AssertNotCalled(s.T(), "ServeHTTP", mock.Anything, mock.Anything)
}

func (s *MiddlewareSuite) TestIP_Blocked_AlreadyBlocked() {
	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = "1.1.1.1:12345"
	rr := httptest.NewRecorder()

	s.mockStorage.On("IsBlocked", mock.Anything, "ip:1.1.1.1").Return(true, nil).Once()

	handler := s.middleware.Handle(s.mockNext)
	handler.ServeHTTP(rr, req)

	s.Equal(http.StatusTooManyRequests, rr.Code)
	s.mockStorage.AssertExpectations(s.T())
	s.mockStorage.AssertNotCalled(s.T(), "Increment", mock.Anything, mock.Anything, mock.Anything)
	s.mockNext.AssertNotCalled(s.T(), "ServeHTTP", mock.Anything, mock.Anything)
}

func (s *MiddlewareSuite) TestToken_Allowed() {
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("API_KEY", "abc")
	rr := httptest.NewRecorder()

	s.mockStorage.On("IsBlocked", mock.Anything, "token:abc").Return(false, nil).Once()
	s.mockStorage.On("Increment", mock.Anything, "token:abc", s.testConfig.RateLimitWindow).Return(50, nil).Once()
	s.mockNext.On("ServeHTTP", rr, req).Return().Once()

	handler := s.middleware.Handle(s.mockNext)
	handler.ServeHTTP(rr, req)

	s.Equal(http.StatusOK, rr.Code)
	s.mockStorage.AssertExpectations(s.T())
	s.mockNext.AssertExpectations(s.T())
}

func (s *MiddlewareSuite) TestToken_Blocked_LimitExceeded() {
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("API_KEY", "abc")
	rr := httptest.NewRecorder()

	s.mockStorage.On("IsBlocked", mock.Anything, "token:abc").Return(false, nil).Once()
	s.mockStorage.On("Increment", mock.Anything, "token:abc", s.testConfig.RateLimitWindow).Return(101, nil).Once()
	s.mockStorage.On("Block", mock.Anything, "token:abc", s.testConfig.TokenBlockDuration).Return(nil).Once()

	handler := s.middleware.Handle(s.mockNext)
	handler.ServeHTTP(rr, req)

	s.Equal(http.StatusTooManyRequests, rr.Code)
	s.mockStorage.AssertExpectations(s.T())
	s.mockNext.AssertNotCalled(s.T(), "ServeHTTP", mock.Anything, mock.Anything)
}

func (s *MiddlewareSuite) TestIP_Respects_XForwardedFor() {
	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = "2.2.2.2:54321"
	req.Header.Set("X-Forwarded-For", "1.1.1.1, 3.3.3.3")
	rr := httptest.NewRecorder()

	s.mockStorage.On("IsBlocked", mock.Anything, "ip:1.1.1.1").Return(false, nil).Once()
	s.mockStorage.On("Increment", mock.Anything, "ip:1.1.1.1", s.testConfig.RateLimitWindow).Return(1, nil).Once()
	s.mockNext.On("ServeHTTP", rr, req).Return().Once()

	handler := s.middleware.Handle(s.mockNext)
	handler.ServeHTTP(rr, req)

	s.Equal(http.StatusOK, rr.Code)
	s.mockStorage.AssertExpectations(s.T())
	s.mockNext.AssertExpectations(s.T())
}

func (s *MiddlewareSuite) TestIP_Respects_XRealIP() {
	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = "2.2.2.2:54321"
	req.Header.Set("X-Real-IP", "1.1.1.1")
	rr := httptest.NewRecorder()

	s.mockStorage.On("IsBlocked", mock.Anything, "ip:1.1.1.1").Return(false, nil).Once()
	s.mockStorage.On("Increment", mock.Anything, "ip:1.1.1.1", s.testConfig.RateLimitWindow).Return(1, nil).Once()
	s.mockNext.On("ServeHTTP", rr, req).Return().Once()

	handler := s.middleware.Handle(s.mockNext)
	handler.ServeHTTP(rr, req)
	s.Equal(http.StatusOK, rr.Code)
}

func (s *MiddlewareSuite) TestStorageError_Returns500() {
	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = "1.1.1.1:12345"
	rr := httptest.NewRecorder()

	s.mockStorage.On("IsBlocked", mock.Anything, "ip:1.1.1.1").Return(false, errors.New("redis connection error")).Once()

	handler := s.middleware.Handle(s.mockNext)
	handler.ServeHTTP(rr, req)

	s.Equal(http.StatusInternalServerError, rr.Code)
	s.Equal("Internal Server Error\n", rr.Body.String())
	s.mockStorage.AssertExpectations(s.T())
	s.mockNext.AssertNotCalled(s.T(), "ServeHTTP", mock.Anything, mock.Anything)
}

func TestGetIP(t *testing.T) {
	t.Run("Test X-Forwarded-For", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set("X-Forwarded-For", "1.1.1.1, 2.2.2.2, 3.3.3.3")
		req.Header.Set("X-Real-IP", "4.4.4.4")
		req.RemoteAddr = "5.5.5.5:12345"
		ip := getIP(req)
		if ip != "1.1.1.1" {
			t.Errorf("Expected 1.1.1.1, got %s", ip)
		}
	})

	t.Run("Test X-Real-IP", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set("X-Real-IP", "4.4.4.4")
		req.RemoteAddr = "5.5.5.5:12345"
		ip := getIP(req)
		if ip != "4.4.4.4" {
			t.Errorf("Expected 4.4.4.4, got %s", ip)
		}
	})

	t.Run("Test RemoteAddr", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/", nil)
		req.RemoteAddr = "5.5.5.5:12345"
		ip := getIP(req)
		if ip != "5.5.5.5" {
			t.Errorf("Expected 5.5.5.5, got %s", ip)
		}
	})
}
