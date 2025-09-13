package middleware

import (
	"crowdfunding-gateway/internal/domain/entities"
	"crowdfunding-gateway/internal/infrastructure/logger"
	"fmt"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
)

// RecoveryMiddleware provides panic recovery with logging
func RecoveryMiddleware(logger *logger.Logger) gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		// Log the panic
		logger.ErrorLogger("panic_recovery", "middleware", fmt.Errorf("%v", recovered)).
			WithField("stack", string(debug.Stack())).
			WithField("method", c.Request.Method).
			WithField("path", c.Request.URL.Path).
			WithField("client_ip", c.ClientIP()).
			Error("Panic recovered")

		// Return error response
		c.JSON(http.StatusInternalServerError, entities.ErrorResponse(
			"Internal server error",
			entities.NewAPIError(entities.ErrCodeInternalServer, "An unexpected error occurred", nil),
		))
	})
}
