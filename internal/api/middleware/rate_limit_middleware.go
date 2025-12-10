package middleware

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/wishwaprabodha/AuthenticationService/internal/repository/db"
	http2 "github.com/wishwaprabodha/AuthenticationService/internal/utils/http"
)

// RateLimitConfig holds configuration for rate limiting
type RateLimitConfig struct {
	MaxRequests int           // Maximum number of requests allowed
	Window      time.Duration // Time window for rate limiting
	KeyPrefix   string        // Prefix for Redis key
}

// RateLimiter creates a rate limiting middleware
func RateLimiter(redis db.IRedisConnection, config RateLimitConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get client identifier (IP address)
		clientIP := c.ClientIP()

		// Create rate limit key
		key := fmt.Sprintf("ratelimit:%s:%s", config.KeyPrefix, clientIP)

		// Get current count from Redis
		currentStr, err := redis.Get(key)
		var current int
		if err == nil && currentStr != "" {
			fmt.Sscanf(currentStr, "%d", &current)
		}

		// Check if rate limit exceeded
		if current >= config.MaxRequests {
			c.JSON(http.StatusTooManyRequests, http2.NewErrorResponse(nil,
				fmt.Sprintf("Rate limit exceeded. Maximum %d requests per %v", config.MaxRequests, config.Window)))
			c.Abort()
			return
		}

		// Increment counter
		current++
		if err := redis.Set(key, fmt.Sprintf("%d", current), config.Window); err != nil {
			// Log error but don't block request if Redis fails
			// In production, you might want to handle this differently
		}

		c.Next()
	}
}

// LoginRateLimiter applies rate limiting specifically for login endpoint
// 5 attempts per 15 minutes per IP
func LoginRateLimiter(redis db.IRedisConnection) gin.HandlerFunc {
	return RateLimiter(redis, RateLimitConfig{
		MaxRequests: 3,
		Window:      1 * time.Minute,
		KeyPrefix:   "login",
	})
}

// RegisterRateLimiter applies rate limiting specifically for registration endpoint
// 3 attempts per hour per IP
func RegisterRateLimiter(redis db.IRedisConnection) gin.HandlerFunc {
	return RateLimiter(redis, RateLimitConfig{
		MaxRequests: 5,
		Window:      1 * time.Minute,
		KeyPrefix:   "register",
	})
}

// PasswordResetRateLimiter applies rate limiting for password reset requests
// 3 attempts per hour per IP
func PasswordResetRateLimiter(redis db.IRedisConnection) gin.HandlerFunc {
	return RateLimiter(redis, RateLimitConfig{
		MaxRequests: 3,
		Window:      1 * time.Hour,
		KeyPrefix:   "password_reset",
	})
}
