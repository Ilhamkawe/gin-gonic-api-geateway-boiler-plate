package middleware

import (
	"crowdfunding-gateway/internal/config"
	"crowdfunding-gateway/internal/domain/entities"
	"crowdfunding-gateway/internal/infrastructure/logger"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// AuthMiddleware provides JWT authentication middleware
type AuthMiddleware struct {
	config *config.Config
	logger *logger.Logger
}

// NewAuthMiddleware creates a new auth middleware
func NewAuthMiddleware(config *config.Config, logger *logger.Logger) *AuthMiddleware {
	return &AuthMiddleware{
		config: config,
		logger: logger,
	}
}

// JWTClaims represents the JWT claims
type JWTClaims struct {
	UserID uint   `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// RequireAuth middleware that requires valid JWT token
func (m *AuthMiddleware) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := m.extractToken(c)
		if err != nil {
			m.logger.SecurityLogger("auth_failed", "", c.ClientIP()).WithError(err).Warn("Authentication failed")
			c.JSON(http.StatusUnauthorized, entities.ErrorResponse(
				"Authentication required",
				entities.NewAPIError(entities.ErrCodeUnauthorized, err.Error(), nil),
			))
			c.Abort()
			return
		}

		claims, err := m.validateToken(token)
		if err != nil {
			m.logger.SecurityLogger("token_invalid", "", c.ClientIP()).WithError(err).Warn("Invalid token")
			c.JSON(http.StatusUnauthorized, entities.ErrorResponse(
				"Invalid token",
				entities.NewAPIError(entities.ErrCodeUnauthorized, err.Error(), nil),
			))
			c.Abort()
			return
		}

		// Set user information in context
		c.Set("user_id", claims.UserID)
		c.Set("user_email", claims.Email)
		c.Set("user_role", claims.Role)

		m.logger.SecurityLogger("auth_success", strconv.Itoa(int(claims.UserID)), c.ClientIP()).Info("User authenticated")
		c.Next()
	}
}

// RequireRole middleware that requires specific role
func (m *AuthMiddleware) RequireRole(role entities.UserRole) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole, exists := c.Get("user_role")
		if !exists {
			m.logger.Error("User role not found in context")
			c.JSON(http.StatusUnauthorized, entities.ErrorResponse(
				"Authentication required",
				entities.NewAPIError(entities.ErrCodeUnauthorized, "User not authenticated", nil),
			))
			c.Abort()
			return
		}

		if userRole.(string) != string(role) {
			userID, _ := c.Get("user_id")
			m.logger.SecurityLogger("access_denied", strconv.Itoa(int(userID.(uint))), c.ClientIP()).
				WithField("required_role", role).
				WithField("user_role", userRole).
				Warn("Access denied - insufficient permissions")

			c.JSON(http.StatusForbidden, entities.ErrorResponse(
				"Insufficient permissions",
				entities.NewAPIError(entities.ErrCodeForbidden, "Access denied", nil),
			))
			c.Abort()
			return
		}

		c.Next()
	}
}

// OptionalAuth middleware that extracts user info if token is present but doesn't require it
func (m *AuthMiddleware) OptionalAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := m.extractToken(c)
		if err != nil {
			// No token or invalid format, continue without authentication
			c.Next()
			return
		}

		claims, err := m.validateToken(token)
		if err != nil {
			// Invalid token, continue without authentication
			c.Next()
			return
		}

		// Set user information in context
		c.Set("user_id", claims.UserID)
		c.Set("user_email", claims.Email)
		c.Set("user_role", claims.Role)

		c.Next()
	}
}

// extractToken extracts JWT token from Authorization header
func (m *AuthMiddleware) extractToken(c *gin.Context) (string, error) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		return "", jwt.ErrTokenMalformed
	}

	// Check for Bearer token format
	if !strings.HasPrefix(authHeader, "Bearer ") {
		return "", jwt.ErrTokenMalformed
	}

	return strings.TrimPrefix(authHeader, "Bearer "), nil
}

// validateToken validates and parses JWT token
func (m *AuthMiddleware) validateToken(tokenString string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		// Validate signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(m.config.JWT.Secret), nil
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, jwt.ErrTokenNotValidYet
	}

	claims, ok := token.Claims.(*JWTClaims)
	if !ok {
		return nil, jwt.ErrTokenMalformed
	}

	return claims, nil
}

// GenerateToken generates a JWT token for a user (utility function for testing)
func (m *AuthMiddleware) GenerateToken(userID uint, email, role string) (string, error) {
	claims := JWTClaims{
		UserID: userID,
		Email:  email,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(m.config.JWT.Expiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    m.config.Server.Name,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(m.config.JWT.Secret))
}
