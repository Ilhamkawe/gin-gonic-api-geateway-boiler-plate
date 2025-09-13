package handlers

import (
	"crowdfunding-gateway/internal/domain/entities"
	"crowdfunding-gateway/internal/infrastructure/logger"
	"crowdfunding-gateway/internal/infrastructure/services"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// GatewayUserHandler handles user-related HTTP requests as a proxy to User microservice
type GatewayUserHandler struct {
	userService *services.GatewayUserService
	logger      *logger.Logger
}

// NewGatewayUserHandler creates a new GatewayUserHandler
func NewGatewayUserHandler(userService *services.GatewayUserService, logger *logger.Logger) *GatewayUserHandler {
	return &GatewayUserHandler{
		userService: userService,
		logger:      logger,
	}
}

// extractAuthToken extracts Bearer token from Authorization header
func (h *GatewayUserHandler) extractAuthToken(c *gin.Context) string {
	auth := c.GetHeader("Authorization")
	if auth != "" && strings.HasPrefix(auth, "Bearer ") {
		return auth[7:] // Remove "Bearer " prefix
	}
	return ""
}

// CreateUser godoc
// @Summary Create a new user
// @Description Create a new user via User microservice
// @Tags users
// @Accept json
// @Produce json
// @Param user body entities.UserCreateRequest true "User creation request"
// @Success 201 {object} entities.APIResponse{data=entities.UserResponse}
// @Failure 400 {object} entities.APIResponse
// @Failure 409 {object} entities.APIResponse
// @Failure 500 {object} entities.APIResponse
// @Router /api/v1/users [post]
func (h *GatewayUserHandler) CreateUser(c *gin.Context) {
	var req entities.UserCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.WithError(err).Error("Invalid request body")
		c.JSON(http.StatusBadRequest, entities.ErrorResponse(
			"Invalid request body",
			entities.NewAPIError(entities.ErrCodeValidation, err.Error(), nil),
		))
		return
	}

	authToken := h.extractAuthToken(c)

	user, err := h.userService.CreateUser(c.Request.Context(), &req, authToken)
	if err != nil {
		h.logger.WithError(err).Error("Failed to create user via gateway")

		statusCode := http.StatusInternalServerError
		errorCode := entities.ErrCodeInternalServer

		// Parse error message for specific error types
		errorMsg := err.Error()
		if strings.Contains(errorMsg, "already exists") {
			statusCode = http.StatusConflict
			errorCode = entities.ErrCodeConflict
		} else if strings.Contains(errorMsg, "status 400") {
			statusCode = http.StatusBadRequest
			errorCode = entities.ErrCodeBadRequest
		}

		c.JSON(statusCode, entities.ErrorResponse(
			"Failed to create user",
			entities.NewAPIError(errorCode, errorMsg, nil),
		))
		return
	}

	h.logger.BusinessLogger("user_created", "user", user.ID).Info("User created successfully via gateway")
	c.JSON(http.StatusCreated, entities.SuccessResponse("User created successfully", user))
}

// GetUser godoc
// @Summary Get user by ID
// @Description Get user details by user ID via User microservice
// @Tags users
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} entities.APIResponse{data=entities.UserResponse}
// @Failure 400 {object} entities.APIResponse
// @Failure 404 {object} entities.APIResponse
// @Failure 500 {object} entities.APIResponse
// @Router /api/v1/users/{id} [get]
func (h *GatewayUserHandler) GetUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		h.logger.WithError(err).Error("Invalid user ID")
		c.JSON(http.StatusBadRequest, entities.ErrorResponse(
			"Invalid user ID",
			entities.NewAPIError(entities.ErrCodeValidation, "Invalid user ID format", nil),
		))
		return
	}

	authToken := h.extractAuthToken(c)

	user, err := h.userService.GetUser(c.Request.Context(), uint(id), authToken)
	if err != nil {
		h.logger.WithError(err).Error("Failed to get user via gateway")

		statusCode := http.StatusInternalServerError
		errorCode := entities.ErrCodeInternalServer

		if strings.Contains(err.Error(), "not found") {
			statusCode = http.StatusNotFound
			errorCode = entities.ErrCodeNotFound
		}

		c.JSON(statusCode, entities.ErrorResponse(
			"Failed to get user",
			entities.NewAPIError(errorCode, err.Error(), nil),
		))
		return
	}

	c.JSON(http.StatusOK, entities.SuccessResponse("User retrieved successfully", user))
}

