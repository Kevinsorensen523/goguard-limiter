package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"goguard-limiter/pkg/limiter"
	"goguard-limiter/pkg/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	tokenLimiter, err := limiter.NewTokenBucket(limiter.Config{Capacity: 5, Rate: 2})
	if err != nil {
		log.Fatalf("failed to create token bucket: %v", err)
	}
	defer tokenLimiter.Close()

	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}

	redisLimiter, err := limiter.NewRedisLeakyBucket(redisAddr, limiter.Config{Capacity: 10, Rate: 3}, "goguard-limiter")
	if err != nil {
		log.Printf("warning: redis limiter unavailable: %v", err)
	}
	if redisLimiter != nil {
		defer redisLimiter.Close()
	}

	r := gin.Default()
	r.GET("/token", middleware.GinMiddleware(tokenLimiter, nil), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "token allowed"})
	})

	if redisLimiter != nil {
		r.GET("/leaky", middleware.GinMiddleware(redisLimiter, nil), func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "leaky allowed"})
		})
	}

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	server := &http.Server{
		Addr:         ":8080",
		Handler:      r,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	fmt.Println("starting demo server on http://localhost:8080")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server failed: %v", err)
	}

	_ = server.Shutdown(context.Background())
}
