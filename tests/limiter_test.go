package limiter_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"goguard-limiter/pkg/limiter"
	"goguard-limiter/pkg/middleware"
)

func TestTokenBucketAllow(t *testing.T) {
	bucket, err := limiter.NewTokenBucket(limiter.Config{Capacity: 2, Rate: 1})
	if err != nil {
		t.Fatalf("failed to create token bucket: %v", err)
	}
	defer bucket.Close()

	for i := 0; i < 2; i++ {
		allowed, err := bucket.Allow(context.Background(), "test")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !allowed {
			t.Fatalf("expected allowed on iteration %d", i)
		}
	}

	allowed, err := bucket.Allow(context.Background(), "test")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if allowed {
		t.Fatal("expected rate limited after capacity exhausted")
	}

	time.Sleep(1100 * time.Millisecond)
	allowed, err = bucket.Allow(context.Background(), "test")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !allowed {
		t.Fatal("expected allowance after refill")
	}
}

func TestRedisLeakyBucketAllow(t *testing.T) {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "localhost:6379"
	}

	bucket, err := limiter.NewRedisLeakyBucket(addr, limiter.Config{Capacity: 2, Rate: 1}, "test-leaky")
	if err != nil {
		t.Skipf("redis unavailable: %v", err)
	}
	defer bucket.Close()

	for i := 0; i < 2; i++ {
		allowed, err := bucket.Allow(context.Background(), "test")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !allowed {
			t.Fatalf("expected allowed on iteration %d", i)
		}
	}

	allowed, err := bucket.Allow(context.Background(), "test")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if allowed {
		t.Fatal("expected rate limited after capacity exhausted")
	}
}

func TestHTTPMiddleware(t *testing.T) {
	bucket, err := limiter.NewTokenBucket(limiter.Config{Capacity: 1, Rate: 1})
	if err != nil {
		t.Fatalf("failed to create token bucket: %v", err)
	}
	defer bucket.Close()

	handler := middleware.NewHTTPMiddleware(bucket, nil)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	res1 := httptest.NewRecorder()
	handler.ServeHTTP(res1, req)
	if res1.Code != http.StatusOK {
		t.Fatalf("expected first request ok, got %d", res1.Code)
	}

	res2 := httptest.NewRecorder()
	handler.ServeHTTP(res2, req)
	if res2.Code != http.StatusTooManyRequests {
		t.Fatalf("expected second request too many requests, got %d", res2.Code)
	}
}
