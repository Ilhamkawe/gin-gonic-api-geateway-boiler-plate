package middleware

import (
	"crowdfunding-gateway/internal/infrastructure/logger"
	"time"

	"github.com/gin-gonic/gin"
)

// LoggingMiddleware provides request logging
func LoggingMiddleware(logger *logger.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Start timer
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		// Process request
		c.Next()

		// Calculate latency
		latency := time.Since(start)

		// Get client IP
		clientIP := c.ClientIP()

		// Get request method
		method := c.Request.Method

		// Get status code
		statusCode := c.Writer.Status()

		// Build path with query string
		if raw != "" {
			path = path + "?" + raw
		}

		// Log the request
		logger.RequestLogger(method, path, clientIP, statusCode, latency.String()).Info("Request processed")

		// Log errors if any
		if len(c.Errors) > 0 {
			for _, err := range c.Errors {
				logger.ErrorLogger("gin", "request_error", err.Err).Error("Request error occurred")
			}
		}
	}
}

// CorrelationIDMiddleware adds correlation ID to each request
func CorrelationIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get correlation ID from header or generate new one
		correlationID := c.GetHeader("X-Correlation-ID")
		if correlationID == "" {
			correlationID = generateCorrelationID()
		}

		// Set correlation ID in context and response header
		c.Set("correlation_id", correlationID)
		c.Header("X-Correlation-ID", correlationID)

		c.Next()
	}
}

// generateCorrelationID generates a simple correlation ID
func generateCorrelationID() string {
	// This is a simple implementation. In production, you might want to use
	// a more sophisticated UUID library like github.com/google/uuid
	return time.Now().Format("20060102150405") + "-" + "rand"
}
