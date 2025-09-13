package handlers

import (
	"crowdfunding-gateway/internal/domain/entities"
	"crowdfunding-gateway/internal/infrastructure/database"
	"crowdfunding-gateway/internal/infrastructure/logger"
	"crowdfunding-gateway/internal/infrastructure/redis"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// HealthHandler handles health check requests
type HealthHandler struct {
	db     *database.Database
	redis  *redis.Client
	logger *logger.Logger
}

// NewHealthHandler creates a new HealthHandler
func NewHealthHandler(db *database.Database, redis *redis.Client, logger *logger.Logger) *HealthHandler {
	return &HealthHandler{
		db:     db,
		redis:  redis,
		logger: logger,
	}
}

// HealthResponse represents the health check response
type HealthResponse struct {
	Status    string            `json:"status"`
	Timestamp time.Time         `json:"timestamp"`
	Version   string            `json:"version"`
	Services  map[string]string `json:"services"`
}

// Health godoc
// @Summary Health check
// @Description Get the health status of the application and its dependencies
// @Tags health
// @Accept json
// @Produce json
// @Success 200 {object} entities.APIResponse{data=HealthResponse}
// @Failure 503 {object} entities.APIResponse{data=HealthResponse}
// @Router /health [get]
func (h *HealthHandler) Health(c *gin.Context) {
	response := HealthResponse{
		Timestamp: time.Now().UTC(),
		Version:   "1.0.0", // You can get this from build info or environment
		Services:  make(map[string]string),
	}

	allHealthy := true

	// Check database health
	if h.db.IsHealthy() {
		response.Services["database"] = "healthy"
	} else {
		response.Services["database"] = "unhealthy"
		allHealthy = false
		h.logger.Error("Database health check failed")
	}

	// Check Redis health
	if h.redis.IsHealthy() {
		response.Services["redis"] = "healthy"
	} else {
		response.Services["redis"] = "unhealthy"
		allHealthy = false
		h.logger.Error("Redis health check failed")
	}

	// Set overall status
	if allHealthy {
		response.Status = "healthy"
		c.JSON(http.StatusOK, entities.SuccessResponse("Application is healthy", response))
	} else {
		response.Status = "unhealthy"
		c.JSON(http.StatusServiceUnavailable, entities.ErrorResponse(
			"Application is unhealthy",
			entities.NewAPIError(entities.ErrCodeInternalServer, "One or more services are unhealthy", response),
		))
	}
}

// Ready godoc
// @Summary Readiness check
// @Description Check if the application is ready to serve requests
// @Tags health
// @Accept json
// @Produce json
// @Success 200 {object} entities.APIResponse
// @Failure 503 {object} entities.APIResponse
// @Router /ready [get]
func (h *HealthHandler) Ready(c *gin.Context) {
	// Check if all critical services are available
	if !h.db.IsHealthy() {
		h.logger.Error("Database is not ready")
		c.JSON(http.StatusServiceUnavailable, entities.ErrorResponse(
			"Application is not ready",
			entities.NewAPIError(entities.ErrCodeInternalServer, "Database is not available", nil),
		))
		return
	}

	c.JSON(http.StatusOK, entities.SuccessResponse("Application is ready", nil))
}

// Live godoc
// @Summary Liveness check
// @Description Check if the application is alive
// @Tags health
// @Accept json
// @Produce json
// @Success 200 {object} entities.APIResponse
// @Router /live [get]
func (h *HealthHandler) Live(c *gin.Context) {
	// Simple liveness check - if this endpoint responds, the app is alive
	c.JSON(http.StatusOK, entities.SuccessResponse("Application is alive", map[string]interface{}{
		"timestamp": time.Now().UTC(),
		"uptime":    time.Since(time.Now()).String(), // This would be calculated from app start time
	}))
}
