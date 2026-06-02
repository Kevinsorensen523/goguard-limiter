package middleware

import (
	"net/http"

	"goguard-limiter/pkg/limiter"

	"github.com/gin-gonic/gin"
)

type KeyFunc func(r *http.Request) string

func DefaultKeyFunc(r *http.Request) string {
	if r == nil {
		return "default"
	}
	if r.URL != nil && r.URL.Path != "" {
		return r.RemoteAddr + ":" + r.URL.Path
	}
	return r.RemoteAddr
}

func NewHTTPMiddleware(limiter limiter.RateLimiter, keyFn KeyFunc) func(http.Handler) http.Handler {
	if keyFn == nil {
		keyFn = DefaultKeyFunc
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			allowed, err := limiter.Allow(r.Context(), keyFn(r))
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte("rate limiter error"))
				return
			}
			if !allowed {
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte("rate limit exceeded"))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func GinMiddleware(limiter limiter.RateLimiter, keyFn func(*gin.Context) string) gin.HandlerFunc {
	if keyFn == nil {
		keyFn = func(c *gin.Context) string {
			return c.ClientIP() + ":" + c.FullPath()
		}
	}

	return func(c *gin.Context) {
		allowed, err := limiter.Allow(c.Request.Context(), keyFn(c))
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "rate limiter error"})
			return
		}
		if !allowed {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "rate limit exceeded"})
			return
		}
		c.Next()
	}
}
