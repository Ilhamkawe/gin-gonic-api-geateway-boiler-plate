package middleware

import (
	"crowdfunding-gateway/internal/config"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// CORSMiddleware creates a CORS middleware with configuration
func CORSMiddleware(config *config.Config) gin.HandlerFunc {
	corsConfig := cors.Config{
		AllowOrigins:     config.CORS.AllowedOrigins,
		AllowMethods:     config.CORS.AllowedMethods,
		AllowHeaders:     config.CORS.AllowedHeaders,
		ExposeHeaders:    []string{"Content-Length", "X-Correlation-ID", "X-RateLimit-Limit", "X-RateLimit-Remaining", "X-RateLimit-Reset"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}

	// Allow all origins in development
	if config.IsDevelopment() {
		corsConfig.AllowAllOrigins = true
	}

	return cors.New(corsConfig)
}
