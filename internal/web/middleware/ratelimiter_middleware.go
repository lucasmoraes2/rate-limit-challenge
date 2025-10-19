package middleware

import (
	"net"
	"net/http"
	"rate-limiter-challenge/internal/config"
	"rate-limiter-challenge/internal/limiter"
	"strings"
	"time"
)

type LimiterMiddleware struct {
	Limiter *limiter.RateLimiter
	Config  *config.Config
}

func NewLimiterMiddleware(l *limiter.RateLimiter, cfg *config.Config) *LimiterMiddleware {
	return &LimiterMiddleware{
		Limiter: l,
		Config:  cfg,
	}
}

func (lm *LimiterMiddleware) Handle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		ctx := r.Context()

		var key string
		var maxReqs int
		var blockDuration time.Duration

		token := r.Header.Get("API_KEY")

		if token != "" {
			key = "token:" + token
			maxReqs = lm.Config.TokenMaxReqs
			blockDuration = lm.Config.TokenBlockDuration
		} else {
			key = "ip:" + getIP(r)
			maxReqs = lm.Config.IPMaxReqs
			blockDuration = lm.Config.IPBlockDuration
		}

		allowed, err := lm.Limiter.AllowRequest(
			ctx,
			key,
			maxReqs,
			lm.Config.RateLimitWindow,
			blockDuration,
		)

		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		if !allowed {
			w.WriteHeader(http.StatusTooManyRequests)
			w.Write([]byte("you have reached the maximum number of requests or actions allowed within a certain time frame"))
			return
		}

		next.ServeHTTP(w, r)

	})
}

func getIP(r *http.Request) string {
	fwd := r.Header.Get("X-Forwarded-For")
	if fwd != "" {
		parts := strings.Split(fwd, ",")
		if len(parts) > 0 {
			return strings.TrimSpace(parts[0])
		}
	}

	realIP := r.Header.Get("X-Real-IP")
	if realIP != "" {
		return realIP
	}

	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	return ip
}
