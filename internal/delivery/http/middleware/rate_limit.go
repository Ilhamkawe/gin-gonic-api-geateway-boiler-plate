package middleware

import (
	"crowdfunding-gateway/internal/config"
	"crowdfunding-gateway/internal/domain/entities"
	"crowdfunding-gateway/internal/infrastructure/logger"
	"crowdfunding-gateway/internal/infrastructure/redis"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// RateLimitMiddleware provides rate limiting functionality
type RateLimitMiddleware struct {
	redis  *redis.Client
	config *config.Config
	logger *logger.Logger
}

// NewRateLimitMiddleware creates a new rate limit middleware
func NewRateLimitMiddleware(redis *redis.Client, config *config.Config, logger *logger.Logger) *RateLimitMiddleware {
	return &RateLimitMiddleware{
		redis:  redis,
		config: config,
		logger: logger,
	}
}

// GlobalRateLimit applies global rate limiting by IP
func (m *RateLimitMiddleware) GlobalRateLimit() gin.HandlerFunc {
	return m.rateLimitByKey(func(c *gin.Context) string {
		return "global:" + c.ClientIP()
	}, m.config.RateLimit.Requests, m.config.RateLimit.Window)
}

// UserRateLimit applies rate limiting by authenticated user
func (m *RateLimitMiddleware) UserRateLimit(requests int, window time.Duration) gin.HandlerFunc {
	return m.rateLimitByKey(func(c *gin.Context) string {
		userID, exists := c.Get("user_id")
		if !exists {
			// Fall back to IP-based rate limiting for unauthenticated users
			return "ip:" + c.ClientIP()
		}
		return "user:" + strconv.Itoa(int(userID.(uint)))
	}, requests, window)
}

// EndpointRateLimit applies rate limiting by endpoint and IP
func (m *RateLimitMiddleware) EndpointRateLimit(requests int, window time.Duration) gin.HandlerFunc {
	return m.rateLimitByKey(func(c *gin.Context) string {
		return "endpoint:" + c.Request.Method + ":" + c.FullPath() + ":" + c.ClientIP()
	}, requests, window)
}

// rateLimitByKey is the core rate limiting function
func (m *RateLimitMiddleware) rateLimitByKey(keyFunc func(*gin.Context) string, requests int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := "rate_limit:" + keyFunc(c)

		// Get current count
		current, err := m.redis.IncrementWithExpiration(c.Request.Context(), key, window)
		if err != nil {
			m.logger.WithError(err).Error("Failed to check rate limit")
			// On Redis error, allow the request to proceed
			c.Next()
			return
		}

		// Check if limit exceeded
		if current > int64(requests) {
			m.logger.SecurityLogger("rate_limit_exceeded", "", c.ClientIP()).
				WithField("key", key).
				WithField("current", current).
				WithField("limit", requests).
				Warn("Rate limit exceeded")

			// Get TTL for Retry-After header
			ttl, _ := m.redis.GetTTL(c.Request.Context(), key)

			c.Header("X-RateLimit-Limit", strconv.Itoa(requests))
			c.Header("X-RateLimit-Remaining", "0")
			c.Header("X-RateLimit-Reset", strconv.FormatInt(time.Now().Add(ttl).Unix(), 10))
			c.Header("Retry-After", strconv.FormatInt(int64(ttl.Seconds()), 10))

			c.JSON(http.StatusTooManyRequests, entities.ErrorResponse(
				"Rate limit exceeded",
				entities.NewAPIError(entities.ErrCodeTooManyRequests, "Too many requests", map[string]interface{}{
					"limit":    requests,
					"window":   window.String(),
					"reset_in": ttl.String(),
				}),
			))
			c.Abort()
			return
		}

		// Set rate limit headers
		remaining := requests - int(current)
		if remaining < 0 {
			remaining = 0
		}

		c.Header("X-RateLimit-Limit", strconv.Itoa(requests))
		c.Header("X-RateLimit-Remaining", strconv.Itoa(remaining))

		// Get TTL for reset time
		ttl, _ := m.redis.GetTTL(c.Request.Context(), key)
		c.Header("X-RateLimit-Reset", strconv.FormatInt(time.Now().Add(ttl).Unix(), 10))

		c.Next()
	}
}

// SlowdownMiddleware implements progressive delay for repeated requests
func (m *RateLimitMiddleware) SlowdownMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		key := "slowdown:" + c.ClientIP()

		// Get current count
		current, err := m.redis.IncrementWithExpiration(c.Request.Context(), key, time.Minute)
		if err != nil {
			m.logger.WithError(err).Error("Failed to check slowdown")
			c.Next()
			return
		}

		// Apply progressive delay
		if current > 10 {
			delay := time.Duration(current-10) * 100 * time.Millisecond
			if delay > 5*time.Second {
				delay = 5 * time.Second
			}

			m.logger.SecurityLogger("slowdown_applied", "", c.ClientIP()).
				WithField("delay", delay.String()).
				WithField("count", current).
				Info("Applying slowdown")

			time.Sleep(delay)
		}

		c.Next()
	}
}