// UpdateUser godoc
// @Summary Update user
// @Description Update user information via User microservice
// @Tags users
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Param user body entities.UserUpdateRequest true "User update request"
// @Success 200 {object} entities.APIResponse{data=entities.UserResponse}
// @Failure 400 {object} entities.APIResponse
// @Failure 404 {object} entities.APIResponse
// @Failure 500 {object} entities.APIResponse
// @Router /api/v1/users/{id} [put]
// @Security ApiKeyAuth
func (h *GatewayUserHandler) UpdateUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		h.logger.WithError(err).Error("Invalid user ID")
		c.JSON(http.StatusBadRequest, entities.ErrorResponse(
			"Invalid user ID",
			entities.NewAPIError(entities.ErrCodeValidation, "Invalid user ID format", nil),
		))
		return
	}

	var req entities.UserUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.WithError(err).Error("Invalid request body")
		c.JSON(http.StatusBadRequest, entities.ErrorResponse(
			"Invalid request body",
			entities.NewAPIError(entities.ErrCodeValidation, err.Error(), nil),
		))
		return
	}

	authToken := h.extractAuthToken(c)

	user, err := h.userService.UpdateUser(c.Request.Context(), uint(id), &req, authToken)
	if err != nil {
		h.logger.WithError(err).Error("Failed to update user via gateway")

		statusCode := http.StatusInternalServerError
		errorCode := entities.ErrCodeInternalServer

		if strings.Contains(err.Error(), "not found") {
			statusCode = http.StatusNotFound
			errorCode = entities.ErrCodeNotFound
		}

		c.JSON(statusCode, entities.ErrorResponse(
			"Failed to update user",
			entities.NewAPIError(errorCode, err.Error(), nil),
		))
		return
	}

	h.logger.BusinessLogger("user_updated", "user", user.ID).Info("User updated successfully via gateway")
	c.JSON(http.StatusOK, entities.SuccessResponse("User updated successfully", user))
}

// DeleteUser godoc
// @Summary Delete user
// @Description Delete user by ID via User microservice
// @Tags users
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} entities.APIResponse
// @Failure 400 {object} entities.APIResponse
// @Failure 404 {object} entities.APIResponse
// @Failure 500 {object} entities.APIResponse
// @Router /api/v1/users/{id} [delete]
// @Security ApiKeyAuth
func (h *GatewayUserHandler) DeleteUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		h.logger.WithError(err).Error("Invalid user ID")
		c.JSON(http.StatusBadRequest, entities.ErrorResponse(
			"Invalid user ID",
			entities.NewAPIError(entities.ErrCodeValidation, "Invalid user ID format", nil),
		))
		return
	}

	authToken := h.extractAuthToken(c)

	err = h.userService.DeleteUser(c.Request.Context(), uint(id), authToken)
	if err != nil {
		h.logger.WithError(err).Error("Failed to delete user via gateway")

		statusCode := http.StatusInternalServerError
		errorCode := entities.ErrCodeInternalServer

		if strings.Contains(err.Error(), "not found") {
			statusCode = http.StatusNotFound
			errorCode = entities.ErrCodeNotFound
		}

		c.JSON(statusCode, entities.ErrorResponse(
			"Failed to delete user",
			entities.NewAPIError(errorCode, err.Error(), nil),
		))
		return
	}

	h.logger.BusinessLogger("user_deleted", "user", id).Info("User deleted successfully via gateway")
	c.JSON(http.StatusOK, entities.SuccessResponse("User deleted successfully", nil))
}

// ListUsers godoc
// @Summary List users
// @Description Get a paginated list of users via User microservice
// @Tags users
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Number of items per page" default(10)
// @Success 200 {object} entities.APIResponse{data=[]entities.UserResponse,meta=entities.Meta}
// @Failure 400 {object} entities.APIResponse
// @Failure 500 {object} entities.APIResponse
// @Router /api/v1/users [get]
func (h *GatewayUserHandler) ListUsers(c *gin.Context) {
	var pagination entities.PaginationRequest
	if err := c.ShouldBindQuery(&pagination); err != nil {
		h.logger.WithError(err).Error("Invalid pagination parameters")
		c.JSON(http.StatusBadRequest, entities.ErrorResponse(
			"Invalid pagination parameters",
			entities.NewAPIError(entities.ErrCodeValidation, err.Error(), nil),
		))
		return
	}

	// Set defaults if not provided
	if pagination.Page == 0 {
		pagination.Page = 1
	}
	if pagination.Limit == 0 {
		pagination.Limit = 10
	}

	authToken := h.extractAuthToken(c)

	users, meta, err := h.userService.ListUsers(c.Request.Context(), &pagination, authToken)
	if err != nil {
		h.logger.WithError(err).Error("Failed to list users via gateway")
		c.JSON(http.StatusInternalServerError, entities.ErrorResponse(
			"Failed to list users",
			entities.NewAPIError(entities.ErrCodeInternalServer, err.Error(), nil),
		))
		return
	}

	c.JSON(http.StatusOK, entities.SuccessResponseWithMeta("Users retrieved successfully", users, meta))
}
